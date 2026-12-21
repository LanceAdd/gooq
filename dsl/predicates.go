package dsl

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
)

type parenExpr struct {
	inner gooq.Expression
}

func (e parenExpr) Render(rc *gooq.RenderContext) string {
	sql := rc.Render(e.inner)
	if sql == "" {
		return ""
	}
	return "(" + sql + ")"
}

type tenantPredicateExpr struct {
	table gooq.Table
}

func (e tenantPredicateExpr) Render(rc *gooq.RenderContext) string {
	if rc.TenantDisabled() {
		return ""
	}
	if e.table == nil || e.table.Meta() == nil {
		return ""
	}
	meta := e.table.Meta().TenantField()
	if meta == nil {
		return ""
	}
	ids, ok := rc.TenantIDs()
	if !ok || len(ids) == 0 {
		rc.Fail(fmt.Errorf("gooq: tenant value is required for %q.%s", e.table.TableName(), meta.ColumnName))
		return ""
	}
	for _, id := range ids {
		if err := gooq.CheckTenantValue(meta.LocalType, meta.ColumnName, id); err != nil {
			rc.Fail(err)
			return ""
		}
	}
	column := e.table.Field(meta.ColumnName).Render(rc)
	if len(ids) == 1 {
		return column + " = " + rc.AddArg(ids[0])
	}
	placeholders := make([]string, len(ids))
	for i, id := range ids {
		placeholders[i] = rc.AddArg(id)
	}
	return column + " IN (" + strings.Join(placeholders, ", ") + ")"
}

func appendTenantExpr(exprs []gooq.Expression, table gooq.Table) []gooq.Expression {
	if table == nil || table.Meta() == nil || table.Meta().TenantField() == nil {
		return exprs
	}
	return append(exprs, tenantPredicateExpr{table: table})
}

type softDeletePredicate struct {
	table gooq.Table
	field *gooq.FieldMeta
}

func (p softDeletePredicate) Render(rc *gooq.RenderContext) string {
	column := p.table.Field(p.field.ColumnName).Render(rc)
	switch p.field.LocalType {
	case gooq.LocalTypeDate, gooq.LocalTypeTime, gooq.LocalTypeDatetime:
		return column + " IS NULL"
	case gooq.LocalTypeInt, gooq.LocalTypeUint, gooq.LocalTypeInt32, gooq.LocalTypeUint32,
		gooq.LocalTypeInt64, gooq.LocalTypeUint64, gooq.LocalTypeBigInt:
		return column + " = 0"
	case gooq.LocalTypeBool:
		return column + " = false"
	default:
		rc.Fail(fmt.Errorf("gooq: soft delete column %q has unsupported type %q", p.field.ColumnName, p.field.LocalType))
		return ""
	}
}

type batchKeyPredicate struct {
	column string
	value  any
}

func (p batchKeyPredicate) Render(rc *gooq.RenderContext) string {
	return rc.Quote(p.column) + " = " + rc.AddArg(p.value)
}
