package gooq

import "reflect"

// CallPart 是函数节点 SQL 里的一个片段：纯 SQL 文本，或一个操作数（表达式渲染为 SQL，其它值绑定为参数）。
type CallPart struct {
	text    string
	operand any
	isText  bool
}

// CallText 构造纯 SQL 文本片段。
func CallText(sql string) CallPart {
	return CallPart{text: sql, isText: true}
}

// CallOperand 构造操作数片段。
func CallOperand(v any) CallPart {
	return CallPart{operand: v}
}

// FuncExpr 是函数表达式节点：按顺序保存 SQL 片段与操作数，外加 FILTER/OVER/别名。
type FuncExpr struct {
	parts  []CallPart
	alias  string
	over   *overClause
	filter Expression
	err    error
}

func (f *FuncExpr) isExpression() {}

// NewCallParts 用显式片段构造函数节点。
func NewCallParts(parts ...CallPart) *FuncExpr {
	return &FuncExpr{parts: parts}
}

// Call 构造普通 NAME(arg, ...) 函数节点。name 由调用方给出，原样输出。
func Call(name string, args ...any) *FuncExpr {
	if len(args) == 0 {
		return &FuncExpr{parts: []CallPart{CallText(name + "()")}}
	}
	parts := make([]CallPart, 0, len(args)*2+1)
	parts = append(parts, CallText(name+"("))
	for i, arg := range args {
		if i > 0 {
			parts = append(parts, CallText(", "))
		}
		parts = append(parts, CallOperand(arg))
	}
	parts = append(parts, CallText(")"))
	return &FuncExpr{parts: parts}
}

// InvalidFunc 返回在构建期校验失败的函数节点，错误在构建或渲染时返回。
func InvalidFunc(err error) *FuncExpr {
	return &FuncExpr{err: err}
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

// SameAggregateOrder 判断排序列表是否只引用 field 本身（方向包装可选 ASC/DESC）。
func SameAggregateOrder(field Expression, orderBy []Expression) bool {
	if len(orderBy) == 0 {
		return false
	}
	fieldNodeValue, fieldIsNode := field.(fieldNode)
	for _, item := range orderBy {
		expr := item
		if dir, ok := item.(*orderDirExpr); ok {
			expr = dir.expr
		}
		if exprNode, ok := expr.(fieldNode); ok && fieldIsNode {
			if !sameColumnNode(fieldNodeValue.fieldColumn(), exprNode.fieldColumn()) {
				return false
			}
			continue
		}
		if !reflect.DeepEqual(field, expr) {
			return false
		}
	}
	return true
}

func sameColumnNode(a, b columnNode) bool {
	return a.bound == b.bound && a.tableName == b.tableName &&
		a.columnName == b.columnName && a.alias == b.alias
}
