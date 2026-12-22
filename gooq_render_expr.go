package gooq

import (
	"fmt"
	"strings"
)

func (rc *RenderContext) renderExpr(e Expression) string {
	switch n := e.(type) {
	case columnNode:
		return rc.renderColumn(n)
	case *groupCondition:
		return rc.renderGroupCondition(n)
	case *exprCondition:
		return rc.renderExprCondition(n)
	case *fieldCondition:
		return rc.renderFieldCondition(n)
	case *existsCondition:
		sub := rc.Render(n.subquery)
		if n.negate {
			return "NOT EXISTS " + sub
		}
		return "EXISTS " + sub
	case *wrappedCondition:
		return rc.Render(n.expr)
	case *arithExpr:
		return fmt.Sprintf("(%s %s %s)", rc.RenderValue(n.left), string(n.op), rc.RenderValue(n.right))
	case *negateExpr:
		return "(-" + rc.Render(n.expr) + ")"
	case *stringLiteralExpr:
		if spec := rc.Spec(); spec != nil {
			return spec.QuoteLiteral(n.value)
		}
		return quoteLiteralStandard(n.value)
	case *excludedExpr:
		if !rc.requireSpec() {
			return ""
		}
		return rc.Spec().RenderExcluded(rc, n.column)
	case *distinctExpr:
		return "DISTINCT " + rc.Render(n.expr)
	case *castExpr:
		sql := rc.Render(n.expr)
		if !rc.requireSpec() {
			return ""
		}
		return fmt.Sprintf("CAST(%s AS %s)", sql, rc.Spec().CastType(n.localType))
	case *caseExpr:
		return rc.renderCase(n)
	case *orderDirExpr:
		sql := rc.Render(n.expr)
		if n.desc {
			return sql + " DESC"
		}
		return sql + " ASC"
	case *rawExpr:
		rc.args = append(rc.args, n.args...)
		rc.argIndex += len(n.args)
		return n.sql
	case *FuncExpr:
		return rc.renderFunc(n)
	case *literalCondition:
		return rc.Render(n.left) + n.suffix
	case *subqueryExpr:
		sql := "(" + rc.RenderQuery(n.stmt) + ")"
		if n.alias != "" {
			sql += " AS " + rc.Quote(n.alias)
		}
		return sql
	case *subqueryPlaceholder:
		rc.Fail(fmt.Errorf("gooq: subquery is not resolved"))
		return ""
	default:
		rc.Fail(fmt.Errorf("gooq: unsupported expression %T", e))
		return ""
	}
}

func quoteLiteralStandard(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func (rc *RenderContext) renderColumn(c columnNode) string {
	var sql string
	if len(c.parts) > 0 && c.parts[0] != "" {
		quoted := make([]string, len(c.parts))
		for i, part := range c.parts {
			quoted[i] = rc.Quote(part)
		}
		sql = strings.Join(quoted, ".") + "." + rc.Quote(c.columnName)
	} else {
		sql = rc.Quote(c.columnName)
	}
	if c.alias != "" {
		sql += " AS " + rc.Quote(c.alias)
	}
	return sql
}

func (rc *RenderContext) renderGroupCondition(g *groupCondition) string {
	parts := make([]string, 0, len(g.conditions))
	for _, condition := range g.conditions {
		if condition == nil {
			continue
		}
		sql := rc.Render(condition)
		if sql == "" {
			continue
		}
		parts = append(parts, sql)
	}
	if len(parts) == 0 {
		return ""
	}
	switch g.op {
	case groupAnd:
		return "(" + strings.Join(parts, " AND ") + ")"
	case groupOr:
		return "(" + strings.Join(parts, " OR ") + ")"
	case groupNot:
		return "(NOT " + parts[0] + ")"
	default:
		return ""
	}
}

func (rc *RenderContext) renderExprCondition(c *exprCondition) string {
	leftSQL := rc.Render(c.left)
	switch c.op {
	case opIsNull:
		return leftSQL + " IS NULL"
	case opIsNotNull:
		return leftSQL + " IS NOT NULL"
	default:
		operator := string(c.op)
		if expr, ok := c.value.(Expression); ok {
			return fmt.Sprintf(`%s %s %s`, leftSQL, operator, rc.Render(expr))
		}
		return fmt.Sprintf(`%s %s %s`, leftSQL, operator, rc.AddArg(c.value))
	}
}

func (rc *RenderContext) renderFieldCondition(c *fieldCondition) string {
	columnSQL := rc.Render(c.column)
	switch c.op {
	case opIsNull:
		return columnSQL + " IS NULL"
	case opIsNotNull:
		return columnSQL + " IS NOT NULL"
	case opIn, opNotIn:
		if c.subquery != nil {
			return fmt.Sprintf(`%s %s %s`, columnSQL, string(c.op), rc.Render(c.subquery))
		}
		if len(c.values) == 0 {
			return ""
		}
		placeholders := make([]string, len(c.values))
		for i, v := range c.values {
			placeholders[i] = rc.AddArg(v)
		}
		return fmt.Sprintf(`%s %s (%s)`, columnSQL, string(c.op), strings.Join(placeholders, ", "))
	case opBetween:
		return fmt.Sprintf(`%s BETWEEN %s AND %s`, columnSQL, rc.RenderValue(c.values[0]), rc.RenderValue(c.values[1]))
	default:
		operator := string(c.op)
		if expr, ok := c.value.(Expression); ok {
			return fmt.Sprintf(`%s %s %s`, columnSQL, operator, rc.Render(expr))
		}
		return fmt.Sprintf(`%s %s %s`, columnSQL, operator, rc.AddArg(c.value))
	}
}

func (rc *RenderContext) renderCase(c *caseExpr) string {
	var parts []string
	for _, w := range c.whens {
		whenSQL := rc.Render(w.when)
		thenSQL := rc.RenderValue(w.then)
		parts = append(parts, "WHEN "+whenSQL+" THEN "+thenSQL)
	}
	if c.elseVal != nil {
		parts = append(parts, "ELSE "+rc.RenderValue(c.elseVal))
	}
	sql := "CASE " + strings.Join(parts, " ") + " END"
	if c.alias != "" {
		sql += " AS " + rc.Quote(c.alias)
	}
	return sql
}

func (rc *RenderContext) renderFunc(f *FuncExpr) string {
	if f.err != nil {
		rc.Fail(f.err)
		return ""
	}
	var sql strings.Builder
	for _, part := range f.parts {
		if part.isText {
			sql.WriteString(part.text)
			continue
		}
		if expr, ok := part.operand.(Expression); ok && expr != nil {
			sql.WriteString(rc.Render(expr))
			continue
		}
		sql.WriteString(rc.AddArg(part.operand))
	}
	if f.filter != nil {
		sql.WriteString(" FILTER (WHERE " + rc.Render(f.filter) + ")")
	}
	if f.over != nil {
		sql.WriteString(" OVER (" + renderOver(rc, f.over) + ")")
	}
	if f.alias != "" {
		sql.WriteString(" AS " + rc.Quote(f.alias))
	}
	return sql.String()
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
