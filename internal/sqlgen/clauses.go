package sqlgen

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
)

func RenderLimitOffset(limit, offset int) string {
	if limit <= 0 && offset > 0 {
		return fmt.Sprintf(" OFFSET %d", offset)
	}
	if offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	}
	return fmt.Sprintf(" LIMIT %d", limit)
}

func RenderValue(rc *gooq.RenderContext, value gooq.Value) string {
	if value.Null {
		return "NULL"
	}
	if expr, ok := value.Value.(gooq.Expression); ok {
		return rc.Render(expr)
	}
	return rc.AddArg(value.Value)
}

func QuoteColumns(rc *gooq.RenderContext, columns []string) string {
	parts := make([]string, len(columns))
	for i, column := range columns {
		parts[i] = rc.Quote(column)
	}
	return strings.Join(parts, ", ")
}

func RenderAssignments(rc *gooq.RenderContext, sets []gooq.Assignment) string {
	parts := make([]string, len(sets))
	for i, set := range sets {
		parts[i] = rc.Quote(set.Column) + " = " + RenderValue(rc, gooq.Value{Value: set.Value, Null: set.Null})
	}
	return strings.Join(parts, ", ")
}

func RenderUpsertSets(rc *gooq.RenderContext, updates []gooq.Assignment) (string, error) {
	if len(updates) == 0 {
		return "", fmt.Errorf("gooq: conflict update has no assignments")
	}
	return RenderAssignments(rc, updates), nil
}

func RenderConflict(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	if clause.DoNothing && len(clause.ConflictCols) == 0 {
		return " ON CONFLICT DO NOTHING", nil
	}
	if !clause.DoNothing && len(clause.ConflictCols) == 0 {
		return "", fmt.Errorf("gooq: ON CONFLICT DO UPDATE requires a conflict target")
	}
	target := QuoteColumns(rc, clause.ConflictCols)
	if clause.DoNothing {
		return fmt.Sprintf(" ON CONFLICT (%s) DO NOTHING", target), nil
	}
	sets, err := RenderUpsertSets(rc, clause.Updates)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(" ON CONFLICT (%s) DO UPDATE SET %s", target, sets), nil
}

func RenderInsertRows(rc *gooq.RenderContext, rows [][]gooq.Value) string {
	parts := make([]string, len(rows))
	for i, row := range rows {
		cells := make([]string, len(row))
		for j, cell := range row {
			cells[j] = RenderValue(rc, cell)
		}
		parts[i] = "(" + strings.Join(cells, ", ") + ")"
	}
	return strings.Join(parts, ", ")
}

func RenderReturning(rc *gooq.RenderContext, keyword string, fields []gooq.Expression) (string, error) {
	if len(fields) == 0 {
		return "", nil
	}
	if keyword == "" {
		return "", fmt.Errorf("gooq: RETURNING is not supported by dialect %s", rc.Dialect())
	}
	return " " + keyword + " " + RenderExprList(rc, fields), nil
}

// RenderList 渲染表达式列表，跳过空结果。
func RenderList(rc *gooq.RenderContext, exprs []gooq.Expression) string {
	parts := make([]string, 0, len(exprs))
	for _, expr := range exprs {
		sql := rc.Render(expr)
		if sql == "" {
			continue
		}
		parts = append(parts, sql)
	}
	return strings.Join(parts, ", ")
}

// RenderAndList 渲染 AND 条件列表，跳过空结果。
func RenderAndList(rc *gooq.RenderContext, exprs []gooq.Expression) string {
	parts := make([]string, 0, len(exprs))
	for _, expr := range exprs {
		sql := rc.Render(expr)
		if sql == "" {
			continue
		}
		parts = append(parts, sql)
	}
	return strings.Join(parts, " AND ")
}

func RenderCTEs(rc *gooq.RenderContext, ctes []gooq.CTEClause, recursive bool) string {
	if len(ctes) == 0 {
		return ""
	}
	parts := make([]string, len(ctes))
	for i, cte := range ctes {
		parts[i] = rc.Quote(cte.Name) + " AS (" + rc.RenderQuery(cte.Query) + ")"
	}
	var sql strings.Builder
	sql.WriteString("WITH ")
	if recursive {
		sql.WriteString("RECURSIVE ")
	}
	sql.WriteString(strings.Join(parts, ", "))
	sql.WriteString(" ")
	return sql.String()
}

func RenderGroupExtFlat(rc *gooq.RenderContext, sets [][]gooq.Expression) []string {
	var flat []string
	for _, set := range sets {
		for _, expr := range set {
			flat = append(flat, rc.Render(expr))
		}
	}
	return flat
}

func RenderGroupExtInline(rc *gooq.RenderContext, groupExt string, sets [][]gooq.Expression) string {
	switch groupExt {
	case gooq.GroupRollup, gooq.GroupCube:
		return groupExt + "(" + strings.Join(RenderGroupExtFlat(rc, sets), ", ") + ")"
	case gooq.GroupGroupingSets:
		parts := make([]string, 0, len(sets))
		for _, set := range sets {
			fields := make([]string, 0, len(set))
			for _, expr := range set {
				fields = append(fields, rc.Render(expr))
			}
			parts = append(parts, "("+strings.Join(fields, ", ")+")")
		}
		return groupExt + "(" + strings.Join(parts, ", ") + ")"
	default:
		return ""
	}
}

func JoinsHaveOuter(joins []gooq.JoinClause) bool {
	for _, join := range joins {
		if join.Kind.IsOuter() {
			return true
		}
	}
	return false
}

func JoinsHaveLateral(joins []gooq.JoinClause) bool {
	for _, join := range joins {
		if join.Kind.IsLateral() {
			return true
		}
	}
	return false
}

type LockSyntax struct {
	ForUpdate string
	Share     string
	Wait      bool
	Omit      bool
}

func RenderLock(rc *gooq.RenderContext, lock gooq.LockClause, syntax LockSyntax) (string, error) {
	if lock.Mode == gooq.LockNone {
		if lock.Wait != "" {
			return "", fmt.Errorf("gooq: %s requires LockForUpdate or LockInShareMode", lock.Wait.Keyword())
		}
		return "", nil
	}
	if lock.Wait == "" {
		if syntax.Omit {
			return "", nil
		}
		return lockKeyword(rc, lock.Mode, syntax)
	}
	if !syntax.Wait {
		return "", fmt.Errorf("gooq: %s is not supported by dialect %s", lock.Wait.Keyword(), rc.Dialect())
	}
	waitSQL, err := RenderRowLockWait(rc.Dialect(), lock.Wait)
	if err != nil {
		return "", err
	}
	keyword, err := lockKeyword(rc, lock.Mode, syntax)
	if err != nil {
		return "", err
	}
	return keyword + " " + waitSQL, nil
}

func lockKeyword(rc *gooq.RenderContext, mode gooq.LockMode, syntax LockSyntax) (string, error) {
	if mode == gooq.LockInShareMode {
		if syntax.Share == "" {
			return "", fmt.Errorf("gooq: LOCK IN SHARE MODE is not supported by dialect %s", rc.Dialect())
		}
		return syntax.Share, nil
	}
	return syntax.ForUpdate, nil
}

func RenderRowLockWait(dialect gooq.Dialect, wait gooq.RowLockWait) (string, error) {
	sqlText := wait.Keyword()
	if sqlText == "" {
		return "", fmt.Errorf("gooq: row lock wait %q is not supported by dialect %s", string(wait), dialect)
	}
	return sqlText, nil
}

func RejectMySQLGroups(dialect gooq.Dialect, ext string) error {
	switch ext {
	case gooq.GroupCube, gooq.GroupGroupingSets:
		return fmt.Errorf("gooq: GROUP BY %s is not supported by dialect %s", ext, dialect)
	default:
		return nil
	}
}
