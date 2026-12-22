package sqlite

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

func JsonGroupArray(field gooq.Expression) *gooq.FuncExpr {
	return gooq.Call("json_group_array", field)
}

func JsonGroupObject(key, value any) *gooq.FuncExpr {
	return gooq.Call("json_group_object", key, value)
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

// CurrentTimestamp 渲染 UTC 的 YYYY-MM-DD HH:MM:SS 文本。没有时区，也不是 MySQL 的会话时间。
func CurrentTimestamp() *gooq.FuncExpr {
	return gooq.NewCallParts(gooq.CallText("CURRENT_TIMESTAMP"))
}

func CurDate() *gooq.FuncExpr {
	return gooq.NewCallParts(gooq.CallText("date('now')"))
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	canonical, err := sqlgen.CanonicalDateUnit(unit)
	if err != nil {
		return gooq.InvalidFunc(err)
	}
	name := map[string]string{
		"YEAR": "years", "MONTH": "months", "DAY": "days",
		"HOUR": "hours", "MINUTE": "minutes", "SECOND": "seconds",
	}[canonical]
	return gooq.NewCallParts(
		gooq.CallText("datetime("),
		gooq.CallOperand(date),
		gooq.CallText(", printf('%+d "+name+"', "),
		gooq.CallOperand(count),
		gooq.CallText("))"),
	)
}

func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("CAST((julianday("),
		gooq.CallOperand(a),
		gooq.CallText(") - julianday("),
		gooq.CallOperand(b),
		gooq.CallText(")) AS INTEGER)"),
	)
}

// Strftime 使用 SQLite 的 strftime，format 使用 strftime 格式符。
func Strftime(format string, field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("strftime("+sqlgen.QuoteLiteralStandard(format)+", "),
		gooq.CallOperand(field),
		gooq.CallText(")"),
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
}

// GroupConcat 渲染 GROUP_CONCAT。DISTINCT 只能有一个参数；给了分隔符时渲染失败。
func GroupConcat(options GroupConcatOptions) *gooq.FuncExpr {
	if options.Distinct && options.Separator != "" {
		return gooq.InvalidFunc(fmt.Errorf("gooq: GROUP_CONCAT DISTINCT with a separator is not supported by dialect %s", Dialect))
	}
	if options.Distinct {
		return gooq.NewCallParts(
			gooq.CallText("GROUP_CONCAT(DISTINCT "),
			gooq.CallOperand(options.Field),
			gooq.CallText(")"),
		)
	}
	separator := options.Separator
	if separator == "" {
		separator = ","
	}
	return gooq.NewCallParts(
		gooq.CallText("GROUP_CONCAT("),
		gooq.CallOperand(options.Field),
		gooq.CallText(", "+sqlgen.QuoteLiteralStandard(separator)+")"),
	)
}
