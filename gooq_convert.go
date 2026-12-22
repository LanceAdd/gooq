package gooq

import (
	"fmt"
	"strings"
)

// QueryScope 是构建嵌套查询时从外层继承下来的有效租户状态。
// 分片值不继承：每个子查询用自己的 ShardBy 和表级分片值。
type QueryScope struct {
	TenantDisabled bool
	TenantIDs      []any
}

// QueryRef 是构建器转出来的语句值与别名。
type QueryRef struct {
	Statement *SelectStatement
	Alias     string
}

// QueryBuilder 由 dsl 的查询构建器实现。转换期遇到嵌套查询时调用它把构建器转成语句值。
type QueryBuilder interface {
	BuildQuery(scope QueryScope) (QueryRef, error)
}

// ResolveContext 是一次语句构建期间的表名与表达式解析状态。
// main 是查询主表；查询级 ShardBy 只作用于它。表名按 *TableBase 在本次构建内只解析一次。
type ResolveContext struct {
	main     *TableBase
	hasShard bool
	shard    any
	names    map[*TableBase]string
}

func NewResolveContext(main *TableBase, hasShard bool, shardValue any) *ResolveContext {
	return &ResolveContext{main: main, hasShard: hasShard, shard: shardValue}
}

// TableRef 解析表引用：派生表转成语句值，实表解析分片物理名并带上 schema/别名。
func (c *ResolveContext) TableRef(table Table, scope QueryScope) (TableRef, error) {
	if table == nil {
		return TableRef{}, nil
	}
	if qb, ok := table.(QueryBuilder); ok {
		ref, err := buildQuery(qb, scope)
		if err != nil {
			return TableRef{}, err
		}
		return TableRef{Query: ref.Statement, Alias: ref.Alias}, nil
	}
	name := table.TableName()
	schema := ""
	if meta := table.Meta(); meta != nil {
		resolved, err := c.resolveTableName(table, name)
		if err != nil {
			return TableRef{}, err
		}
		name = resolved
		schema = meta.Schema
	}
	return TableRef{Name: name, Schema: schema, Alias: table.AliasName()}, nil
}

// Expr 归一表达式树：字段解析成已定名的列节点，子查询构建器转成语句节点，函数选项错误在这里返回。
func (c *ResolveContext) Expr(expr Expression, scope QueryScope) (Expression, error) {
	if expr == nil {
		return nil, nil
	}
	switch n := expr.(type) {
	case fieldNode:
		node := n.fieldColumn()
		if node.resolved {
			return node, nil
		}
		return c.normalizeColumn(node)
	case *subqueryPlaceholder:
		return c.resolveSubquery(n.qb, scope)
	case *subqueryExpr:
		return n, nil
	case *existsCondition:
		subquery, err := c.Expr(n.subquery, scope)
		if err != nil {
			return nil, err
		}
		return &existsCondition{subquery: subquery, negate: n.negate}, nil
	case *exprCondition:
		left, err := c.Expr(n.left, scope)
		if err != nil {
			return nil, err
		}
		value, err := c.exprValue(n.value, scope)
		if err != nil {
			return nil, err
		}
		return &exprCondition{left: left, op: n.op, value: value}, nil
	case *fieldCondition:
		column, err := c.Expr(n.column, scope)
		if err != nil {
			return nil, err
		}
		value, err := c.exprValue(n.value, scope)
		if err != nil {
			return nil, err
		}
		values, err := c.exprValues(n.values, scope)
		if err != nil {
			return nil, err
		}
		var subquery Expression
		if n.subquery != nil {
			subquery, err = c.Expr(n.subquery, scope)
			if err != nil {
				return nil, err
			}
		}
		return &fieldCondition{column: column, op: n.op, value: value, values: values, subquery: subquery}, nil
	case *groupCondition:
		conditions, err := c.exprList(n.conditions, scope)
		if err != nil {
			return nil, err
		}
		return &groupCondition{op: n.op, conditions: conditions}, nil
	case *wrappedCondition:
		inner, err := c.Expr(n.expr, scope)
		if err != nil {
			return nil, err
		}
		return &wrappedCondition{expr: inner}, nil
	case *arithExpr:
		left, err := c.exprValue(n.left, scope)
		if err != nil {
			return nil, err
		}
		right, err := c.exprValue(n.right, scope)
		if err != nil {
			return nil, err
		}
		return &arithExpr{op: n.op, left: left, right: right}, nil
	case *negateExpr:
		inner, err := c.Expr(n.expr, scope)
		if err != nil {
			return nil, err
		}
		return &negateExpr{expr: inner}, nil
	case *distinctExpr:
		inner, err := c.Expr(n.expr, scope)
		if err != nil {
			return nil, err
		}
		return &distinctExpr{expr: inner}, nil
	case *castExpr:
		inner, err := c.Expr(n.expr, scope)
		if err != nil {
			return nil, err
		}
		return &castExpr{expr: inner, localType: n.localType}, nil
	case *orderDirExpr:
		inner, err := c.Expr(n.expr, scope)
		if err != nil {
			return nil, err
		}
		return &orderDirExpr{expr: inner, desc: n.desc}, nil
	case *caseExpr:
		whens := make([]whenThenClause, len(n.whens))
		for i, w := range n.whens {
			when, err := c.Expr(w.when, scope)
			if err != nil {
				return nil, err
			}
			then, err := c.exprValue(w.then, scope)
			if err != nil {
				return nil, err
			}
			whens[i] = whenThenClause{when: when, then: then}
		}
		elseVal, err := c.exprValue(n.elseVal, scope)
		if err != nil {
			return nil, err
		}
		return &caseExpr{whens: whens, elseVal: elseVal, alias: n.alias}, nil
	case *literalCondition:
		left, err := c.Expr(n.left, scope)
		if err != nil {
			return nil, err
		}
		return &literalCondition{left: left, suffix: n.suffix}, nil
	case *FuncExpr:
		return c.convertFunc(n, scope)
	case *stringLiteralExpr, *excludedExpr, *rawExpr:
		return n, nil
	default:
		return nil, fmt.Errorf("gooq: unsupported expression %T", expr)
	}
}

func (c *ResolveContext) exprValue(v any, scope QueryScope) (any, error) {
	if expr, ok := v.(Expression); ok {
		return c.Expr(expr, scope)
	}
	return v, nil
}

func (c *ResolveContext) exprValues(values []any, scope QueryScope) ([]any, error) {
	if values == nil {
		return nil, nil
	}
	out := make([]any, len(values))
	for i, v := range values {
		converted, err := c.exprValue(v, scope)
		if err != nil {
			return nil, err
		}
		out[i] = converted
	}
	return out, nil
}

func (c *ResolveContext) exprList(exprs []Expression, scope QueryScope) ([]Expression, error) {
	if exprs == nil {
		return nil, nil
	}
	out := make([]Expression, len(exprs))
	for i, expr := range exprs {
		converted, err := c.Expr(expr, scope)
		if err != nil {
			return nil, err
		}
		out[i] = converted
	}
	return out, nil
}

func (c *ResolveContext) convertFunc(f *FuncExpr, scope QueryScope) (*FuncExpr, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := &FuncExpr{alias: f.alias}
	parts := make([]CallPart, len(f.parts))
	for i, part := range f.parts {
		if part.isText {
			parts[i] = part
			continue
		}
		if expr, ok := part.operand.(Expression); ok && expr != nil {
			converted, err := c.Expr(expr, scope)
			if err != nil {
				return nil, err
			}
			parts[i] = CallOperand(converted)
			continue
		}
		parts[i] = part
	}
	out.parts = parts
	if f.filter != nil {
		filter, err := c.Expr(f.filter, scope)
		if err != nil {
			return nil, err
		}
		out.filter = filter
	}
	if f.over != nil {
		partitionBy, err := c.exprList(f.over.partitionBy, scope)
		if err != nil {
			return nil, err
		}
		orderBy, err := c.exprList(f.over.orderBy, scope)
		if err != nil {
			return nil, err
		}
		over := &overClause{partitionBy: partitionBy, orderBy: orderBy}
		if f.over.frame != nil {
			frame := *f.over.frame
			over.frame = &frame
		}
		out.over = over
	}
	return out, nil
}

func (c *ResolveContext) resolveSubquery(qb QueryBuilder, scope QueryScope) (*subqueryExpr, error) {
	ref, err := buildQuery(qb, scope)
	if err != nil {
		return nil, err
	}
	return &subqueryExpr{stmt: ref.Statement, alias: ref.Alias}, nil
}

func buildQuery(qb QueryBuilder, scope QueryScope) (QueryRef, error) {
	if qb == nil {
		return QueryRef{}, fmt.Errorf("gooq: subquery is required")
	}
	return qb.BuildQuery(scope)
}

func (c *ResolveContext) normalizeColumn(node columnNode) (columnNode, error) {
	var parts []string
	if node.bound != nil {
		if alias := node.bound.AliasName(); alias != "" {
			parts = []string{alias}
		} else if meta := node.bound.Meta(); meta != nil {
			name, err := c.resolveTableName(node.bound, node.tableName)
			if err != nil {
				return columnNode{}, err
			}
			if meta.Schema != "" {
				parts = []string{meta.Schema, name}
			} else {
				parts = []string{name}
			}
		} else {
			parts = []string{node.tableName}
		}
	} else {
		parts = strings.Split(node.tableName, ".")
	}
	node.parts = parts
	node.resolved = true
	return node, nil
}

// resolveTableName 解析分片表的物理名。表对象自己调用过 ShardBy 时用那个值；
// 否则只有当前主表能用查询上的 ShardBy。同一个表对象在本次构建里只解析一次。
func (c *ResolveContext) resolveTableName(table Table, logical string) (string, error) {
	meta := table.Meta()
	if meta == nil || meta.Sharding == nil {
		return logical, nil
	}
	base := TableBaseOf(table)
	if base != nil {
		if name, ok := c.names[base]; ok {
			return name, nil
		}
	}
	value, ok := c.shardValueFor(base)
	if !ok {
		if base != nil && c.main == base {
			return "", fmt.Errorf("gooq: table %q is sharded; ShardBy is required", logical)
		}
		return "", fmt.Errorf("gooq: table %q is sharded; call ShardBy or Physical", logical)
	}
	resolved, err := meta.Sharding.TableName(ShardingTableMeta{LogicalName: meta.TableName, ShardNames: meta.ShardNames}, value)
	if err != nil {
		return "", err
	}
	if resolved == "" {
		return "", fmt.Errorf("gooq: sharding rule for table %q returned an empty name", logical)
	}
	if base != nil {
		c.cacheShardName(base, resolved)
	}
	return resolved, nil
}

func (c *ResolveContext) shardValueFor(base *TableBase) (any, bool) {
	if base != nil && base.hasShardValue {
		return base.shardValue, true
	}
	if base != nil && c.main == base && c.hasShard {
		return c.shard, true
	}
	return nil, false
}

func (c *ResolveContext) cacheShardName(base *TableBase, name string) {
	if c.names == nil {
		c.names = make(map[*TableBase]string)
	}
	c.names[base] = name
}

// subqueryExpr 是解析后的子查询表达式节点：渲染成 (SELECT ...) 加可选别名。
type subqueryExpr struct {
	stmt  *SelectStatement
	alias string
}

func (e *subqueryExpr) isExpression() {}

// subqueryPlaceholder 是构建期占位节点，转换时替换成 subqueryExpr。
type subqueryPlaceholder struct {
	qb QueryBuilder
}

func (e *subqueryPlaceholder) isExpression() {}

// Subquery 把查询构建器包装成表达式，用于标量位置（如 EqExpr(Subquery(sub))）。
func Subquery(qb QueryBuilder) Expression {
	return &subqueryPlaceholder{qb: qb}
}
