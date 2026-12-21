package dsl

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lanceadd/gooq"
)

func (b *DMLBuilder) installShard(rc *gooq.RenderContext) {
	rc.SwapQueryShard(b.hasShardValue, b.shardingValue)
	rc.SetMainTable(gooq.TableBaseOf(b.table))
}

func (b *DMLBuilder) installTenant(rc *gooq.RenderContext) {
	seedTenant(rc, b.hasCtxTenant, b.ctxTenant)
	if b.untenant {
		rc.PushTenantDisabled()
		return
	}
	if !b.hasTenantIDs {
		return
	}
	rc.PushTenant(b.tenantIDs)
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
	b.installShard(rc)
	b.installTenant(rc)
	var (
		sql  string
		args []any
		err  error
	)
	switch b.kind {
	case dmlInsert:
		sql, args, err = b.renderInsert(rc)
	case dmlInsertFrom:
		sql, args, err = b.renderInsertFrom(rc)
	case dmlUpdate:
		sql, args, err = b.renderUpdate(rc)
	case dmlDelete:
		sql, args, err = b.renderDelete(rc)
	default:
		return "", nil, fmt.Errorf("gooq: unknown dml kind %s", b.kind)
	}
	if err != nil {
		return "", nil, err
	}
	if err = rc.Err(); err != nil {
		return "", nil, err
	}
	return sql, args, nil
}

func (b *DMLBuilder) upsertClause() *gooq.UpsertClause {
	if b.upsert == nil {
		return nil
	}
	updates := make([]gooq.Assignment, 0, len(b.upsert.updateMap))
	for _, column := range slices.Sorted(maps.Keys(b.upsert.updateMap)) {
		updates = append(updates, gooq.Assignment{Column: column, Value: b.upsert.updateMap[column]})
	}
	return &gooq.UpsertClause{
		DoNothing:    b.upsert.doNothing,
		ConflictCols: slices.Clone(b.upsert.conflictCols),
		Updates:      updates,
	}
}

func assignmentsFromColumnValues(values []columnValue) []gooq.Assignment {
	assignments := make([]gooq.Assignment, len(values))
	for i, cv := range values {
		assignments[i] = gooq.Assignment{Column: cv.column, Value: cv.value, Null: cv.null}
	}
	return assignments
}

func (b *DMLBuilder) whereExprs(rc *gooq.RenderContext) []gooq.Expression {
	checkTenantJoins(rc, b.table, b.joins)
	where := make([]gooq.Expression, 0, len(b.conditions)+1)
	for _, c := range b.conditions {
		where = append(where, parenExpr{inner: c})
	}
	where = appendTenantExpr(where, b.table)
	for _, j := range b.joins {
		if !joinSoftDeleteInWhere(j.kind) {
			continue
		}
		where = appendTenantExpr(where, j.table)
	}
	return where
}

func (b *DMLBuilder) joinClauses() []gooq.JoinClause {
	clauses := make([]gooq.JoinClause, 0, len(b.joins))
	for _, j := range b.joins {
		clause := gooq.JoinClause{Kind: j.kind, Table: j.table}
		for _, c := range j.on {
			clause.On = append(clause.On, parenExpr{inner: c})
		}
		if !joinSoftDeleteInWhere(j.kind) {
			clause.On = appendTenantExpr(clause.On, j.table)
		}
		clauses = append(clauses, clause)
	}
	return clauses
}

func (b *DMLBuilder) renderInsertFrom(rc *gooq.RenderContext) (string, []any, error) {
	if err := b.rejectTenantInsertFrom(rc); err != nil {
		return "", nil, err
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
		return "", nil, fmt.Errorf("gooq: insert-from columns is empty")
	}
	spec := rc.Spec()
	if spec == nil {
		return "", nil, rc.Err()
	}
	sqlStr, err := spec.RenderInsert(rc, gooq.InsertStatement{
		Table:     b.table,
		Columns:   columns,
		Query:     b.selectBuilder,
		Returning: b.returning,
	})
	if err != nil {
		return "", nil, err
	}
	return sqlStr, rc.Args(), nil
}

func (b *DMLBuilder) renderInsert(rc *gooq.RenderContext) (string, []any, error) {
	if err := b.rejectTenantInsert(rc); err != nil {
		return "", nil, err
	}
	if err := b.rejectTenantUpsert(rc); err != nil {
		return "", nil, err
	}
	if len(b.insertRows) == 0 {
		return "", nil, fmt.Errorf("gooq: insert data is empty")
	}
	// 一条 SQL 只能表达同一列集合。缺列由 Exec 拆成多条 INSERT，不在这里补 NULL。
	if len(groupInsertRows(b.insertRows)) > 1 {
		return "", nil, fmt.Errorf("gooq: mixed insert columns render multiple SQL, use Exec")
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
		return "", nil, fmt.Errorf("gooq: insert columns is empty")
	}
	rows := make([][]gooq.Value, len(b.insertRows))
	for i, row := range b.insertRows {
		cells := make([]gooq.Value, len(columns))
		for j, column := range columns {
			cell := gooq.Value{Null: true}
			for _, cv := range row {
				if cv.column == column {
					cell = gooq.Value{Value: cv.value, Null: cv.null}
					break
				}
			}
			cells[j] = cell
		}
		rows[i] = cells
	}
	spec := rc.Spec()
	if spec == nil {
		return "", nil, rc.Err()
	}
	sqlStr, err := spec.RenderInsert(rc, gooq.InsertStatement{
		Table:     b.table,
		Columns:   columns,
		Rows:      rows,
		Upsert:    b.upsertClause(),
		Returning: b.returning,
	})
	if err != nil {
		return "", nil, err
	}
	return sqlStr, rc.Args(), nil
}

func (b *DMLBuilder) renderUpdate(rc *gooq.RenderContext) (string, []any, error) {
	if len(b.setValues) == 0 {
		return "", nil, fmt.Errorf("gooq: update data is empty")
	}
	if err := b.rejectTenantSets(rc, b.setValues); err != nil {
		return "", nil, err
	}
	spec := rc.Spec()
	if spec == nil {
		return "", nil, rc.Err()
	}
	sqlStr, err := spec.RenderUpdate(rc, gooq.UpdateStatement{
		Table:     b.table,
		Joins:     b.joinClauses(),
		Sets:      assignmentsFromColumnValues(b.setValues),
		Where:     b.whereExprs(rc),
		Returning: b.returning,
	})
	if err != nil {
		return "", nil, err
	}
	return sqlStr, rc.Args(), nil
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
		b.installShard(rc)
		b.installTenant(rc)
		if err := b.rejectTenantSets(rc, sets); err != nil {
			return nil, nil, err
		}
		whereExprs := make([]gooq.Expression, 0, len(where)+len(b.conditions)+1)
		for _, cv := range where {
			whereExprs = append(whereExprs, batchKeyPredicate{column: cv.column, value: cv.value})
		}
		for _, c := range b.conditions {
			whereExprs = append(whereExprs, parenExpr{inner: c})
		}
		whereExprs = appendTenantExpr(whereExprs, b.table)
		var (
			sqlStr string
			err    error
		)
		switch b.kind {
		case dmlDelete:
			var softField *gooq.FieldMeta
			if b.table.Meta() != nil {
				softField = b.table.Meta().SoftDeleteField()
			}
			if softField != nil && !b.unscoped {
				value, ok := softDeleteValue(softField.LocalType)
				if !ok {
					return nil, nil, fmt.Errorf("gooq: soft delete column %q has unsupported type %q", softField.ColumnName, softField.LocalType)
				}
				sqlStr, err = spec.RenderUpdate(rc, gooq.UpdateStatement{
					Table: b.table,
					Sets: []gooq.Assignment{{
						Column: softField.ColumnName,
						Value:  value,
					}},
					Where: whereExprs,
				})
			} else {
				sqlStr, err = spec.RenderDelete(rc, gooq.DeleteStatement{
					Table: b.table,
					Where: whereExprs,
				})
			}
		default:
			sqlStr, err = spec.RenderUpdate(rc, gooq.UpdateStatement{
				Table: b.table,
				Sets:  assignmentsFromColumnValues(sets),
				Where: whereExprs,
			})
		}
		if err != nil {
			return nil, nil, err
		}
		if err = rc.Err(); err != nil {
			return nil, nil, err
		}
		sqls = append(sqls, sqlStr)
		argss = append(argss, rc.Args())
	}
	return sqls, argss, nil
}

func (b *DMLBuilder) renderDelete(rc *gooq.RenderContext) (string, []any, error) {
	if !b.unscoped && b.table.Meta() != nil {
		if softField := b.table.Meta().SoftDeleteField(); softField != nil {
			return b.renderSoftDelete(rc, softField)
		}
	}
	spec := rc.Spec()
	if spec == nil {
		return "", nil, rc.Err()
	}
	sqlStr, err := spec.RenderDelete(rc, gooq.DeleteStatement{
		Table:     b.table,
		Joins:     b.joinClauses(),
		Where:     b.whereExprs(rc),
		Returning: b.returning,
	})
	if err != nil {
		return "", nil, err
	}
	return sqlStr, rc.Args(), nil
}

// renderSoftDelete 把软删 DELETE 改写成 UPDATE deleted_at = now()。
// 赋值在局部构造，渲染期间不写 setValues，也不追加 IS NULL 守卫。
func (b *DMLBuilder) renderSoftDelete(rc *gooq.RenderContext, softField *gooq.FieldMeta) (string, []any, error) {
	value, ok := softDeleteValue(softField.LocalType)
	if !ok {
		return "", nil, fmt.Errorf("gooq: soft delete column %q has unsupported type %q", softField.ColumnName, softField.LocalType)
	}
	spec := rc.Spec()
	if spec == nil {
		return "", nil, rc.Err()
	}
	sqlStr, err := spec.RenderUpdate(rc, gooq.UpdateStatement{
		Table: b.table,
		Joins: b.joinClauses(),
		Sets: []gooq.Assignment{{
			Column: softField.ColumnName,
			Value:  value,
		}},
		Where:     b.whereExprs(rc),
		Returning: b.returning,
	})
	if err != nil {
		return "", nil, err
	}
	return sqlStr, rc.Args(), nil
}
