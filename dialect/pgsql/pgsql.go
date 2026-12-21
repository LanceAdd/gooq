// Package pgsql 提供 PostgreSQL 方言的实现与函数。
package pgsql

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "pgsql"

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

// RenderRowLockWait 渲染 SKIP LOCKED 或 NOWAIT。GaussDB 嵌入本类型，沿用同一子句。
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

func (Spec) RenderUpsert(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	return sqlgen.RenderConflict(rc, clause)
}

// UpsertConflictTarget 为 true：ON CONFLICT 使用调用方给出的冲突列。
func (Spec) UpsertConflictTarget() bool { return true }

func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "EXCLUDED." + rc.Quote(column)
}

// GaussDB 嵌入本方法，错误里的方言名取渲染上下文。
func (Spec) RenderDelete(rc *gooq.RenderContext, target string, joins []gooq.JoinRender, where string) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		name := Dialect
		if rc != nil && rc.Dialect() != "" {
			name = rc.Dialect()
		}
		return "", fmt.Errorf("gooq: DELETE with an outer join is not supported by dialect %s", name)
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

// GaussDB 嵌入本方法，错误里的方言名取渲染上下文。
func (Spec) RenderUpdate(rc *gooq.RenderContext, target, sets, where string, joins []gooq.JoinRender) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		name := Dialect
		if rc != nil && rc.Dialect() != "" {
			name = rc.Dialect()
		}
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", name)
	}
	return sqlgen.RenderUpdateFrom(target, sets, where, joins), nil
}

func (Spec) JoinKeyword(keyword string) string { return keyword }

func (Spec) SupportsGroup(string) error { return nil }

func (Spec) RollupWith() bool { return false }

func (Spec) OmitLock() bool { return false }
