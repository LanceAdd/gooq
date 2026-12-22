package gooq

// columnRef 是表达式树里的一列。Field[T] 与解析后的 columnNode 都实现它。
type columnRef interface {
	ColumnName() string
	BoundTable() *TableBase
	NamePrefix() string
}

// ReferencesColumn 判断条件树是否显式引用了这张表上的列。
// 有表指针时按实例比较。没有表指针时，用渲染前缀里的别名或表名。
func ReferencesColumn(conditions []Expression, table *TableBase, columnName string) bool {
	if table == nil || columnName == "" {
		return false
	}
	for _, c := range conditions {
		if referencesColumn(c, table, columnName) {
			return true
		}
	}
	return false
}

func referencesColumn(e Expression, table *TableBase, columnName string) bool {
	if e == nil {
		return false
	}
	if col, ok := e.(columnRef); ok && columnMatches(col, table, columnName) {
		return true
	}
	for _, sub := range expressionChildren(e) {
		if referencesColumn(sub, table, columnName) {
			return true
		}
	}
	return false
}

func columnMatches(col columnRef, table *TableBase, columnName string) bool {
	if col.ColumnName() != columnName {
		return false
	}
	if bound := col.BoundTable(); bound != nil {
		return bound == table
	}
	prefix := col.NamePrefix()
	if prefix == "" {
		return false
	}
	if alias := table.AliasName(); alias != "" {
		return prefix == alias
	}
	return prefix == table.TableName()
}

// expressionChildren 返回节点的直接子表达式，供遍历使用。Raw 与子查询是不透明叶子。
func expressionChildren(e Expression) []Expression {
	switch n := e.(type) {
	case *groupCondition:
		return n.conditions
	case *exprCondition:
		var subs []Expression
		if n.left != nil {
			subs = append(subs, n.left)
		}
		if expr, ok := n.value.(Expression); ok {
			subs = append(subs, expr)
		}
		return subs
	case *fieldCondition:
		var subs []Expression
		if n.column != nil {
			subs = append(subs, n.column)
		}
		if expr, ok := n.value.(Expression); ok {
			subs = append(subs, expr)
		}
		for _, v := range n.values {
			if expr, ok := v.(Expression); ok {
				subs = append(subs, expr)
			}
		}
		if n.subquery != nil {
			subs = append(subs, n.subquery)
		}
		return subs
	case *existsCondition:
		if n.subquery != nil {
			return []Expression{n.subquery}
		}
	case *wrappedCondition:
		if n.expr != nil {
			return []Expression{n.expr}
		}
	case *arithExpr:
		var subs []Expression
		if left, ok := n.left.(Expression); ok {
			subs = append(subs, left)
		}
		if right, ok := n.right.(Expression); ok {
			subs = append(subs, right)
		}
		return subs
	case *negateExpr:
		if n.expr != nil {
			return []Expression{n.expr}
		}
	case *distinctExpr:
		if n.expr != nil {
			return []Expression{n.expr}
		}
	case *castExpr:
		if n.expr != nil {
			return []Expression{n.expr}
		}
	case *orderDirExpr:
		if n.expr != nil {
			return []Expression{n.expr}
		}
	case *caseExpr:
		var subs []Expression
		for _, w := range n.whens {
			if w.when != nil {
				subs = append(subs, w.when)
			}
			if thenExpr, ok := w.then.(Expression); ok {
				subs = append(subs, thenExpr)
			}
		}
		if elseExpr, ok := n.elseVal.(Expression); ok {
			subs = append(subs, elseExpr)
		}
		return subs
	case *FuncExpr:
		var subs []Expression
		for _, part := range n.parts {
			if expr, ok := part.operand.(Expression); ok && expr != nil {
				subs = append(subs, expr)
			}
		}
		if n.filter != nil {
			subs = append(subs, n.filter)
		}
		if n.over != nil {
			subs = append(subs, n.over.partitionBy...)
			subs = append(subs, n.over.orderBy...)
		}
		return subs
	case *literalCondition:
		if n.left != nil {
			return []Expression{n.left}
		}
	}
	return nil
}
