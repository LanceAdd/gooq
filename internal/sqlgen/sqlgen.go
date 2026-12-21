// Package sqlgen 是方言实现共用的 SQL 片段渲染辅助。
package sqlgen

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
)

func CastType(table map[gooq.LocalType]string, localType gooq.LocalType) string {
	if v, ok := table[localType]; ok {
		return v
	}
	return strings.ToUpper(string(localType))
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

// SameAggregateOrder 判断 ORDER BY 文本是否只引用了 field 本身（可带 ASC/DESC）。
func SameAggregateOrder(field, order string) bool {
	for part := range strings.SplitSeq(order, ",") {
		part = strings.TrimSpace(part)
		if part != field && part != field+" ASC" && part != field+" DESC" {
			return false
		}
	}
	return order != ""
}

func CanonicalDateUnit(unit string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(unit)) {
	case "YEAR", "MONTH", "DAY", "HOUR", "MINUTE", "SECOND":
		return strings.ToUpper(strings.TrimSpace(unit)), nil
	default:
		return "", fmt.Errorf("gooq: date unit %q is not supported", unit)
	}
}
