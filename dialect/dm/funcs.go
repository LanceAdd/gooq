package dm

import (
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

func JsonArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("JSON_ARRAYAGG", field)
}

func JsonObjectAgg(key, value any) *gooq.FuncExpr {
	return gooq.Call("JSON_OBJECTAGG", key, value)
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

func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.Call("ROUND", e, decimals)
}

func Nvl(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("NVL", a, b)
}

// Sysdate 渲染数据库服务器的本地时间。
func Sysdate() *gooq.FuncExpr {
	return gooq.NewCallParts(gooq.CallText("SYSDATE"))
}

func CurrentDate() *gooq.FuncExpr {
	return gooq.NewCallParts(gooq.CallText("CURRENT_DATE"))
}

func DateAdd(unit string, count any, date gooq.Expression) *gooq.FuncExpr {
	canonical, err := sqlgen.CanonicalDateUnit(unit)
	if err != nil {
		return gooq.InvalidFunc(err)
	}
	return gooq.NewCallParts(
		gooq.CallText("DATEADD("+canonical+", "),
		gooq.CallOperand(count),
		gooq.CallText(", "),
		gooq.CallOperand(date),
		gooq.CallText(")"),
	)
}

// DateDiff 渲染两个日期相差的 unit 数。达梦的 DATEDIFF 是 end 减去 start。
func DateDiff(unit string, start, end gooq.Expression) *gooq.FuncExpr {
	canonical, err := sqlgen.CanonicalDateUnit(unit)
	if err != nil {
		return gooq.InvalidFunc(err)
	}
	return gooq.NewCallParts(
		gooq.CallText("DATEDIFF("+canonical+", "),
		gooq.CallOperand(start),
		gooq.CallText(", "),
		gooq.CallOperand(end),
		gooq.CallText(")"),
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

// ListAggOptions 是字符串聚合选项。
type ListAggOptions struct {
	// Field 是聚合字段（必填）。
	Field gooq.Expression
	// Separator 是分隔符（默认 ","）。
	Separator string
	// Distinct 是否去重。
	Distinct bool
	// OrderBy 是组内排序，表达式自带方向（Field.Asc() 等）。
	OrderBy []gooq.Expression
}

func ListAgg(options ListAggOptions) *gooq.FuncExpr {
	separator := options.Separator
	if separator == "" {
		separator = ","
	}
	parts := []gooq.CallPart{gooq.CallText("LISTAGG(")}
	if options.Distinct {
		parts = append(parts, gooq.CallText("DISTINCT "))
	}
	parts = append(parts,
		gooq.CallOperand(options.Field),
		gooq.CallText(", "+sqlgen.QuoteLiteralStandard(separator)+")"),
	)
	if len(options.OrderBy) > 0 {
		parts = append(parts, gooq.CallText(" WITHIN GROUP (ORDER BY "))
		for i, item := range options.OrderBy {
			if i > 0 {
				parts = append(parts, gooq.CallText(", "))
			}
			parts = append(parts, gooq.CallOperand(item))
		}
		parts = append(parts, gooq.CallText(")"))
	}
	return gooq.NewCallParts(parts...)
}

func Median(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("MEDIAN", field)
}
