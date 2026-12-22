package dsl

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/lanceadd/gooq"
)

type tenantCtxKey struct{}

// WithTenant 把这次请求的租户值放进 ctx。列名不在 ctx 里。
func WithTenant(ctx context.Context, id any) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, id)
}

// TenantFromContext 读取 WithTenant 放进 ctx 的值。
func TenantFromContext(ctx context.Context) (any, bool) {
	if ctx == nil {
		return nil, false
	}
	id := ctx.Value(tenantCtxKey{})
	if id == nil {
		return nil, false
	}
	return id, true
}

func (b *SelectBuilder) Tenant(ids ...any) *SelectBuilder {
	b.untenant = false
	if len(ids) > 0 {
		b.hasTenantIDs, b.tenantIDs = true, slices.Clone(ids)
	}
	return b
}

func (b *SelectBuilder) UnTenant() *SelectBuilder {
	b.untenant = true
	return b
}

func (b *SelectBuilder) stampTenant(ctx context.Context) {
	b.ctxTenant, b.hasCtxTenant = TenantFromContext(ctx)
}

func (b *DMLBuilder) Tenant(ids ...any) *DMLBuilder {
	b.untenant = false
	if len(ids) > 0 {
		b.hasTenantIDs, b.tenantIDs = true, slices.Clone(ids)
	}
	return b
}

func (b *DMLBuilder) UnTenant() *DMLBuilder {
	b.untenant = true
	return b
}

func (b *DMLBuilder) stampTenant(ctx context.Context) {
	b.ctxTenant, b.hasCtxTenant = TenantFromContext(ctx)
}

// initialTenantScope 是顶层入口的初始租户状态。ctx 只由顶层入口放进来。
func initialTenantScope(hasCtx bool, ctxTenant any) gooq.QueryScope {
	if hasCtx {
		return gooq.QueryScope{TenantIDs: []any{ctxTenant}}
	}
	return gooq.QueryScope{}
}

// effectiveTenantScope 按本层开关盖住外层：UnTenant 禁用整棵子树；有显式值就启用；都没有则继承。
func effectiveTenantScope(inherited gooq.QueryScope, untenant, hasIDs bool, ids []any) gooq.QueryScope {
	if untenant {
		return gooq.QueryScope{TenantDisabled: true}
	}
	if hasIDs {
		return gooq.QueryScope{TenantIDs: slices.Clone(ids)}
	}
	return inherited
}

func tenantMarked(table gooq.Table) bool {
	return table != nil && table.Meta() != nil && table.Meta().TenantField() != nil
}

func appendTenantName(names []string, table gooq.Table) []string {
	if !tenantMarked(table) {
		return names
	}
	name := table.TableName()
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

func checkTenantJoins(scope gooq.QueryScope, main gooq.Table, joins []*joinClause) error {
	if scope.TenantDisabled {
		return nil
	}
	names := appendTenantName(nil, main)
	var blocked string
	for _, j := range joins {
		names = appendTenantName(names, j.table)
		if blocked == "" && (j.kind == gooq.JoinRight || j.kind == gooq.JoinFull) {
			blocked = j.kind.Keyword()
		}
	}
	if len(names) == 0 || blocked == "" {
		return nil
	}
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	return fmt.Errorf(
		"gooq: %s is not supported in a query that touches tenant table %s; swap to LEFT JOIN or call UnTenant()",
		blocked, strings.Join(quoted, ", "))
}

// buildTenantExpr 构造一张表的租户谓词。未标记或租户禁用时返回 nil。
func buildTenantExpr(resolve *gooq.ResolveContext, scope gooq.QueryScope, table gooq.Table) (gooq.Expression, error) {
	if table == nil || table.Meta() == nil {
		return nil, nil
	}
	field := table.Meta().TenantField()
	if field == nil || scope.TenantDisabled {
		return nil, nil
	}
	ids := scope.TenantIDs
	if len(ids) == 0 {
		return nil, fmt.Errorf("gooq: tenant value is required for %q.%s", table.TableName(), field.ColumnName)
	}
	for _, id := range ids {
		if err := gooq.CheckTenantValue(field.LocalType, field.ColumnName, id); err != nil {
			return nil, err
		}
	}
	column := table.Field(field.ColumnName)
	var cond gooq.Expression
	if len(ids) == 1 {
		cond = column.Eq(ids[0])
	} else {
		cond = column.In(ids...)
	}
	return resolve.Expr(cond, scope)
}
