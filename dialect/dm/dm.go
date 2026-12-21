// Package dm 提供达梦方言的实现与函数。
package dm

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "dm"

// Spec 是达梦的 SQL 渲染实现。
// 未加引号的对象名在达梦里折成大写。这里一律写成大写双引号，从而对上这种存储形式。
// 显式用小写引号建出来的对象对不上。
// 冲突插入写成 MERGE，必须给出冲突列。达梦没有 RETURNING。
type Spec struct{}

var castTypes = map[gooq.LocalType]string{
	gooq.LocalTypeString:   "VARCHAR",
	gooq.LocalTypeInt:      "INT",
	gooq.LocalTypeInt32:    "INT",
	gooq.LocalTypeInt64:    "BIGINT",
	gooq.LocalTypeBigInt:   "BIGINT",
	gooq.LocalTypeUint:     "BIGINT",
	gooq.LocalTypeUint32:   "BIGINT",
	gooq.LocalTypeUint64:   "DECIMAL(20)",
	gooq.LocalTypeFloat32:  "REAL",
	gooq.LocalTypeFloat64:  "DOUBLE",
	gooq.LocalTypeBool:     "BIT",
	gooq.LocalTypeDate:     "DATE",
	gooq.LocalTypeDatetime: "TIMESTAMP",
	gooq.LocalTypeTime:     "TIME",
	gooq.LocalTypeJson:     "VARCHAR",
	gooq.LocalTypeJsonb:    "VARCHAR",
	gooq.LocalTypeBytes:    "VARBINARY",
	gooq.LocalTypeUUID:     "VARCHAR(36)",
}

func (Spec) Name() gooq.Dialect { return Dialect }

// Quote 用大写双引号包裹标识符。
func (Spec) Quote(ident string) string {
	return `"` + strings.ToUpper(strings.ReplaceAll(ident, `"`, `""`)) + `"`
}

// FoldIdent 为 true：Quote 会把标识符折成大写，大小写不同的写法是同一列。
func (Spec) FoldIdent() bool { return true }

func (Spec) Placeholder(int) string { return "?" }

func (Spec) CastType(localType gooq.LocalType) string {
	return sqlgen.CastType(castTypes, localType)
}

// RenderExcluded 渲染 MERGE 源表里的本次插入列。
func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "T2." + rc.Quote(column)
}

// UpsertConflictTarget 为 true：MERGE 的 ON 使用调用方给出的冲突列。
func (Spec) UpsertConflictTarget() bool { return true }

// ReleaseSavepoint 为 false：达梦没有 RELEASE SAVEPOINT。
// 嵌套事务提交时保留保存点，由外层事务结束或同名保存点覆盖。
func (Spec) ReleaseSavepoint() bool { return false }

func (Spec) RenderSelect(rc *gooq.RenderContext, stmt gooq.SelectStatement) (string, error) {
	var sql strings.Builder
	sql.WriteString(sqlgen.RenderCTEs(rc, stmt.CTEs, stmt.Recursive))
	sql.WriteString("SELECT ")
	if stmt.Distinct {
		sql.WriteString("DISTINCT ")
	}
	if len(stmt.Fields) == 0 {
		sql.WriteString("*")
	} else {
		sql.WriteString(sqlgen.RenderList(rc, stmt.Fields))
	}
	sql.WriteString(" FROM ")
	sql.WriteString(rc.RenderTable(stmt.From))
	for _, join := range stmt.Joins {
		sql.WriteString(" ")
		sql.WriteString(join.Kind.Keyword())
		sql.WriteString(" ")
		sql.WriteString(rc.RenderTable(join.Table))
		if on := sqlgen.RenderAndList(rc, join.On); on != "" {
			sql.WriteString(" ON ")
			sql.WriteString(on)
		}
	}
	if where := sqlgen.RenderAndList(rc, stmt.Where); where != "" {
		sql.WriteString(" WHERE ")
		sql.WriteString(where)
	}
	if len(stmt.GroupBy) > 0 || stmt.GroupExt != "" {
		parts := make([]string, 0, len(stmt.GroupBy)+1)
		for _, group := range stmt.GroupBy {
			parts = append(parts, rc.Render(group))
		}
		if stmt.GroupExt != "" {
			parts = append(parts, sqlgen.RenderGroupExtInline(rc, stmt.GroupExt, stmt.GroupExtSets))
		}
		sql.WriteString(" GROUP BY ")
		sql.WriteString(strings.Join(parts, ", "))
	}
	if having := sqlgen.RenderAndList(rc, stmt.Having); having != "" {
		sql.WriteString(" HAVING ")
		sql.WriteString(having)
	}
	for _, setOp := range stmt.SetOps {
		sql.WriteString(" ")
		sql.WriteString(string(setOp.Op))
		sql.WriteString(" ")
		sql.WriteString(rc.RenderQuery(setOp.Query))
	}
	if len(stmt.OrderBy) > 0 {
		sql.WriteString(" ORDER BY ")
		sql.WriteString(sqlgen.RenderExprList(rc, stmt.OrderBy))
	}
	if stmt.Limit > 0 || stmt.Offset > 0 {
		if stmt.Limit <= 0 && stmt.Offset > 0 {
			fmt.Fprintf(&sql, " OFFSET %d ROWS", stmt.Offset)
		} else {
			sql.WriteString(sqlgen.RenderLimitOffset(stmt.Limit, stmt.Offset))
		}
	}
	lock, err := sqlgen.RenderLock(rc, stmt.Lock, sqlgen.LockSyntax{
		ForUpdate: "FOR UPDATE",
		Share:     "FOR SHARE",
	})
	if err != nil {
		return "", err
	}
	if lock != "" {
		sql.WriteString(" ")
		sql.WriteString(lock)
	}
	return sql.String(), nil
}

func (Spec) RenderInsert(rc *gooq.RenderContext, stmt gooq.InsertStatement) (string, error) {
	var sql strings.Builder
	if stmt.Query != nil {
		sql.WriteString("INSERT INTO ")
		sql.WriteString(rc.RenderTable(stmt.Table))
		sql.WriteString(" (")
		sql.WriteString(sqlgen.QuoteColumns(rc, stmt.Columns))
		sql.WriteString(") ")
		sql.WriteString(rc.RenderQuery(stmt.Query))
		returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
		if err != nil {
			return "", err
		}
		sql.WriteString(returning)
		return sql.String(), nil
	}
	if stmt.Upsert == nil {
		sql.WriteString("INSERT INTO ")
		sql.WriteString(rc.RenderTable(stmt.Table))
		sql.WriteString(" (")
		sql.WriteString(sqlgen.QuoteColumns(rc, stmt.Columns))
		sql.WriteString(") VALUES ")
		sql.WriteString(sqlgen.RenderInsertRows(rc, stmt.Rows))
		returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
		if err != nil {
			return "", err
		}
		sql.WriteString(returning)
		return sql.String(), nil
	}
	if len(stmt.Upsert.ConflictCols) == 0 {
		return "", fmt.Errorf("gooq: dialect %s requires a conflict target for MERGE", Dialect)
	}
	if len(stmt.Columns) == 0 || len(stmt.Rows) == 0 {
		return "", fmt.Errorf("gooq: dialect %s MERGE insert is empty", Dialect)
	}
	quotedCols := make([]string, len(stmt.Columns))
	for i, column := range stmt.Columns {
		quotedCols[i] = rc.Quote(column)
	}
	selects := make([]string, len(stmt.Rows))
	for i, row := range stmt.Rows {
		parts := make([]string, len(stmt.Columns))
		for j := range stmt.Columns {
			cell := sqlgen.RenderValue(rc, row[j])
			if i == 0 {
				parts[j] = cell + " AS " + quotedCols[j]
				continue
			}
			parts[j] = cell
		}
		selects[i] = "SELECT " + strings.Join(parts, ", ") + " FROM DUAL"
	}
	ons := make([]string, len(stmt.Upsert.ConflictCols))
	for i, key := range stmt.Upsert.ConflictCols {
		column, ok := matchColumn(stmt.Columns, key)
		if !ok {
			return "", fmt.Errorf("gooq: MERGE conflict column %q is not in the insert list", key)
		}
		quoted := rc.Quote(column)
		ons[i] = "T1." + quoted + " = T2." + quoted
	}
	values := make([]string, len(quotedCols))
	for i, quoted := range quotedCols {
		values[i] = "T2." + quoted
	}
	sql.WriteString("MERGE INTO ")
	sql.WriteString(rc.RenderTable(stmt.Table))
	sql.WriteString(" T1 USING (")
	sql.WriteString(strings.Join(selects, " UNION ALL "))
	sql.WriteString(") T2 ON (")
	sql.WriteString(strings.Join(ons, " AND "))
	sql.WriteString(") WHEN NOT MATCHED THEN INSERT(")
	sql.WriteString(strings.Join(quotedCols, ", "))
	sql.WriteString(") VALUES (")
	sql.WriteString(strings.Join(values, ", "))
	sql.WriteString(")")
	if !stmt.Upsert.DoNothing {
		if len(stmt.Upsert.Updates) == 0 {
			return "", fmt.Errorf("gooq: dialect %s MERGE update is empty", Dialect)
		}
		sets := make([]string, len(stmt.Upsert.Updates))
		for i, update := range stmt.Upsert.Updates {
			sets[i] = "T1." + rc.Quote(update.Column) + " = " + sqlgen.RenderValue(rc, gooq.Value{Value: update.Value, Null: update.Null})
		}
		sql.WriteString(" WHEN MATCHED THEN UPDATE SET ")
		sql.WriteString(strings.Join(sets, ", "))
	}
	returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
	if err != nil {
		return "", err
	}
	sql.WriteString(returning)
	return sql.String(), nil
}

func matchColumn(columns []string, name string) (string, bool) {
	for _, column := range columns {
		if strings.EqualFold(column, name) {
			return column, true
		}
	}
	return "", false
}

func (Spec) RenderUpdate(rc *gooq.RenderContext, stmt gooq.UpdateStatement) (string, error) {
	if sqlgen.JoinsHaveOuter(stmt.Joins) {
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", Dialect)
	}
	var sql strings.Builder
	sql.WriteString("UPDATE ")
	sql.WriteString(rc.RenderTable(stmt.Table))
	sql.WriteString(" SET ")
	sql.WriteString(sqlgen.RenderAssignments(rc, stmt.Sets))
	if len(stmt.Joins) > 0 {
		tables := make([]string, len(stmt.Joins))
		ons := make([]string, 0, len(stmt.Joins)+1)
		for i, join := range stmt.Joins {
			tables[i] = rc.RenderTable(join.Table)
			if on := sqlgen.RenderAndList(rc, join.On); on != "" {
				ons = append(ons, on)
			}
		}
		sql.WriteString(" FROM ")
		sql.WriteString(strings.Join(tables, ", "))
		if where := sqlgen.RenderAndList(rc, stmt.Where); where != "" {
			ons = append(ons, where)
		}
		if len(ons) > 0 {
			sql.WriteString(" WHERE ")
			sql.WriteString(strings.Join(ons, " AND "))
		}
	} else if where := sqlgen.RenderAndList(rc, stmt.Where); where != "" {
		sql.WriteString(" WHERE ")
		sql.WriteString(where)
	}
	returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
	if err != nil {
		return "", err
	}
	sql.WriteString(returning)
	return sql.String(), nil
}

func (Spec) RenderDelete(rc *gooq.RenderContext, stmt gooq.DeleteStatement) (string, error) {
	if len(stmt.Joins) > 0 {
		return "", fmt.Errorf("gooq: DELETE with JOIN is not supported by dialect %s", Dialect)
	}
	var sql strings.Builder
	sql.WriteString("DELETE FROM ")
	sql.WriteString(rc.RenderTable(stmt.Table))
	if where := sqlgen.RenderAndList(rc, stmt.Where); where != "" {
		sql.WriteString(" WHERE ")
		sql.WriteString(where)
	}
	returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
	if err != nil {
		return "", err
	}
	sql.WriteString(returning)
	return sql.String(), nil
}

func (Spec) RenderExists(rc *gooq.RenderContext, stmt gooq.SelectStatement) (string, error) {
	inner, err := (Spec{}).RenderSelect(rc, stmt)
	if err != nil {
		return "", err
	}
	return "SELECT COUNT(*) FROM (" + inner + ") WHERE ROWNUM = 1", nil
}

func (Spec) QuoteLiteral(s string) string { return sqlgen.QuoteLiteralStandard(s) }
