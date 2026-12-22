package dsl

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lanceadd/gooq"
)

type dmlBuild struct {
	b       *DMLBuilder
	spec    gooq.DialectSpec
	scope   gooq.QueryScope
	resolve *gooq.ResolveContext
}

func (b *DMLBuilder) newDMLBuild(spec gooq.DialectSpec) *dmlBuild {
	initial := initialTenantScope(b.hasCtxTenant, b.ctxTenant)
	scope := effectiveTenantScope(initial, b.untenant, b.hasTenantIDs, b.tenantIDs)
	return &dmlBuild{
		b:       b,
		spec:    spec,
		scope:   scope,
		resolve: gooq.NewResolveContext(gooq.TableBaseOf(b.table), b.hasShardValue, b.shardingValue),
	}
}

// ToSql 用指定方言实现渲染 SQL，不修改构建器状态。
func (b *DMLBuilder) ToSql(spec gooq.DialectSpec) (string, []any, error) {
	if b.err != nil {
		return "", nil, b.err
	}
	rc := gooq.NewRenderContext(spec)
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	if (b.kind == dmlUpdate || b.kind == dmlDelete) && len(b.batchUpdateRows) > 0 {
		return "", nil, fmt.Errorf("gooq: batch delete/update renders multiple SQL, use Exec")
	}
	build := b.newDMLBuild(spec)
	switch b.kind {
	case dmlInsert, dmlInsertFrom:
		stmt, err := build.insertStatement()
		if err != nil {
			return "", nil, err
		}
		sqlText, err := spec.RenderInsert(rc, stmt)
		if err != nil {
			return "", nil, err
		}
		if err = rc.Err(); err != nil {
			return "", nil, err
		}
		return sqlText, rc.Args(), nil
	case dmlUpdate:
		if len(b.setValues) == 0 {
			return "", nil, fmt.Errorf("gooq: update data is empty")
		}
		if err := b.rejectTenantSets(spec, build.scope, b.setValues); err != nil {
			return "", nil, err
		}
		if err := checkTenantJoins(build.scope, b.table, b.joins); err != nil {
			return "", nil, err
		}
		stmt, err := build.updateStatement(b.setValues, nil, true)
		if err != nil {
			return "", nil, err
		}
		sqlText, err := spec.RenderUpdate(rc, stmt)
		if err != nil {
			return "", nil, err
		}
		if err = rc.Err(); err != nil {
			return "", nil, err
		}
		return sqlText, rc.Args(), nil
	case dmlDelete:
		return build.renderDelete(rc, spec)
	default:
		return "", nil, fmt.Errorf("gooq: unknown dml kind %s", b.kind)
	}
}

func convertDMLValue(resolve *gooq.ResolveContext, scope gooq.QueryScope, value any, null bool) (any, error) {
	if null {
		return value, nil
	}
	if expr, ok := value.(gooq.Expression); ok {
		return resolve.Expr(expr, scope)
	}
	return value, nil
}

func (d *dmlBuild) insertStatement() (gooq.InsertStatement, error) {
	if d.b.kind == dmlInsertFrom {
		return d.insertFromStatement()
	}
	b := d.b
	if err := b.rejectTenantInsert(d.spec, d.scope); err != nil {
		return gooq.InsertStatement{}, err
	}
	if err := b.rejectTenantUpsert(d.spec, d.scope); err != nil {
		return gooq.InsertStatement{}, err
	}
	if len(b.insertRows) == 0 {
		return gooq.InsertStatement{}, fmt.Errorf("gooq: insert data is empty")
	}
	// 一条 SQL 只能表达同一列集合。缺列由 Exec 拆成多条 INSERT，不在这里补 NULL。
	if len(groupInsertRows(b.insertRows)) > 1 {
		return gooq.InsertStatement{}, fmt.Errorf("gooq: mixed insert columns render multiple SQL, use Exec")
	}
	// 列并集：按首行顺序，后续行的额外列追加。
	var columns []string
	seen := make(map[string]bool)
	for _, row := range b.insertRows {
		for _, cv := range row {
			if !seen[cv.column] {
				seen[cv.column] = true
				columns = append(columns, cv.column)
			}
		}
	}
	if len(columns) == 0 {
		return gooq.InsertStatement{}, fmt.Errorf("gooq: insert columns is empty")
	}
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	rows := make([][]gooq.Value, len(b.insertRows))
	for i, row := range b.insertRows {
		cells := make([]gooq.Value, len(columns))
		for j, column := range columns {
			cell := gooq.Value{Null: true}
			for _, cv := range row {
				if cv.column != column {
					continue
				}
				value, err := convertDMLValue(d.resolve, d.scope, cv.value, cv.null)
				if err != nil {
					return gooq.InsertStatement{}, err
				}
				cell = gooq.Value{Value: value, Null: cv.null}
				break
			}
			cells[j] = cell
		}
		rows[i] = cells
	}
	upsert, err := d.upsertClause()
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	returning, err := d.buildReturning()
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	return gooq.InsertStatement{
		Table:     tableRef,
		Columns:   columns,
		Rows:      rows,
		Upsert:    upsert,
		Returning: returning,
	}, nil
}

func (d *dmlBuild) insertFromStatement() (gooq.InsertStatement, error) {
	b := d.b
	if err := b.rejectTenantInsertFrom(d.spec, d.scope); err != nil {
		return gooq.InsertStatement{}, err
	}
	// 列清单：优先子查询字段的列名，否则表全列。
	var columns []string
	if b.selectBuilder != nil && len(b.selectBuilder.fields) > 0 {
		for _, f := range b.selectBuilder.fields {
			if field, ok := f.(gooq.ColumnNamer); ok {
				columns = append(columns, field.ColumnName())
			}
		}
	}
	if len(columns) == 0 {
		columns = b.table.AllColumns()
	}
	if len(columns) == 0 {
		return gooq.InsertStatement{}, fmt.Errorf("gooq: insert-from columns is empty")
	}
	if b.selectBuilder == nil {
		return gooq.InsertStatement{}, fmt.Errorf("gooq: insert-from query is required")
	}
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	ref, err := b.selectBuilder.BuildQuery(d.scope)
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	returning, err := d.buildReturning()
	if err != nil {
		return gooq.InsertStatement{}, err
	}
	return gooq.InsertStatement{
		Table:     tableRef,
		Columns:   columns,
		Query:     ref.Statement,
		Returning: returning,
	}, nil
}

func (d *dmlBuild) upsertClause() (*gooq.UpsertClause, error) {
	b := d.b
	if b.upsert == nil {
		return nil, nil
	}
	updates := make([]gooq.Assignment, 0, len(b.upsert.updateMap))
	for _, column := range slices.Sorted(maps.Keys(b.upsert.updateMap)) {
		value, err := convertDMLValue(d.resolve, d.scope, b.upsert.updateMap[column], false)
		if err != nil {
			return nil, err
		}
		updates = append(updates, gooq.Assignment{Column: column, Value: value})
	}
	return &gooq.UpsertClause{
		DoNothing:    b.upsert.doNothing,
		ConflictCols: slices.Clone(b.upsert.conflictCols),
		Updates:      updates,
	}, nil
}

func (d *dmlBuild) buildAssignments(sets []columnValue) ([]gooq.Assignment, error) {
	out := make([]gooq.Assignment, len(sets))
	for i, cv := range sets {
		value, err := convertDMLValue(d.resolve, d.scope, cv.value, cv.null)
		if err != nil {
			return nil, err
		}
		out[i] = gooq.Assignment{Column: cv.column, Value: value, Null: cv.null}
	}
	return out, nil
}

func (d *dmlBuild) buildReturning() ([]gooq.Expression, error) {
	return resolveExprs(d.resolve, d.scope, d.b.returning)
}

func (d *dmlBuild) joinClauses() ([]gooq.JoinClause, error) {
	b := d.b
	clauses := make([]gooq.JoinClause, 0, len(b.joins))
	for _, j := range b.joins {
		tableRef, err := d.resolve.TableRef(j.table, d.scope)
		if err != nil {
			return nil, err
		}
		clause := gooq.JoinClause{Kind: j.kind, Table: tableRef}
		for _, c := range j.on {
			expr, err := d.resolve.Expr(gooq.AND(c), d.scope)
			if err != nil {
				return nil, err
			}
			clause.On = append(clause.On, expr)
		}
		if !joinSoftDeleteInWhere(j.kind) {
			tenantExpr, err := buildTenantExpr(d.resolve, d.scope, j.table)
			if err != nil {
				return nil, err
			}
			if tenantExpr != nil {
				clause.On = append(clause.On, tenantExpr)
			}
		}
		clauses = append(clauses, clause)
	}
	return clauses, nil
}

func (d *dmlBuild) whereExprs(keyExprs []gooq.Expression) ([]gooq.Expression, error) {
	b := d.b
	where := make([]gooq.Expression, 0, len(keyExprs)+len(b.conditions)+1+len(b.joins))
	where = append(where, keyExprs...)
	for _, c := range b.conditions {
		expr, err := d.resolve.Expr(gooq.AND(c), d.scope)
		if err != nil {
			return nil, err
		}
		where = append(where, expr)
	}
	tenantExpr, err := buildTenantExpr(d.resolve, d.scope, b.table)
	if err != nil {
		return nil, err
	}
	if tenantExpr != nil {
		where = append(where, tenantExpr)
	}
	for _, j := range b.joins {
		if !joinSoftDeleteInWhere(j.kind) {
			continue
		}
		tenantJoin, err := buildTenantExpr(d.resolve, d.scope, j.table)
		if err != nil {
			return nil, err
		}
		if tenantJoin != nil {
			where = append(where, tenantJoin)
		}
	}
	return where, nil
}

func (d *dmlBuild) keyExprs(keys []columnValue) ([]gooq.Expression, error) {
	if len(keys) == 0 {
		return nil, nil
	}
	out := make([]gooq.Expression, len(keys))
	for i, cv := range keys {
		expr, err := d.resolve.Expr(gooq.NewField[any]("", cv.column).Eq(cv.value), d.scope)
		if err != nil {
			return nil, err
		}
		out[i] = expr
	}
	return out, nil
}

func (d *dmlBuild) updateStatement(sets []columnValue, keyExprs []gooq.Expression, withReturning bool) (gooq.UpdateStatement, error) {
	b := d.b
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return gooq.UpdateStatement{}, err
	}
	joins, err := d.joinClauses()
	if err != nil {
		return gooq.UpdateStatement{}, err
	}
	assignments, err := d.buildAssignments(sets)
	if err != nil {
		return gooq.UpdateStatement{}, err
	}
	where, err := d.whereExprs(keyExprs)
	if err != nil {
		return gooq.UpdateStatement{}, err
	}
	var returning []gooq.Expression
	if withReturning {
		if returning, err = d.buildReturning(); err != nil {
			return gooq.UpdateStatement{}, err
		}
	}
	return gooq.UpdateStatement{
		Table:     tableRef,
		Joins:     joins,
		Sets:      assignments,
		Where:     where,
		Returning: returning,
	}, nil
}

func (d *dmlBuild) renderDelete(rc *gooq.RenderContext, spec gooq.DialectSpec) (string, []any, error) {
	b := d.b
	if !b.unscoped && b.table != nil && b.table.Meta() != nil {
		if softField := b.table.Meta().SoftDeleteField(); softField != nil {
			return d.renderSoftDelete(rc, spec, softField)
		}
	}
	if err := checkTenantJoins(d.scope, b.table, b.joins); err != nil {
		return "", nil, err
	}
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return "", nil, err
	}
	joins, err := d.joinClauses()
	if err != nil {
		return "", nil, err
	}
	where, err := d.whereExprs(nil)
	if err != nil {
		return "", nil, err
	}
	returning, err := d.buildReturning()
	if err != nil {
		return "", nil, err
	}
	stmt := gooq.DeleteStatement{
		Table:     tableRef,
		Joins:     joins,
		Where:     where,
		Returning: returning,
	}
	sqlText, err := spec.RenderDelete(rc, stmt)
	if err != nil {
		return "", nil, err
	}
	if err = rc.Err(); err != nil {
		return "", nil, err
	}
	return sqlText, rc.Args(), nil
}

// renderSoftDelete 把软删 DELETE 改写成 UPDATE deleted_at = now()。
// 赋值在局部构造，渲染期间不写 setValues，也不追加 IS NULL 守卫。
func (d *dmlBuild) renderSoftDelete(rc *gooq.RenderContext, spec gooq.DialectSpec, softField *gooq.FieldMeta) (string, []any, error) {
	b := d.b
	value, ok := softDeleteValue(softField.LocalType)
	if !ok {
		return "", nil, fmt.Errorf("gooq: soft delete column %q has unsupported type %q", softField.ColumnName, softField.LocalType)
	}
	if err := checkTenantJoins(d.scope, b.table, b.joins); err != nil {
		return "", nil, err
	}
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return "", nil, err
	}
	joins, err := d.joinClauses()
	if err != nil {
		return "", nil, err
	}
	where, err := d.whereExprs(nil)
	if err != nil {
		return "", nil, err
	}
	returning, err := d.buildReturning()
	if err != nil {
		return "", nil, err
	}
	stmt := gooq.UpdateStatement{
		Table: tableRef,
		Joins: joins,
		Sets: []gooq.Assignment{{
			Column: softField.ColumnName,
			Value:  value,
		}},
		Where:     where,
		Returning: returning,
	}
	sqlText, err := spec.RenderUpdate(rc, stmt)
	if err != nil {
		return "", nil, err
	}
	if err = rc.Err(); err != nil {
		return "", nil, err
	}
	return sqlText, rc.Args(), nil
}

func (b *DMLBuilder) validateBatchUpdateKeys(keys []string) error {
	for index, row := range b.batchUpdateRows {
		present := make(map[string]columnValue, len(keys))
		for _, cv := range row {
			if slices.Contains(keys, cv.column) {
				present[cv.column] = cv
			}
		}
		record := index + 1
		if len(present) == 0 {
			return fmt.Errorf("gooq: batch update record %d has no key columns", record)
		}
		var missing []string
		for _, key := range keys {
			cv, ok := present[key]
			if !ok {
				missing = append(missing, key)
				continue
			}
			if cv.null {
				return fmt.Errorf("gooq: batch update record %d key %s is NULL", record, key)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("gooq: batch update record %d missing key columns: %s", record, strings.Join(missing, ", "))
		}
	}
	return nil
}

func (b *DMLBuilder) renderBatchDML(spec gooq.DialectSpec) ([]string, [][]any, error) {
	if len(b.joins) > 0 {
		return nil, nil, fmt.Errorf("gooq: batch delete/update does not support JOIN")
	}
	keys := b.updateKeys
	if len(keys) == 0 && b.table.Meta() != nil {
		for _, fm := range b.table.Meta().Fields {
			if fm.Primary {
				keys = append(keys, fm.ColumnName)
			}
		}
	}
	if len(keys) == 0 {
		return nil, nil, fmt.Errorf("gooq: batch update requires primary key or Keys(...)")
	}
	if err := b.validateBatchUpdateKeys(keys); err != nil {
		return nil, nil, err
	}
	var (
		sqls  []string
		argss [][]any
	)
	for _, row := range b.batchUpdateRows {
		var (
			sets  []columnValue
			where []columnValue
		)
		for _, cv := range row {
			if slices.Contains(keys, cv.column) {
				where = append(where, cv)
			} else {
				sets = append(sets, cv)
			}
		}
		if b.kind == dmlUpdate && len(sets) == 0 {
			continue
		}
		rc := gooq.NewRenderContext(spec)
		if err := rc.Err(); err != nil {
			return nil, nil, err
		}
		build := b.newDMLBuild(spec)
		if err := b.rejectTenantSets(spec, build.scope, sets); err != nil {
			return nil, nil, err
		}
		keyExprs, err := build.keyExprs(where)
		if err != nil {
			return nil, nil, err
		}
		var (
			sqlStr string
		)
		switch b.kind {
		case dmlDelete:
			sqlStr, err = build.renderBatchDelete(rc, spec, keyExprs)
		default:
			var stmt gooq.UpdateStatement
			stmt, err = build.updateStatement(sets, keyExprs, false)
			if err == nil {
				sqlStr, err = spec.RenderUpdate(rc, stmt)
			}
			if err == nil {
				err = rc.Err()
			}
		}
		if err != nil {
			return nil, nil, err
		}
		sqls = append(sqls, sqlStr)
		argss = append(argss, rc.Args())
	}
	return sqls, argss, nil
}

func (d *dmlBuild) renderBatchDelete(rc *gooq.RenderContext, spec gooq.DialectSpec, keyExprs []gooq.Expression) (string, error) {
	b := d.b
	var softField *gooq.FieldMeta
	if b.table != nil && b.table.Meta() != nil {
		softField = b.table.Meta().SoftDeleteField()
	}
	if softField != nil && !b.unscoped {
		value, ok := softDeleteValue(softField.LocalType)
		if !ok {
			return "", fmt.Errorf("gooq: soft delete column %q has unsupported type %q", softField.ColumnName, softField.LocalType)
		}
		tableRef, err := d.resolve.TableRef(b.table, d.scope)
		if err != nil {
			return "", err
		}
		where, err := d.whereExprs(keyExprs)
		if err != nil {
			return "", err
		}
		stmt := gooq.UpdateStatement{
			Table: tableRef,
			Sets: []gooq.Assignment{{
				Column: softField.ColumnName,
				Value:  value,
			}},
			Where: where,
		}
		sqlText, err := spec.RenderUpdate(rc, stmt)
		if err != nil {
			return "", err
		}
		if err = rc.Err(); err != nil {
			return "", err
		}
		return sqlText, nil
	}
	tableRef, err := d.resolve.TableRef(b.table, d.scope)
	if err != nil {
		return "", err
	}
	where, err := d.whereExprs(keyExprs)
	if err != nil {
		return "", err
	}
	stmt := gooq.DeleteStatement{
		Table: tableRef,
		Where: where,
	}
	sqlText, err := spec.RenderDelete(rc, stmt)
	if err != nil {
		return "", err
	}
	if err = rc.Err(); err != nil {
		return "", err
	}
	return sqlText, nil
}
