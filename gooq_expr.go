package gooq

import "slices"

type whenThenClause struct {
	when Expression
	then any
}

type CaseBuilder struct {
	whens   []whenThenClause
	elseVal any
}

func Case() *CaseBuilder {
	return &CaseBuilder{}
}

func (c *CaseBuilder) When(cond Expression) *CaseThen {
	return &CaseThen{parent: c, when: cond}
}

func (c *CaseBuilder) Else(val any) *CaseBuilder {
	c.elseVal = val
	return c
}

func (c *CaseBuilder) End() *caseExpr {
	return &caseExpr{whens: slices.Clone(c.whens), elseVal: c.elseVal}
}

type CaseThen struct {
	parent *CaseBuilder
	when   Expression
}

func (t *CaseThen) Then(val any) *CaseBuilder {
	t.parent.whens = append(t.parent.whens, whenThenClause{when: t.when, then: val})
	return t.parent
}

type caseExpr struct {
	whens   []whenThenClause
	elseVal any
	alias   string
}

func (e *caseExpr) isExpression() {}

func (e *caseExpr) As(alias string) Expression {
	e.alias = alias
	return e
}

type arithOp string

const (
	arithAdd arithOp = "+"
	arithSub arithOp = "-"
	arithMul arithOp = "*"
	arithDiv arithOp = "/"
)

type arithExpr struct {
	op          arithOp
	left, right any
}

func (a *arithExpr) isExpression() {}

func Negate(e Expression) Expression {
	return &negateExpr{expr: e}
}

type negateExpr struct {
	expr Expression
}

func (n *negateExpr) isExpression() {}

func Add(left, right any) Expression {
	return &arithExpr{op: arithAdd, left: left, right: right}
}

func Sub(left, right any) Expression {
	return &arithExpr{op: arithSub, left: left, right: right}
}

func Mul(left, right any) Expression {
	return &arithExpr{op: arithMul, left: left, right: right}
}

func Div(left, right any) Expression {
	return &arithExpr{op: arithDiv, left: left, right: right}
}

func Str(s string) Expression {
	return &stringLiteralExpr{value: s}
}

type stringLiteralExpr struct {
	value string
}

func (e *stringLiteralExpr) isExpression() {}

// excludedExpr 表示本次插入行里的一列。文本由 DialectSpec.RenderExcluded 决定。
type excludedExpr struct {
	column string
}

func (e *excludedExpr) isExpression() {}

// Excluded 表示冲突更新时写回本次插入的列值。
// MySQL 渲染为 VALUES(col)，PostgreSQL 和 SQLite 渲染为 EXCLUDED.col，达梦渲染为 T2.col。
func Excluded(col ColumnNamer) Expression {
	return &excludedExpr{column: col.ColumnName()}
}

type distinctExpr struct {
	expr Expression
}

func (d *distinctExpr) isExpression() {}

// Distinct 包装表达式为 DISTINCT（如 COUNT(DISTINCT field)）。
func Distinct(e Expression) Expression {
	return &distinctExpr{expr: e}
}

type castExpr struct {
	expr      Expression
	localType LocalType
}

func (c *castExpr) isExpression() {}

// Cast 将表达式转换为目标类型（类型名按方言映射）。
func Cast(e Expression, t LocalType) Expression {
	return &castExpr{expr: e, localType: t}
}

var _ Expression = (*caseExpr)(nil)
