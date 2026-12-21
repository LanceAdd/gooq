package dsl

import (
	"time"

	"github.com/lanceadd/gooq"
)

// joinSoftDeleteInWhere 为 true 时，软删谓词写进 WHERE。外连接写进该 JOIN 的 ON。
func joinSoftDeleteInWhere(kind gooq.JoinKind) bool {
	switch kind {
	case gooq.JoinInner, gooq.JoinInnerLateral, gooq.JoinCrossLateral:
		return true
	default:
		return false
	}
}

func (b *SelectBuilder) softReferenced(table *gooq.TableBase, column string) bool {
	if gooq.ReferencesColumn(b.conditions, table, column) {
		return true
	}
	for _, join := range b.joins {
		if gooq.ReferencesColumn(join.on, table, column) {
			return true
		}
	}
	return false
}

func softDeleteValue(localType gooq.LocalType) (any, bool) {
	switch localType {
	case gooq.LocalTypeDate, gooq.LocalTypeTime, gooq.LocalTypeDatetime:
		return time.Now(), true
	case gooq.LocalTypeInt, gooq.LocalTypeUint, gooq.LocalTypeInt32, gooq.LocalTypeUint32,
		gooq.LocalTypeInt64, gooq.LocalTypeUint64, gooq.LocalTypeBigInt:
		return 1, true
	case gooq.LocalTypeBool:
		return true, true
	default:
		return nil, false
	}
}

// softDeleteExpr 返回一张实表的软删谓词。派生表、已显式接管的表返回 nil。
func (b *SelectBuilder) softDeleteExpr(table gooq.Table) gooq.Expression {
	if b.unscoped || table == nil || table.Meta() == nil {
		return nil
	}
	meta := table.Meta().SoftDeleteField()
	if meta == nil {
		return nil
	}
	base := gooq.TableBaseOf(table)
	if base != nil && b.softReferenced(base, meta.ColumnName) {
		return nil
	}
	return softDeletePredicate{table: table, field: meta}
}
