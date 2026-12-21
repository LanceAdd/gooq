package sqlite

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

func Count(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "COUNT(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func CountDistinct(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(gooq.Distinct(field)).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "COUNT(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Sum(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "SUM(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Avg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "AVG(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Min(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "MIN(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Max(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "MAX(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func JsonGroupArray(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "json_group_array(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func JsonGroupObject(key, value any) *gooq.FuncExpr {
	return gooq.NewFunc(key, value).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "json_group_object(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Concat(args ...any) *gooq.FuncExpr {
	return gooq.NewFunc(args...).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "CONCAT(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Substring(s any, start, length any) *gooq.FuncExpr {
	return gooq.NewFunc(s, start, length).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "SUBSTRING(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Upper(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "UPPER(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Lower(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "LOWER(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Trim(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "TRIM(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Replace(s, old, new any) *gooq.FuncExpr {
	return gooq.NewFunc(s, old, new).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "REPLACE(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Length(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "LENGTH(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Abs(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "ABS(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Ceil(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "CEIL(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Floor(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(e).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "FLOOR(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Mod(a, b any) *gooq.FuncExpr {
	return gooq.NewFunc(a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "MOD(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Coalesce(args ...any) *gooq.FuncExpr {
	return gooq.NewFunc(args...).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "COALESCE(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Rank() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "RANK()"
	})
}

func RowNumber() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "ROW_NUMBER()"
	})
}

func DenseRank() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "DENSE_RANK()"
	})
}

func Ntile(n int) *gooq.FuncExpr {
	return gooq.NewFunc(n).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "NTILE(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Lag(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.NewFunc(field, offset, defaultValue).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "LAG(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Lead(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.NewFunc(field, offset, defaultValue).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "LEAD(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func CumeDist() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "CUME_DIST()"
	})
}

func PercentRank() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "PERCENT_RANK()"
	})
}

func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.NewFunc(e, decimals).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("ROUND(%s, %s)", argsSQL[0], argsSQL[1])
	})
}

// CurrentTimestamp 渲染 UTC 的 YYYY-MM-DD HH:MM:SS 文本。没有时区，也不是 MySQL 的会话时间。
func CurrentTimestamp() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "CURRENT_TIMESTAMP"
	})
}

func CurDate() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "date('now')"
	})
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	return gooq.NewFunc(date, count).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		canonical, err := sqlgen.CanonicalDateUnit(unit)
		if err != nil {
			rc.Fail(err)
			return ""
		}
		name := map[string]string{
			"YEAR": "years", "MONTH": "months", "DAY": "days",
			"HOUR": "hours", "MINUTE": "minutes", "SECOND": "seconds",
		}[canonical]
		return fmt.Sprintf("datetime(%s, printf('%%+d %s', %s))", argsSQL[0], name, argsSQL[1])
	})
}

func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("CAST((julianday(%s) - julianday(%s)) AS INTEGER)", argsSQL[0], argsSQL[1])
	})
}

// Strftime 使用 SQLite 的 strftime，format 使用 strftime 格式符。
func Strftime(format string, field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("strftime(%s, %s)", sqlgen.QuoteLiteralStandard(format), argsSQL[0])
	})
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
	return gooq.NewFunc(options.Field).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		if options.Distinct && options.Separator != "" {
			rc.Fail(fmt.Errorf("gooq: GROUP_CONCAT DISTINCT with a separator is not supported by dialect %s", Dialect))
			return ""
		}
		if options.Distinct {
			return fmt.Sprintf("GROUP_CONCAT(DISTINCT %s)", argsSQL[0])
		}
		separator := options.Separator
		if separator == "" {
			separator = ","
		}
		return fmt.Sprintf("GROUP_CONCAT(%s, %s)", argsSQL[0], sqlgen.QuoteLiteralStandard(separator))
	})
}
