package dsl

import (
	"fmt"

	"github.com/lanceadd/gooq"
)

func (b *SelectBuilder) dialectSpec() gooq.DialectSpec {
	if b.executor == nil {
		return nil
	}
	return b.executor.Dialect()
}

func (b *SelectBuilder) topTenantScope() gooq.QueryScope {
	return initialTenantScope(b.hasCtxTenant, b.ctxTenant)
}

func (b *SelectBuilder) buildStatement() (*gooq.SelectStatement, error) {
	ref, err := b.BuildQuery(b.topTenantScope())
	if err != nil {
		return nil, err
	}
	return ref.Statement, nil
}

// ToSql 用指定方言实现渲染 SQL，不修改构建器状态。
func (b *SelectBuilder) ToSql(spec gooq.DialectSpec) (string, []any, error) {
	if b.buildErr != nil {
		return "", nil, b.buildErr
	}
	rc := gooq.NewRenderContext(spec)
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	stmt, err := b.buildStatement()
	if err != nil {
		return "", nil, err
	}
	return renderSelectStatement(rc, spec, stmt)
}

func renderSelectStatement(rc *gooq.RenderContext, spec gooq.DialectSpec, stmt *gooq.SelectStatement) (string, []any, error) {
	sqlText, err := spec.RenderSelect(rc, *stmt)
	if err != nil {
		return "", nil, err
	}
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	return sqlText, rc.Args(), nil
}

// BuildQuery 把构建器转成语句数据。scope 是外层继承下来的有效租户状态。
// 租户谓词与分片物理名在这里算死；子查询用继承后的租户状态递归转换。
func (b *SelectBuilder) BuildQuery(scope gooq.QueryScope) (gooq.QueryRef, error) {
	if b.buildErr != nil {
		return gooq.QueryRef{}, b.buildErr
	}
	tenant := effectiveTenantScope(scope, b.untenant, b.hasTenantIDs, b.tenantIDs)
	if err := checkTenantJoins(tenant, b.from, b.joins); err != nil {
		return gooq.QueryRef{}, err
	}
	resolve := gooq.NewResolveContext(gooq.TableBaseOf(b.from), b.hasShardValue, b.shardingValue)
	stmt := gooq.SelectStatement{
		Recursive: b.recursive,
		Distinct:  b.distinct,
		GroupExt:  b.groupExt,
		Limit:     b.limit,
		Offset:    b.offset,
		Lock:      gooq.LockClause{Mode: b.lock, Wait: b.lockWait},
	}
	var err error
	if stmt.From, err = resolve.TableRef(b.from, tenant); err != nil {
		return gooq.QueryRef{}, err
	}
	stmt.Joins = make([]gooq.JoinClause, 0, len(b.joins))
	for _, j := range b.joins {
		clause := gooq.JoinClause{Kind: j.kind}
		if clause.Table, err = resolve.TableRef(j.table, tenant); err != nil {
			return gooq.QueryRef{}, err
		}
		for _, c := range j.on {
			expr, err := resolve.Expr(gooq.AND(c), tenant)
			if err != nil {
				return gooq.QueryRef{}, err
			}
			clause.On = append(clause.On, expr)
		}
		if !joinSoftDeleteInWhere(j.kind) {
			soft, err := b.buildSoftDeleteExpr(resolve, tenant, j.table)
			if err != nil {
				return gooq.QueryRef{}, err
			}
			if soft != nil {
				clause.On = append(clause.On, soft)
			}
			tenantExpr, err := buildTenantExpr(resolve, tenant, j.table)
			if err != nil {
				return gooq.QueryRef{}, err
			}
			if tenantExpr != nil {
				clause.On = append(clause.On, tenantExpr)
			}
		}
		stmt.Joins = append(stmt.Joins, clause)
	}
	where := make([]gooq.Expression, 0, len(b.conditions)+1+2*len(b.joins))
	for _, c := range b.conditions {
		expr, err := resolve.Expr(gooq.AND(c), tenant)
		if err != nil {
			return gooq.QueryRef{}, err
		}
		where = append(where, expr)
	}
	softMain, err := b.buildSoftDeleteExpr(resolve, tenant, b.from)
	if err != nil {
		return gooq.QueryRef{}, err
	}
	if softMain != nil {
		where = append(where, softMain)
	}
	tenantMain, err := buildTenantExpr(resolve, tenant, b.from)
	if err != nil {
		return gooq.QueryRef{}, err
	}
	if tenantMain != nil {
		where = append(where, tenantMain)
	}
	for _, j := range b.joins {
		if !joinSoftDeleteInWhere(j.kind) {
			continue
		}
		soft, err := b.buildSoftDeleteExpr(resolve, tenant, j.table)
		if err != nil {
			return gooq.QueryRef{}, err
		}
		if soft != nil {
			where = append(where, soft)
		}
		tenantExpr, err := buildTenantExpr(resolve, tenant, j.table)
		if err != nil {
			return gooq.QueryRef{}, err
		}
		if tenantExpr != nil {
			where = append(where, tenantExpr)
		}
	}
	stmt.Where = where
	if stmt.Fields, err = resolveExprs(resolve, tenant, b.fields); err != nil {
		return gooq.QueryRef{}, err
	}
	if stmt.GroupBy, err = resolveExprs(resolve, tenant, b.groupBy); err != nil {
		return gooq.QueryRef{}, err
	}
	if b.groupExtSets != nil {
		stmt.GroupExtSets = make([][]gooq.Expression, len(b.groupExtSets))
		for i, set := range b.groupExtSets {
			if stmt.GroupExtSets[i], err = resolveExprs(resolve, tenant, set); err != nil {
				return gooq.QueryRef{}, err
			}
		}
	}
	if stmt.Having, err = resolveExprs(resolve, tenant, b.having); err != nil {
		return gooq.QueryRef{}, err
	}
	if stmt.OrderBy, err = resolveExprs(resolve, tenant, b.orderBy); err != nil {
		return gooq.QueryRef{}, err
	}
	if len(b.ctes) > 0 {
		stmt.CTEs = make([]gooq.CTEClause, len(b.ctes))
		for i, cte := range b.ctes {
			if cte.query == nil {
				return gooq.QueryRef{}, fmt.Errorf("gooq: CTE query is required")
			}
			ref, err := cte.query.BuildQuery(tenant)
			if err != nil {
				return gooq.QueryRef{}, err
			}
			stmt.CTEs[i] = gooq.CTEClause{Name: cte.name, Query: ref.Statement}
		}
	}
	if len(b.setOps) > 0 {
		stmt.SetOps = make([]gooq.SetOpClause, len(b.setOps))
		for i, setOp := range b.setOps {
			if setOp.query == nil {
				return gooq.QueryRef{}, fmt.Errorf("gooq: set operation query is required")
			}
			ref, err := setOp.query.BuildQuery(tenant)
			if err != nil {
				return gooq.QueryRef{}, err
			}
			stmt.SetOps[i] = gooq.SetOpClause{Op: setOp.op, Query: ref.Statement}
		}
	}
	return gooq.QueryRef{Statement: &stmt, Alias: b.alias}, nil
}

func resolveExprs(resolve *gooq.ResolveContext, scope gooq.QueryScope, exprs []gooq.Expression) ([]gooq.Expression, error) {
	if len(exprs) == 0 {
		return exprs, nil
	}
	out := make([]gooq.Expression, len(exprs))
	for i, expr := range exprs {
		converted, err := resolve.Expr(expr, scope)
		if err != nil {
			return nil, err
		}
		out[i] = converted
	}
	return out, nil
}

func (b *SelectBuilder) buildSoftDeleteExpr(resolve *gooq.ResolveContext, scope gooq.QueryScope, table gooq.Table) (gooq.Expression, error) {
	if b.unscoped || table == nil || table.Meta() == nil {
		return nil, nil
	}
	field := table.Meta().SoftDeleteField()
	if field == nil {
		return nil, nil
	}
	if base := gooq.TableBaseOf(table); base != nil && b.softReferenced(base, field.ColumnName) {
		return nil, nil
	}
	expr, err := gooq.SoftDeleteFilter(table.Field(field.ColumnName), field.LocalType)
	if err != nil {
		return nil, err
	}
	return resolve.Expr(expr, scope)
}
