// Package oceanbase 提供 OceanBase MySQL 模式方言的实现与函数。
package oceanbase

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "oceanbase"

// Spec 是 OceanBase MySQL 模式的 SQL 渲染实现。
// OceanBase 使用 MySQL 协议，当前语句形状与 MySQL 相同。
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

func (Spec) ShareLock() string { return "LOCK IN SHARE MODE" }

func (Spec) RenderExists(_ *gooq.RenderContext, subSQL string) string {
	return sqlgen.RenderSelectExists(subSQL)
}

func (Spec) Returning() string { return "" }

// RenderLimit 渲染 LIMIT/OFFSET。只有偏移时用最大无符号 bigint 表示不限制行数。
func (Spec) RenderLimit(rc *gooq.RenderContext, limit, offset int) string {
	if limit <= 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT 18446744073709551615 OFFSET %d", offset)
	}
	return sqlgen.RenderLimitOffset(rc, limit, offset)
}

// RenderCreateTableLike 复制表结构。LIKE 同时复制索引和默认值，不复制数据。
func (Spec) RenderCreateTableLike(rc *gooq.RenderContext, template, target string) (string, error) {
	return "CREATE TABLE IF NOT EXISTS " + rc.Quote(target) +
		" LIKE " + rc.Quote(template), nil
}

func (Spec) InsertKeyword(doNothing bool) string {
	if doNothing {
		return "INSERT IGNORE"
	}
	return "INSERT"
}

func (Spec) RenderUpsert(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	if clause.DoNothing {
		return "", nil
	}
	sets, err := sqlgen.RenderUpsertSets(rc, clause.Updates)
	if err != nil {
		return "", err
	}
	return " ON DUPLICATE KEY UPDATE " + sets, nil
}

func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

func (Spec) RenderDelete(_ *gooq.RenderContext, target string, joins []gooq.JoinRender, where string) (string, error) {
	if len(joins) == 0 {
		return sqlgen.RenderDeleteFrom(target, where), nil
	}
	sqlStr := "DELETE " + deleteTargetAlias(target) + " FROM " + target + " " + renderJoined(joins)
	if where != "" {
		sqlStr += " WHERE " + where
	}
	return sqlStr, nil
}

// QuoteLiteral 转义 MySQL 字符串字面量。
// 默认 sql_mode 把反斜杠当转义符，所以同时转义 \ 和 '。
// NO_BACKSLASH_ESCAPES 打开时反斜杠是普通字符，这里仍会加倍，多写出一个反斜杠。
func (Spec) QuoteLiteral(s string) string { return quoteLiteralMySQL(s) }

func quoteLiteralMySQL(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `'`, `''`)
	return "'" + replacer.Replace(s) + "'"
}

func deleteTargetAlias(target string) string {
	const marker = " AS "
	if index := strings.LastIndex(target, marker); index >= 0 {
		return target[index+len(marker):]
	}
	return target
}

func renderJoined(joins []gooq.JoinRender) string {
	parts := make([]string, 0, len(joins))
	for _, join := range joins {
		part := join.Kind.Keyword() + " " + join.Table
		if join.On != "" {
			part += " ON " + join.On
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, " ")
}

// UpdateJoinsBeforeSet 为 true：带 JOIN 的 UPDATE 把连接写在 SET 前面。
// 调用方据此把位置参数排成 JOIN、SET、WHERE。
// 自定义方言如果写出同样的语句形状，也要实现这个方法。编号占位符不要实现。
func (Spec) UpdateJoinsBeforeSet() bool { return true }

func (Spec) RenderUpdate(_ *gooq.RenderContext, target, sets, where string, joins []gooq.JoinRender) (string, error) {
	if len(joins) == 0 {
		return sqlgen.RenderUpdateBase(target, sets, where), nil
	}
	sqlStr := "UPDATE " + target + " " + renderJoined(joins) + " SET " + sets
	if where != "" {
		sqlStr += " WHERE " + where
	}
	return sqlStr, nil
}

func (Spec) SupportsGroup(ext string) error {
	return sqlgen.RejectMySQLGroups(Dialect, ext)
}

func (Spec) RollupWith() bool { return true }

func (Spec) OmitLock() bool { return false }

// RenderRowLockWait 渲染 SKIP LOCKED 或 NOWAIT。
func (Spec) RenderRowLockWait(wait gooq.RowLockWait) (string, error) {
	return sqlgen.RenderRowLockWait(Dialect, wait)
}
