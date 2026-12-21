// Package gaussdb 提供 GaussDB（openGauss）方言的实现与函数。
package gaussdb

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "gaussdb"

// Spec 是 GaussDB（openGauss）的 SQL 渲染实现。
// openGauss 没有 ON CONFLICT。冲突更新写成 ON DUPLICATE KEY UPDATE，本次插入值写成 VALUES(col)。
// 单条语句表达不了 DO NOTHING，DoNothing 返回错误。
type Spec struct{}

var castTypes = map[gooq.LocalType]string{
	gooq.LocalTypeString:   "TEXT",
	gooq.LocalTypeInt:      "INTEGER",
	gooq.LocalTypeInt32:    "INTEGER",
	gooq.LocalTypeInt64:    "BIGINT",
	gooq.LocalTypeBigInt:   "BIGINT",
	gooq.LocalTypeUint:     "BIGINT",
	gooq.LocalTypeUint32:   "BIGINT",
	gooq.LocalTypeUint64:   "NUMERIC(20)",
	gooq.LocalTypeFloat32:  "REAL",
	gooq.LocalTypeFloat64:  "DOUBLE PRECISION",
	gooq.LocalTypeBool:     "BOOLEAN",
	gooq.LocalTypeDate:     "DATE",
	gooq.LocalTypeDatetime: "TIMESTAMP",
	gooq.LocalTypeTime:     "TIME",
	gooq.LocalTypeJson:     "JSON",
	gooq.LocalTypeJsonb:    "JSONB",
	gooq.LocalTypeBytes:    "BYTEA",
	gooq.LocalTypeUUID:     "UUID",
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) Quote(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func (Spec) Placeholder(n int) string { return fmt.Sprintf("$%d", n) }

func (Spec) CastType(localType gooq.LocalType) string {
	return sqlgen.CastType(castTypes, localType)
}

func (Spec) ShareLock() string { return "FOR SHARE" }

func (Spec) RenderRowLockWait(wait gooq.RowLockWait) (string, error) {
	return sqlgen.RenderRowLockWait(Dialect, wait)
}

func (Spec) RenderExists(_ *gooq.RenderContext, subSQL string) string {
	return sqlgen.RenderSelectExists(subSQL)
}

func (Spec) Returning() string { return "RETURNING" }

func (Spec) RenderLimit(rc *gooq.RenderContext, limit, offset int) string {
	return sqlgen.RenderLimitOffset(rc, limit, offset)
}

func (Spec) InsertKeyword(bool) string { return "INSERT" }

// RenderCreateTableLike 复制表结构。INCLUDING ALL 带上默认值、约束和索引。
func (Spec) RenderCreateTableLike(rc *gooq.RenderContext, template, target string) (string, error) {
	return "CREATE TABLE IF NOT EXISTS " + rc.Quote(target) +
		" (LIKE " + rc.Quote(template) + " INCLUDING ALL)", nil
}

// UpsertConflictTarget 为 false：openGauss 写的是 ON DUPLICATE KEY UPDATE，不读冲突目标。
func (Spec) UpsertConflictTarget() bool { return false }

// RenderUpsert 渲染 ON DUPLICATE KEY UPDATE。
// 冲突列不写进 SQL，由主键或唯一键决定。DoNothing 没有对应子句。
func (Spec) RenderUpsert(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	if clause.DoNothing {
		return "", fmt.Errorf("gooq: INSERT IGNORE is not supported by dialect %s", Dialect)
	}
	sets, err := sqlgen.RenderUpsertSets(rc, clause.Updates)
	if err != nil {
		return "", err
	}
	return " ON DUPLICATE KEY UPDATE " + sets, nil
}

// RenderExcluded 渲染本次插入的列值。openGauss 使用 VALUES(col)，不是 EXCLUDED.col。
func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

func (Spec) RenderDelete(_ *gooq.RenderContext, target string, joins []gooq.JoinRender, where string) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		return "", fmt.Errorf("gooq: DELETE with an outer join is not supported by dialect %s", Dialect)
	}
	if len(joins) == 0 {
		return sqlgen.RenderDeleteFrom(target, where), nil
	}
	tables := make([]string, len(joins))
	var ons []string
	for i, join := range joins {
		tables[i] = join.Table
		if join.On != "" {
			ons = append(ons, join.On)
		}
	}
	sqlStr := "DELETE FROM " + target + " USING " + strings.Join(tables, ", ")
	if where != "" {
		ons = append(ons, where)
	}
	if len(ons) > 0 {
		sqlStr += " WHERE " + strings.Join(ons, " AND ")
	}
	return sqlStr, nil
}

func (Spec) QuoteLiteral(s string) string { return sqlgen.QuoteLiteralStandard(s) }

func (Spec) RenderUpdate(_ *gooq.RenderContext, target, sets, where string, joins []gooq.JoinRender) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", Dialect)
	}
	return sqlgen.RenderUpdateFrom(target, sets, where, joins), nil
}

func (Spec) JoinKeyword(keyword string) string { return keyword }

func (Spec) SupportsGroup(string) error { return nil }

func (Spec) RollupWith() bool { return false }

func (Spec) OmitLock() bool { return false }
