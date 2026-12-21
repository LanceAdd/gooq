package gooq

import "strings"

// RenderFn 是函数的渲染策略：接收已渲染的参数 SQL 片段，返回函数 SQL。
// 参数只经 RenderContext.AddArg 累积。
type RenderFn func(rc *RenderContext, argsSQL []string) string

// FuncExpr 是函数表达式节点：NAME(args...)。
// 方言差异通过 RenderWith 挂实例级渲染策略；结构选项（分隔符/去重等）由构造器捕获。
type FuncExpr struct {
	name   string
	args   []any
	alias  string
	over   *overClause
	filter Expression
	render RenderFn
}

// NewFunc 构造通用函数节点（无方言感知，按 NAME(args...) 渲染）。
func NewFunc(name string, args ...any) *FuncExpr {
	return &FuncExpr{name: name, args: args}
}

// RenderWith 挂载实例级渲染策略（非全局注册表）。
func (f *FuncExpr) RenderWith(render RenderFn) *FuncExpr {
	f.render = render
	return f
}

func (f *FuncExpr) As(alias string) *FuncExpr {
	f.alias = alias
	return f
}

func (f *FuncExpr) Over(partitionBy []Expression, orderBy []Expression) *FuncExpr {
	f.over = &overClause{partitionBy: partitionBy, orderBy: orderBy}
	return f
}

func (f *FuncExpr) OverFrame(
	partitionBy []Expression, orderBy []Expression, frame WindowFrame,
) *FuncExpr {
	f.over = &overClause{partitionBy: partitionBy, orderBy: orderBy, frame: &frame}
	return f
}

func (f *FuncExpr) Filter(cond Expression) *FuncExpr {
	f.filter = cond
	return f
}

func (f *FuncExpr) Render(rc *RenderContext) string {
	var argsSQL []string
	for _, arg := range f.args {
		if expr, ok := arg.(Expression); ok {
			argsSQL = append(argsSQL, rc.Render(expr))
			continue
		}
		argsSQL = append(argsSQL, rc.AddArg(arg))
	}
	var sql string
	if f.render != nil {
		sql = f.render(rc, argsSQL)
	} else {
		sql = f.name + "(" + strings.Join(argsSQL, ", ") + ")"
	}
	if f.filter != nil {
		sql += " FILTER (WHERE " + rc.Render(f.filter) + ")"
	}
	if f.over != nil {
		sql += " OVER (" + renderOver(rc, f.over) + ")"
	}
	if f.alias != "" {
		sql += " AS " + rc.Quote(f.alias)
	}
	return sql
}

func (f *FuncExpr) SubExpressions() []Expression {
	var subs []Expression
	for _, arg := range f.args {
		if expr, ok := arg.(Expression); ok {
			subs = append(subs, expr)
		}
	}
	if f.filter != nil {
		subs = append(subs, f.filter)
	}
	if f.over != nil {
		subs = append(subs, f.over.partitionBy...)
		subs = append(subs, f.over.orderBy...)
	}
	return subs
}

type overClause struct {
	partitionBy []Expression
	orderBy     []Expression
	frame       *WindowFrame
}

// WindowFrame 是窗口框架（ROWS/RANGE BETWEEN start AND end）。
type WindowFrame struct {
	unit  string
	start string
	end   string
}

func RowsFrame(start, end string) WindowFrame {
	return WindowFrame{unit: "ROWS", start: start, end: end}
}

func RangeFrame(start, end string) WindowFrame {
	return WindowFrame{unit: "RANGE", start: start, end: end}
}

func renderOver(rc *RenderContext, over *overClause) string {
	var overParts []string
	if len(over.partitionBy) > 0 {
		var parts []string
		for _, p := range over.partitionBy {
			parts = append(parts, rc.Render(p))
		}
		overParts = append(overParts, "PARTITION BY "+strings.Join(parts, ", "))
	}
	if len(over.orderBy) > 0 {
		var parts []string
		for _, o := range over.orderBy {
			parts = append(parts, rc.Render(o))
		}
		overParts = append(overParts, "ORDER BY "+strings.Join(parts, ", "))
	}
	if over.frame != nil {
		overParts = append(overParts,
			over.frame.unit+" BETWEEN "+over.frame.start+" AND "+over.frame.end)
	}
	return strings.Join(overParts, " ")
}
