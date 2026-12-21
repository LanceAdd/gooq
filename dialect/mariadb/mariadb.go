// Package mariadb 提供 MariaDB 方言的实现与函数。
package mariadb

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "mariadb"

// Spec 是 MariaDB 的 SQL 渲染实现。
// MariaDB 10.5 虽然有 RETURNING，这里仍跟 GoFrame 一样不生成它。
type Spec struct{}

var castTypes = map[gooq.LocalType]string{
	gooq.LocalTypeString:   "CHAR",
	gooq.LocalTypeInt:      "SIGNED",
	gooq.LocalTypeInt32:    "SIGNED",
	gooq.LocalTypeInt64:    "SIGNED",
	gooq.LocalTypeBigInt:   "SIGNED",
	gooq.LocalTypeUint:     "UNSIGNED",
	gooq.LocalTypeUint32:   "UNSIGNED",
	gooq.LocalTypeUint64:   "UNSIGNED",
	gooq.LocalTypeFloat32:  "DECIMAL(10, 4)",
	gooq.LocalTypeFloat64:  "DECIMAL(10, 4)",
	gooq.LocalTypeBool:     "UNSIGNED",
	gooq.LocalTypeDate:     "DATE",
	gooq.LocalTypeDatetime: "DATETIME",
	gooq.LocalTypeTime:     "TIME",
	gooq.LocalTypeJson:     "CHAR",
	gooq.LocalTypeJsonb:    "CHAR",
	gooq.LocalTypeBytes:    "BINARY",
	gooq.LocalTypeUUID:     "CHAR(36)",
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) Quote(ident string) string {
	return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
}

// FoldIdent 为 true：列名比较忽略大小写。
// MySQL 家族的列名不区分大小写，反引号也不改变这一点。
// 自定义方言如果同样折叠标识符，也要实现这个方法。
func (Spec) FoldIdent() bool { return true }

func (Spec) Placeholder(int) string { return "?" }

func (Spec) CastType(localType gooq.LocalType) string {
	return sqlgen.CastType(castTypes, localType)
}

func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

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
		parts := make([]string, 0, len(stmt.GroupBy)+len(stmt.GroupExtSets))
		for _, group := range stmt.GroupBy {
			parts = append(parts, rc.Render(group))
		}
		if stmt.GroupExt == gooq.GroupRollup {
			parts = append(parts, sqlgen.RenderGroupExtFlat(rc, stmt.GroupExtSets)...)
			sql.WriteString(" GROUP BY ")
			sql.WriteString(strings.Join(parts, ", "))
			sql.WriteString(" WITH ROLLUP")
		} else {
			if stmt.GroupExt != "" {
				if err := sqlgen.RejectMySQLGroups(Dialect, stmt.GroupExt); err != nil {
					return "", err
				}
				parts = append(parts, sqlgen.RenderGroupExtInline(rc, stmt.GroupExt, stmt.GroupExtSets))
			}
			sql.WriteString(" GROUP BY ")
			sql.WriteString(strings.Join(parts, ", "))
		}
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
			fmt.Fprintf(&sql, " LIMIT 18446744073709551615 OFFSET %d", stmt.Offset)
		} else {
			sql.WriteString(sqlgen.RenderLimitOffset(stmt.Limit, stmt.Offset))
		}
	}
	lock, err := sqlgen.RenderLock(rc, stmt.Lock, sqlgen.LockSyntax{
		ForUpdate: "FOR UPDATE",
		Share:     "LOCK IN SHARE MODE",
		Wait:      true,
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
	keyword := "INSERT"
	if stmt.Upsert != nil && stmt.Upsert.DoNothing {
		keyword = "INSERT IGNORE"
	}
	sql.WriteString(keyword)
	sql.WriteString(" INTO ")
	sql.WriteString(rc.RenderTable(stmt.Table))
	sql.WriteString(" (")
	sql.WriteString(sqlgen.QuoteColumns(rc, stmt.Columns))
	sql.WriteString(") VALUES ")
	sql.WriteString(sqlgen.RenderInsertRows(rc, stmt.Rows))
	if stmt.Upsert != nil && !stmt.Upsert.DoNothing {
		sets, err := sqlgen.RenderUpsertSets(rc, stmt.Upsert.Updates)
		if err != nil {
			return "", err
		}
		sql.WriteString(" ON DUPLICATE KEY UPDATE ")
		sql.WriteString(sets)
	}
	returning, err := sqlgen.RenderReturning(rc, "", stmt.Returning)
	if err != nil {
		return "", err
	}
	sql.WriteString(returning)
	return sql.String(), nil
}

func (Spec) RenderUpdate(rc *gooq.RenderContext, stmt gooq.UpdateStatement) (string, error) {
	var sql strings.Builder
	sql.WriteString("UPDATE ")
	sql.WriteString(rc.RenderTable(stmt.Table))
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
	sql.WriteString(" SET ")
	sql.WriteString(sqlgen.RenderAssignments(rc, stmt.Sets))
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

func (Spec) RenderDelete(rc *gooq.RenderContext, stmt gooq.DeleteStatement) (string, error) {
	target := rc.RenderTable(stmt.Table)
	var sql strings.Builder
	if len(stmt.Joins) == 0 {
		sql.WriteString("DELETE FROM ")
		sql.WriteString(target)
	} else {
		alias := target
		if name := stmt.Table.AliasName(); name != "" {
			alias = rc.Quote(name)
		}
		sql.WriteString("DELETE ")
		sql.WriteString(alias)
		sql.WriteString(" FROM ")
		sql.WriteString(target)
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
	}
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
	return "SELECT EXISTS (" + inner + ")", nil
}

// RenderCreateTableLike 复制表结构。LIKE 同时复制索引和默认值，不复制数据。
func (Spec) RenderCreateTableLike(rc *gooq.RenderContext, template, target string) (string, error) {
	return "CREATE TABLE IF NOT EXISTS " + rc.Quote(target) +
		" LIKE " + rc.Quote(template), nil
}

// QuoteLiteral 转义 MySQL 字符串字面量。
// 默认 sql_mode 把反斜杠当转义符，所以同时转义 \ 和 '。
// NO_BACKSLASH_ESCAPES 打开时反斜杠是普通字符，这里仍会加倍，多写出一个反斜杠。
func (Spec) QuoteLiteral(s string) string { return quoteLiteralMySQL(s) }

func quoteLiteralMySQL(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `'`, `''`)
	return "'" + replacer.Replace(s) + "'"
}
