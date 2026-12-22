package oceanbase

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

func AnyValue(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("ANY_VALUE", field)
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

func JsonArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("JSON_ARRAYAGG", field)
}

func JsonObjectAgg(key, value any) *gooq.FuncExpr {
	return gooq.Call("JSON_OBJECTAGG", key, value)
}

func Grouping(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("GROUPING", field)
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

func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.Call("ROUND", e, decimals)
}

func IfNull(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("IFNULL", a, b)
}

// Now 渲染会话时区的日期时间。
func Now() *gooq.FuncExpr {
	return gooq.Call("NOW")
}

func CurDate() *gooq.FuncExpr {
	return gooq.Call("CURDATE")
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	canonical, err := sqlgen.CanonicalDateUnit(unit)
	if err != nil {
		return gooq.InvalidFunc(err)
	}
	return gooq.NewCallParts(
		gooq.CallText("DATE_ADD("),
		gooq.CallOperand(date),
		gooq.CallText(", INTERVAL "),
		gooq.CallOperand(count),
		gooq.CallText(" "+canonical+")"),
	)
}

func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("DATEDIFF", a, b)
}

// DateFormat 日期格式化，format 使用 MySQL 格式符（%Y-%m-%d 等）。
func DateFormat(field gooq.Expression, format string) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("DATE_FORMAT("),
		gooq.CallOperand(field),
		gooq.CallText(", "+quoteLiteralMySQL(format)+")"),
	)
}

// GroupConcatOptions 是字符串聚合选项。
type GroupConcatOptions struct {
	// Field 是聚合字段（必填）。
	Field gooq.Expression
	// Separator 是分隔符（默认 ","）。
	Separator string
	// Distinct 是否去重。
	Distinct bool
	// OrderBy 是组内排序，表达式自带方向（Field.Asc() 等）。
	OrderBy []gooq.Expression
}

func GroupConcat(options GroupConcatOptions) *gooq.FuncExpr {
	parts := []gooq.CallPart{gooq.CallText("GROUP_CONCAT(")}
	if options.Distinct {
		parts = append(parts, gooq.CallText("DISTINCT "))
	}
	parts = append(parts, gooq.CallOperand(options.Field))
	if len(options.OrderBy) > 0 {
		parts = append(parts, gooq.CallText(" ORDER BY "))
		for i, item := range options.OrderBy {
			if i > 0 {
				parts = append(parts, gooq.CallText(", "))
			}
			parts = append(parts, gooq.CallOperand(item))
		}
	}
	if options.Separator != "" && options.Separator != "," {
		parts = append(parts, gooq.CallText(" SEPARATOR "+quoteLiteralMySQL(options.Separator)))
	}
	parts = append(parts, gooq.CallText(")"))
	return gooq.NewCallParts(parts...)
}
