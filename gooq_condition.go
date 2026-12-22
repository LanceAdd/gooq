package gooq

// Condition 是可以继续 AND / OR / NOT 的布尔表达式。它仍是 Expression，可直接传入 Where、On、Having。
// 链式调用左结合：a.Or(b).And(c) 得到 ((a OR b) AND c)。要先组合右边时，把右边自己写成一组再传入。
type Condition interface {
	Expression
	And(parts ...Expression) Condition
	Or(parts ...Expression) Condition
	Not() Condition
}

type groupOp string

const (
	groupAnd groupOp = "AND"
	groupOr  groupOp = "OR"
	groupNot groupOp = "NOT"
)

type groupCondition struct {
	op         groupOp
	conditions []Expression
}

func (g *groupCondition) isExpression() {}

func (g *groupCondition) And(parts ...Expression) Condition { return chain(groupAnd, g, parts...) }
func (g *groupCondition) Or(parts ...Expression) Condition  { return chain(groupOr, g, parts...) }
func (g *groupCondition) Not() Condition                    { return negate(g) }

func chain(op groupOp, head Expression, rest ...Expression) Condition {
	parts := make([]Expression, 0, 1+len(rest))
	parts = append(parts, head)
	parts = append(parts, rest...)
	return &groupCondition{op: op, conditions: parts}
}

func negate(condition Expression) Condition {
	return &groupCondition{op: groupNot, conditions: []Expression{condition}}
}

func AND(conditions ...Expression) Condition {
	return &groupCondition{op: groupAnd, conditions: conditions}
}

func OR(conditions ...Expression) Condition {
	return &groupCondition{op: groupOr, conditions: conditions}
}

func NOT(condition Expression) Condition {
	return negate(condition)
}

type rawExpr struct {
	sql  string
	args []any
}

func (r *rawExpr) isExpression() {}

// Raw 原样拼出 SQL 并追加参数，不改写占位符。
// MySQL / SQLite 写 ?。PostgreSQL 不会把 ? 改成 $n，片段里要自己写 $n，并和周围已渲染的序号对齐。
func Raw(sql string, args ...any) Expression {
	return &rawExpr{sql: sql, args: args}
}

type existsCondition struct {
	subquery Expression
	negate   bool
}

func (e *existsCondition) isExpression() {}

func (e *existsCondition) And(parts ...Expression) Condition { return chain(groupAnd, e, parts...) }
func (e *existsCondition) Or(parts ...Expression) Condition  { return chain(groupOr, e, parts...) }
func (e *existsCondition) Not() Condition                    { return negate(e) }

func Exists(subquery QueryBuilder) Condition {
	return &existsCondition{subquery: Subquery(subquery)}
}

func NotExists(subquery QueryBuilder) Condition {
	return &existsCondition{subquery: Subquery(subquery), negate: true}
}

type exprCondition struct {
	left  Expression
	op    opType
	value any
}

func (c *exprCondition) isExpression() {}

func (c *exprCondition) And(parts ...Expression) Condition { return chain(groupAnd, c, parts...) }
func (c *exprCondition) Or(parts ...Expression) Condition  { return chain(groupOr, c, parts...) }
func (c *exprCondition) Not() Condition                    { return negate(c) }

func Eq(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opEq, value: v}
}

func Ne(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opNe, value: v}
}

func Gt(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opGt, value: v}
}

func Gte(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opGte, value: v}
}

func Lt(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opLt, value: v}
}

func Lte(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opLte, value: v}
}

func Like(e Expression, v any) Condition {
	return &exprCondition{left: e, op: opLike, value: v}
}

func IsNull(e Expression) Condition {
	return &exprCondition{left: e, op: opIsNull}
}

func IsNotNull(e Expression) Condition {
	return &exprCondition{left: e, op: opIsNotNull}
}

// wrappedCondition 让 Raw 等普通表达式也能继续 And / Or / Not。
type wrappedCondition struct {
	expr Expression
}

func (w *wrappedCondition) isExpression() {}

func (w *wrappedCondition) And(parts ...Expression) Condition { return chain(groupAnd, w, parts...) }
func (w *wrappedCondition) Or(parts ...Expression) Condition  { return chain(groupOr, w, parts...) }
func (w *wrappedCondition) Not() Condition                    { return negate(w) }

// Cond 把表达式变成可链式组合的条件。已经是 Condition 时原样返回。nil 返回 nil。
func Cond(e Expression) Condition {
	if e == nil {
		return nil
	}
	if c, ok := e.(Condition); ok {
		return c
	}
	return &wrappedCondition{expr: e}
}

var (
	_ Condition = (*fieldCondition)(nil)
	_ Condition = (*exprCondition)(nil)
	_ Condition = (*groupCondition)(nil)
	_ Condition = (*existsCondition)(nil)
	_ Condition = (*wrappedCondition)(nil)
)
