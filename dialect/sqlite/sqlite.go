// Package sqlite 提供 SQLite 方言的实现与函数。
package sqlite

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "sqlite"

type Spec struct{}

var castTypes = map[gooq.LocalType]string{
	gooq.LocalTypeString:   "TEXT",
	gooq.LocalTypeInt:      "INTEGER",
	gooq.LocalTypeInt32:    "INTEGER",
	gooq.LocalTypeInt64:    "INTEGER",
	gooq.LocalTypeBigInt:   "INTEGER",
	gooq.LocalTypeUint:     "INTEGER",
	gooq.LocalTypeUint32:   "INTEGER",
	gooq.LocalTypeUint64:   "INTEGER",
	gooq.LocalTypeFloat32:  "REAL",
	gooq.LocalTypeFloat64:  "REAL",
	gooq.LocalTypeBool:     "INTEGER",
	gooq.LocalTypeDate:     "TEXT",
	gooq.LocalTypeDatetime: "TEXT",
	gooq.LocalTypeTime:     "TEXT",
	gooq.LocalTypeJson:     "TEXT",
	gooq.LocalTypeJsonb:    "TEXT",
	gooq.LocalTypeBytes:    "BLOB",
	gooq.LocalTypeUUID:     "TEXT",
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) Quote(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// FoldIdent 为 true：SQLite 的 ASCII 列名不区分大小写。
func (Spec) FoldIdent() bool { return true }

func (Spec) Placeholder(int) string { return "?" }

func (Spec) CastType(localType gooq.LocalType) string {
	return sqlgen.CastType(castTypes, localType)
}

func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "EXCLUDED." + rc.Quote(column)
}

// UpsertConflictTarget 为 true：ON CONFLICT 使用调用方给出的冲突列。
func (Spec) UpsertConflictTarget() bool { return true }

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
		if join.Kind.IsLateral() {
			return "", fmt.Errorf("gooq: LATERAL join is not supported by dialect %s", Dialect)
		}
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
		parts := make([]string, 0, len(stmt.GroupBy))
		for _, group := range stmt.GroupBy {
			parts = append(parts, rc.Render(group))
		}
		if stmt.GroupExt != "" {
			return "", fmt.Errorf("gooq: %s is not supported by dialect %s", stmt.GroupExt, Dialect)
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
			fmt.Fprintf(&sql, " LIMIT -1 OFFSET %d", stmt.Offset)
		} else {
			sql.WriteString(sqlgen.RenderLimitOffset(stmt.Limit, stmt.Offset))
		}
	}
	lock, err := sqlgen.RenderLock(rc, stmt.Lock, sqlgen.LockSyntax{
		ForUpdate: "FOR UPDATE",
		Omit:      true,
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
		returning, err := sqlgen.RenderReturning(rc, "RETURNING", stmt.Returning)
		if err != nil {
			return "", err
		}
		sql.WriteString(returning)
		return sql.String(), nil
	}
	sql.WriteString("INSERT INTO ")
	sql.WriteString(rc.RenderTable(stmt.Table))
	sql.WriteString(" (")
	sql.WriteString(sqlgen.QuoteColumns(rc, stmt.Columns))
	sql.WriteString(") VALUES ")
	sql.WriteString(sqlgen.RenderInsertRows(rc, stmt.Rows))
	if stmt.Upsert != nil {
		upsertSQL, err := sqlgen.RenderConflict(rc, *stmt.Upsert)
		if err != nil {
			return "", err
		}
		sql.WriteString(upsertSQL)
	}
	returning, err := sqlgen.RenderReturning(rc, "RETURNING", stmt.Returning)
	if err != nil {
		return "", err
	}
	sql.WriteString(returning)
	return sql.String(), nil
}

func (Spec) RenderUpdate(rc *gooq.RenderContext, stmt gooq.UpdateStatement) (string, error) {
	if sqlgen.JoinsHaveOuter(stmt.Joins) {
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", Dialect)
	}
	if sqlgen.JoinsHaveLateral(stmt.Joins) {
		return "", fmt.Errorf("gooq: LATERAL join is not supported by dialect %s", Dialect)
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
	returning, err := sqlgen.RenderReturning(rc, "RETURNING", stmt.Returning)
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
	returning, err := sqlgen.RenderReturning(rc, "RETURNING", stmt.Returning)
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
	return "SELECT EXISTS (" + inner + ")", nil
}

func (Spec) QuoteLiteral(s string) string { return sqlgen.QuoteLiteralStandard(s) }
