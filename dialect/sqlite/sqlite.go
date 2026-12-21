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

func (Spec) ShareLock() string { return "" }

func (Spec) RenderExists(_ *gooq.RenderContext, subSQL string) string {
	return sqlgen.RenderSelectExists(subSQL)
}

func (Spec) Returning() string { return "RETURNING" }

func (Spec) RenderLimit(rc *gooq.RenderContext, limit, offset int) string {
	if limit <= 0 && offset > 0 {
		return fmt.Sprintf(" LIMIT -1 OFFSET %d", offset)
	}
	return sqlgen.RenderLimitOffset(rc, limit, offset)
}

func (Spec) InsertKeyword(bool) string { return "INSERT" }

func (Spec) RenderUpsert(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	return sqlgen.RenderConflict(rc, clause)
}

// UpsertConflictTarget 为 true：ON CONFLICT 使用调用方给出的冲突列。
func (Spec) UpsertConflictTarget() bool { return true }

func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "EXCLUDED." + rc.Quote(column)
}

func (Spec) RenderDelete(rc *gooq.RenderContext, target string, joins []gooq.JoinRender, where string) (string, error) {
	if len(joins) > 0 {
		return "", fmt.Errorf("gooq: DELETE with JOIN is not supported by dialect %s", Dialect)
	}
	return sqlgen.RenderDeleteFrom(target, where), nil
}

func (Spec) QuoteLiteral(s string) string { return sqlgen.QuoteLiteralStandard(s) }

func (Spec) RenderUpdate(_ *gooq.RenderContext, target, sets, where string, joins []gooq.JoinRender) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", Dialect)
	}
	return sqlgen.RenderUpdateFrom(target, sets, where, joins), nil
}

// JoinKeyword 原样返回连接关键字。LATERAL 由渲染阶段拒绝。
func (Spec) JoinKeyword(keyword string) string { return keyword }

// RejectLateralJoin 为 true：渲染阶段拒绝 LATERAL 连接。
func (Spec) RejectLateralJoin() bool { return true }

func (Spec) SupportsGroup(ext string) error {
	if ext == "" {
		return nil
	}
	return fmt.Errorf("gooq: %s is not supported by dialect %s", ext, Dialect)
}

func (Spec) RollupWith() bool { return false }

func (Spec) OmitLock() bool { return true }
