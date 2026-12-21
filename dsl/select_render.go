package dsl

import (
	"github.com/lanceadd/gooq"
)

// Render 渲染带括号的子查询。
func (b *SelectBuilder) Render(rc *gooq.RenderContext) string {
	sql := b.RenderQuery(rc)
	sql = "(" + sql + ")"
	if b.alias != "" {
		sql += " AS " + rc.Quote(b.alias)
	}
	return sql
}

func (b *SelectBuilder) dialectSpec() gooq.DialectSpec {
	if b.executor == nil {
		return nil
	}
	return b.executor.Dialect()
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
	seedTenant(rc, b.hasCtxTenant, b.ctxTenant)
	sql := b.RenderQuery(rc)
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	return sql, rc.Args(), nil
}

// RenderQuery 渲染不带外层括号的 SELECT。分片与租户作用域在渲染期间生效。
func (b *SelectBuilder) RenderQuery(rc *gooq.RenderContext) string {
	restore, ok := b.prepareScope(rc)
	if !ok {
		return ""
	}
	defer restore()
	spec := rc.Spec()
	if spec == nil {
		return ""
	}
	sql, err := spec.RenderSelect(rc, b.buildSelectStatement())
	if err != nil {
		rc.Fail(err)
		return ""
	}
	return sql
}

func (b *SelectBuilder) prepareScope(rc *gooq.RenderContext) (func(), bool) {
	if b.buildErr != nil {
		rc.Fail(b.buildErr)
		return nil, false
	}
	prev := rc.SwapQueryShard(b.hasShardValue, b.shardingValue)
	restoreTenant := bindTenantLayer(rc, b.untenant, b.hasTenantIDs, b.tenantIDs)
	checkTenantJoins(rc, b.from, b.joins)
	if base := gooq.TableBaseOf(b.from); base != nil {
		rc.SetMainTable(base)
	}
	return func() {
		restoreTenant()
		rc.RestoreQueryShard(prev)
	}, true
}

func (b *SelectBuilder) buildSelectStatement() gooq.SelectStatement {
	stmt := gooq.SelectStatement{
		Recursive:    b.recursive,
		CTEs:         b.ctes,
		Distinct:     b.distinct,
		Fields:       b.fields,
		From:         b.from,
		Joins:        make([]gooq.JoinClause, 0, len(b.joins)),
		Where:        b.whereExprs(),
		GroupBy:      b.groupBy,
		GroupExt:     b.groupExt,
		GroupExtSets: b.groupExtSets,
		Having:       b.having,
		SetOps:       b.setOps,
		OrderBy:      b.orderBy,
		Limit:        b.limit,
		Offset:       b.offset,
		Lock:         gooq.LockClause{Mode: b.lock, Wait: b.lockWait},
	}
	for _, j := range b.joins {
		clause := gooq.JoinClause{Kind: j.kind, Table: j.table}
		for _, c := range j.on {
			clause.On = append(clause.On, parenExpr{inner: c})
		}
		if !joinSoftDeleteInWhere(j.kind) {
			if soft := b.softDeleteExpr(j.table); soft != nil {
				clause.On = append(clause.On, soft)
			}
			clause.On = appendTenantExpr(clause.On, j.table)
		}
		stmt.Joins = append(stmt.Joins, clause)
	}
	return stmt
}

func (b *SelectBuilder) whereExprs() []gooq.Expression {
	where := make([]gooq.Expression, 0, len(b.conditions)+1+2*len(b.joins))
	for _, c := range b.conditions {
		where = append(where, parenExpr{inner: c})
	}
	if soft := b.softDeleteExpr(b.from); soft != nil {
		where = append(where, soft)
	}
	where = appendTenantExpr(where, b.from)
	for _, j := range b.joins {
		if !joinSoftDeleteInWhere(j.kind) {
			continue
		}
		if soft := b.softDeleteExpr(j.table); soft != nil {
			where = append(where, soft)
		}
		where = appendTenantExpr(where, j.table)
	}
	return where
}
