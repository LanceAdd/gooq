package gooq

import "fmt"

// Expression 是表达式节点。节点是根包内的数据，渲染与转换都由根包统一处理。
type Expression interface {
	isExpression()
}

// RenderContext 是一次渲染过程的方言与参数状态。
type RenderContext struct {
	spec     DialectSpec
	args     []any
	argIndex int
	err      error
}

func NewRenderContext(spec DialectSpec) *RenderContext {
	if spec == nil || spec.Name() == "" {
		rc := &RenderContext{}
		rc.Fail(fmt.Errorf("gooq: dialect is required"))
		return rc
	}
	return &RenderContext{spec: spec}
}

func (rc *RenderContext) Dialect() Dialect {
	if rc.spec == nil {
		return ""
	}
	return rc.spec.Name()
}

func (rc *RenderContext) Spec() DialectSpec {
	return rc.spec
}

func (rc *RenderContext) Args() []any {
	return rc.args
}

// Err 返回渲染期间记录的第一个错误。
func (rc *RenderContext) Err() error {
	return rc.err
}

// Fail 记录渲染错误。已有错误时保留第一个。
func (rc *RenderContext) Fail(err error) {
	if rc.err == nil && err != nil {
		rc.err = err
	}
}

func (rc *RenderContext) requireSpec() bool {
	if rc.spec == nil {
		rc.Fail(fmt.Errorf("gooq: dialect is required"))
		return false
	}
	return true
}

// Quote 按方言引号包裹标识符。
func (rc *RenderContext) Quote(ident string) string {
	if !rc.requireSpec() {
		return ""
	}
	return rc.spec.Quote(ident)
}

func (rc *RenderContext) AddArg(v any) string {
	rc.args = append(rc.args, v)
	rc.argIndex++
	return rc.placeholder(rc.argIndex)
}

func (rc *RenderContext) placeholder(n int) string {
	if !rc.requireSpec() {
		return ""
	}
	return rc.spec.Placeholder(n)
}

// Render 渲染表达式节点。
func (rc *RenderContext) Render(e Expression) string {
	if e == nil {
		return ""
	}
	return rc.renderExpr(e)
}

// RenderValue 渲染 SET/SELECT 位值：表达式渲染为 SQL 片段，普通值绑定为参数。
func (rc *RenderContext) RenderValue(v any) string {
	if e, ok := v.(Expression); ok && e != nil {
		return rc.Render(e)
	}
	return rc.AddArg(v)
}

// RenderTable 渲染表引用。派生表渲染成 (子查询) AS 别名。
func (rc *RenderContext) RenderTable(ref TableRef) string {
	if ref.Query != nil {
		sql := "(" + rc.RenderQuery(ref.Query) + ")"
		if ref.Alias != "" {
			sql += " AS " + rc.Quote(ref.Alias)
		}
		return sql
	}
	if ref.Name == "" && ref.Schema == "" && ref.Alias == "" {
		return ""
	}
	name := rc.Quote(ref.Name)
	if ref.Schema != "" {
		name = rc.Quote(ref.Schema) + "." + name
	}
	if ref.Alias != "" {
		name += " AS " + rc.Quote(ref.Alias)
	}
	return name
}

// RenderQuery 渲染嵌套 SELECT（不带外层括号）。
func (rc *RenderContext) RenderQuery(stmt *SelectStatement) string {
	if stmt == nil {
		return ""
	}
	if !rc.requireSpec() {
		return ""
	}
	sql, err := rc.spec.RenderSelect(rc, *stmt)
	if err != nil {
		rc.Fail(err)
		return ""
	}
	return sql
}
