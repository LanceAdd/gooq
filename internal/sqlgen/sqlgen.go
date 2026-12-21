// Package sqlgen 是方言实现共用的 SQL 片段渲染辅助。
package sqlgen

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lanceadd/gooq"
)

func CastType(table map[gooq.LocalType]string, localType gooq.LocalType) string {
	if v, ok := table[localType]; ok {
		return v
	}
	return strings.ToUpper(string(localType))
}

func RenderLimitOffset(_ *gooq.RenderContext, limit, offset int) string {
	if limit <= 0 && offset > 0 {
		return fmt.Sprintf(" OFFSET %d", offset)
	}
	if offset > 0 {
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	}
	return fmt.Sprintf(" LIMIT %d", limit)
}

func RenderConflict(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	if clause.DoNothing && len(clause.ConflictCols) == 0 {
		return " ON CONFLICT DO NOTHING", nil
	}
	if !clause.DoNothing && len(clause.ConflictCols) == 0 {
		return "", fmt.Errorf("gooq: ON CONFLICT DO UPDATE requires a conflict target")
	}
	quoted := make([]string, len(clause.ConflictCols))
	for i, col := range clause.ConflictCols {
		quoted[i] = rc.Quote(col)
	}
	target := strings.Join(quoted, ", ")
	if clause.DoNothing {
		return fmt.Sprintf(" ON CONFLICT (%s) DO NOTHING", target), nil
	}
	sets, err := RenderUpsertSets(rc, clause.Updates)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(" ON CONFLICT (%s) DO UPDATE SET %s", target, sets), nil
}

func RenderUpsertSets(rc *gooq.RenderContext, updates map[string]any) (string, error) {
	if len(updates) == 0 {
		return "", fmt.Errorf("gooq: conflict update has no assignments")
	}
	cols := SortedMapKeys(updates)
	sets := make([]string, 0, len(cols))
	for _, col := range cols {
		sets = append(sets, fmt.Sprintf("%s = %s", rc.Quote(col), RenderUpsertValue(rc, updates[col])))
	}
	return strings.Join(sets, ", "), nil
}

func RenderUpsertValue(rc *gooq.RenderContext, value any) string {
	if expr, ok := value.(gooq.Expression); ok {
		return rc.Render(expr)
	}
	return rc.AddArg(value)
}

func QuoteLiteralStandard(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func RenderExprList(rc *gooq.RenderContext, exprs []gooq.Expression) string {
	parts := make([]string, 0, len(exprs))
	for _, e := range exprs {
		parts = append(parts, rc.Render(e))
	}
	return strings.Join(parts, ", ")
}

// TOCharFormat 把 MySQL 日期格式符（%Y-%m-%d 等）转成 TO_CHAR 格式。
func TOCharFormat(format string) string {
	return toCharReplacer.Replace(format)
}

var toCharReplacer = strings.NewReplacer(
	"%Y", "YYYY", "%y", "YY",
	"%m", "MM", "%d", "DD",
	"%H", "HH24", "%i", "MI", "%s", "SS",
	"%e", "FMDD", "%j", "DDD",
)

// SameAggregateOrder 判断 ORDER BY 文本是否只引用了 field 本身（可带 ASC/DESC）。
func SameAggregateOrder(field, order string) bool {
	for _, part := range strings.Split(order, ",") {
		part = strings.TrimSpace(part)
		if part != field && part != field+" ASC" && part != field+" DESC" {
			return false
		}
	}
	return order != ""
}

func RenderSelectExists(subSQL string) string {
	return "SELECT EXISTS (" + subSQL + ")"
}

func CanonicalDateUnit(unit string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(unit)) {
	case "YEAR", "MONTH", "DAY", "HOUR", "MINUTE", "SECOND":
		return strings.ToUpper(strings.TrimSpace(unit)), nil
	default:
		return "", fmt.Errorf("gooq: DATE_ADD unit %q is not supported", unit)
	}
}

func RenderDeleteFrom(target, where string) string {
	sqlStr := "DELETE FROM " + target
	if where != "" {
		sqlStr += " WHERE " + where
	}
	return sqlStr
}

func RenderUpdateBase(target, sets, where string) string {
	sqlStr := "UPDATE " + target + " SET " + sets
	if where != "" {
		sqlStr += " WHERE " + where
	}
	return sqlStr
}

func JoinsHaveOuter(joins []gooq.JoinRender) bool {
	for _, join := range joins {
		switch {
		case strings.HasPrefix(join.Keyword, "LEFT"),
			strings.HasPrefix(join.Keyword, "RIGHT"),
			strings.HasPrefix(join.Keyword, "FULL"):
			return true
		}
	}
	return false
}

func RenderUpdateFrom(target, sets, where string, joins []gooq.JoinRender) string {
	if len(joins) == 0 {
		return RenderUpdateBase(target, sets, where)
	}
	tables := make([]string, len(joins))
	ons := make([]string, 0, len(joins)+1)
	for i, join := range joins {
		tables[i] = join.Table
		if join.On != "" {
			ons = append(ons, join.On)
		}
	}
	sqlStr := "UPDATE " + target + " SET " + sets + " FROM " + strings.Join(tables, ", ")
	if where != "" {
		ons = append(ons, where)
	}
	if len(ons) > 0 {
		sqlStr += " WHERE " + strings.Join(ons, " AND ")
	}
	return sqlStr
}

func SortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func RenderRowLockWait(dialect gooq.Dialect, wait gooq.RowLockWait) (string, error) {
	sqlText := gooq.RowLockWaitSQL(wait)
	if sqlText == "" {
		return "", fmt.Errorf("gooq: row lock wait %d is not supported by dialect %s", wait, dialect)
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
