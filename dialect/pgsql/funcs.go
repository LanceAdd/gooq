package pgsql

import (
	"fmt"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

func Count(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("COUNT", field)
}

func CountDistinct(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("COUNT", gooq.Distinct(field))
}

func Sum(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("SUM", field)
}

func Avg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("AVG", field)
}

func Min(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("MIN", field)
}

func Max(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("MAX", field)
}

func ArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("ARRAY_AGG", field)
}

func BitAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("BIT_AND", field)
}

func BitOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("BIT_OR", field)
}

func BitXor(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("BIT_XOR", field)
}

func BoolAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("BOOL_AND", field)
}

func BoolOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("BOOL_OR", field)
}

func Every(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("EVERY", field)
}

func JsonAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("JSON_AGG", field)
}

func JsonObjectAgg(key, value any) *gooq.FuncExpr {
	return gooq.Call("JSON_OBJECT_AGG", key, value)
}

func Grouping(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("GROUPING", field)
}

func XmlAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("XMLAGG", field)
}

func Concat(args ...any) *gooq.FuncExpr {
	return gooq.Call("CONCAT", args...)
}

func Substring(s any, start, length any) *gooq.FuncExpr {
	return gooq.Call("SUBSTRING", s, start, length)
}

func Upper(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("UPPER", e)
}

func Lower(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("LOWER", e)
}

func Trim(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("TRIM", e)
}

func Replace(s, old, new any) *gooq.FuncExpr {
	return gooq.Call("REPLACE", s, old, new)
}

func Length(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("LENGTH", e)
}

func Abs(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("ABS", e)
}

func Ceil(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("CEIL", e)
}

func Floor(e gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("FLOOR", e)
}

func Mod(a, b any) *gooq.FuncExpr {
	return gooq.Call("MOD", a, b)
}

func Coalesce(args ...any) *gooq.FuncExpr {
	return gooq.Call("COALESCE", args...)
}

func Rank() *gooq.FuncExpr {
	return gooq.Call("RANK")
}

func RowNumber() *gooq.FuncExpr {
	return gooq.Call("ROW_NUMBER")
}

func DenseRank() *gooq.FuncExpr {
	return gooq.Call("DENSE_RANK")
}

func Ntile(n int) *gooq.FuncExpr {
	return gooq.Call("NTILE", n)
}

func Lag(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.Call("LAG", field, offset, defaultValue)
}

func Lead(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.Call("LEAD", field, offset, defaultValue)
}

func CumeDist() *gooq.FuncExpr {
	return gooq.Call("CUME_DIST")
}

func PercentRank() *gooq.FuncExpr {
	return gooq.Call("PERCENT_RANK")
}

func PercentileCont(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	parts := []gooq.CallPart{
		gooq.CallText("PERCENTILE_CONT("),
		gooq.CallOperand(fraction),
		gooq.CallText(") WITHIN GROUP (ORDER BY "),
	}
	for i, item := range orderBy {
		if i > 0 {
			parts = append(parts, gooq.CallText(", "))
		}
		parts = append(parts, gooq.CallOperand(item))
	}
	parts = append(parts, gooq.CallText(")"))
	return gooq.NewCallParts(parts...)
}

func PercentileDisc(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	parts := []gooq.CallPart{
		gooq.CallText("PERCENTILE_DISC("),
		gooq.CallOperand(fraction),
		gooq.CallText(") WITHIN GROUP (ORDER BY "),
	}
	for i, item := range orderBy {
		if i > 0 {
			parts = append(parts, gooq.CallText(", "))
		}
		parts = append(parts, gooq.CallOperand(item))
	}
	parts = append(parts, gooq.CallText(")"))
	return gooq.NewCallParts(parts...)
}

func Mode(orderBy ...gooq.Expression) *gooq.FuncExpr {
	parts := []gooq.CallPart{gooq.CallText("MODE() WITHIN GROUP (ORDER BY ")}
	for i, item := range orderBy {
		if i > 0 {
			parts = append(parts, gooq.CallText(", "))
		}
		parts = append(parts, gooq.CallOperand(item))
	}
	parts = append(parts, gooq.CallText(")"))
	return gooq.NewCallParts(parts...)
}

// Round 先转成 numeric，避免 round(double precision, integer)。
func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("ROUND(("),
		gooq.CallOperand(e),
		gooq.CallText(")::numeric, "),
		gooq.CallOperand(decimals),
		gooq.CallText(")"),
	)
}

// Now 渲染事务开始时的带时区时间。
func Now() *gooq.FuncExpr {
	return gooq.Call("NOW")
}

func CurrentDate() *gooq.FuncExpr {
	return gooq.NewCallParts(gooq.CallText("CURRENT_DATE"))
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	canonical, err := sqlgen.CanonicalDateUnit(unit)
	if err != nil {
		return gooq.InvalidFunc(err)
	}
	arg := map[string]string{
		"YEAR": "years", "MONTH": "months", "DAY": "days",
		"HOUR": "hours", "MINUTE": "mins", "SECOND": "secs",
	}[canonical]
	return gooq.NewCallParts(
		gooq.CallText("("),
		gooq.CallOperand(date),
		gooq.CallText(" + make_interval("+arg+" => "),
		gooq.CallOperand(count),
		gooq.CallText("::int))"),
	)
}

func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("("),
		gooq.CallOperand(a),
		gooq.CallText(")::date - ("),
		gooq.CallOperand(b),
		gooq.CallText(")::date"),
	)
}

// ToChar 日期格式化，format 使用 TO_CHAR 模板（YYYY-MM-DD 等）。
func ToChar(field gooq.Expression, format string) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("TO_CHAR("),
		gooq.CallOperand(field),
		gooq.CallText(", "+sqlgen.QuoteLiteralStandard(format)+")"),
	)
}

// StringAggOptions 是字符串聚合选项。
type StringAggOptions struct {
	// Field 是聚合字段（必填）。
	Field gooq.Expression
	// Separator 是分隔符（默认 ","）。
	Separator string
	// Distinct 是否去重。
	Distinct bool
	// OrderBy 是组内排序，表达式自带方向（Field.Asc() 等）。
	OrderBy []gooq.Expression
}

// StringAgg 渲染 STRING_AGG。DISTINCT 自 PostgreSQL 16 起可用。
func StringAgg(options StringAggOptions) *gooq.FuncExpr {
	separator := options.Separator
	if separator == "" {
		separator = ","
	}
	if options.Distinct && len(options.OrderBy) > 0 && !gooq.SameAggregateOrder(options.Field, options.OrderBy) {
		return gooq.InvalidFunc(fmt.Errorf("gooq: STRING_AGG DISTINCT with a different ORDER BY is not supported by dialect %s", Dialect))
	}
	parts := []gooq.CallPart{gooq.CallText("STRING_AGG(")}
	if options.Distinct {
		parts = append(parts, gooq.CallText("DISTINCT "))
	}
	parts = append(parts,
		gooq.CallOperand(options.Field),
		gooq.CallText(", "+sqlgen.QuoteLiteralStandard(separator)),
	)
	if len(options.OrderBy) > 0 {
		parts = append(parts, gooq.CallText(" ORDER BY "))
		for i, item := range options.OrderBy {
			if i > 0 {
				parts = append(parts, gooq.CallText(", "))
			}
			parts = append(parts, gooq.CallOperand(item))
		}
	}
	parts = append(parts, gooq.CallText(")"))
	return gooq.NewCallParts(parts...)
}
