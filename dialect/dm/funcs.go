package dm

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

func AnyValue(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "ANY_VALUE(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func ArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "ARRAY_AGG(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func BitAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "BIT_AND(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func BitOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "BIT_OR(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func BitXor(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "BIT_XOR(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func BoolAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "BOOL_AND(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func BoolOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "BOOL_OR(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Every(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "EVERY(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func JsonArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "JSON_ARRAYAGG(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func JsonObjectAgg(key, value any) *gooq.FuncExpr {
	return gooq.NewFunc(key, value).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "JSON_OBJECTAGG(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func Grouping(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "GROUPING(" + strings.Join(argsSQL, ", ") + ")"
	})
}

func XmlAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return "XMLAGG(" + strings.Join(argsSQL, ", ") + ")"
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

func PercentileCont(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(fraction).RenderWith(
		func(rc *gooq.RenderContext, argsSQL []string) string {
			return fmt.Sprintf(
				"PERCENTILE_CONT(%s) WITHIN GROUP (ORDER BY %s)",
				argsSQL[0], sqlgen.RenderExprList(rc, orderBy),
			)
		},
	)
}

func PercentileDisc(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(fraction).RenderWith(
		func(rc *gooq.RenderContext, argsSQL []string) string {
			return fmt.Sprintf(
				"PERCENTILE_DISC(%s) WITHIN GROUP (ORDER BY %s)",
				argsSQL[0], sqlgen.RenderExprList(rc, orderBy),
			)
		},
	)
}

func Mode(orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(
		func(rc *gooq.RenderContext, _ []string) string {
			return "MODE() WITHIN GROUP (ORDER BY " + sqlgen.RenderExprList(rc, orderBy) + ")"
		},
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

func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.NewFunc(e, decimals).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("ROUND(%s, %s)", argsSQL[0], argsSQL[1])
	})
}

func IfNull(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("NVL(%s, %s)", argsSQL[0], argsSQL[1])
	})
}

// Now 渲染数据库服务器的本地时间。
func Now() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "SYSDATE"
	})
}

func CurDate() *gooq.FuncExpr {
	return gooq.NewFunc().RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "CURRENT_DATE"
	})
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	return gooq.NewFunc(date, count).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		canonical, err := sqlgen.CanonicalDateUnit(unit)
		if err != nil {
			rc.Fail(err)
			return ""
		}
		return fmt.Sprintf("DATEADD(%s, %s, %s)", canonical, argsSQL[1], argsSQL[0])
	})
}

// DateDiff 渲染两个日期相差的天数。达梦的 DATEDIFF 是后一个日期减去前一个。
func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("DATEDIFF(DAY, %s, %s)", argsSQL[1], argsSQL[0])
	})
}

func DateFormat(field gooq.Expression, format string) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("TO_CHAR(%s, %s)", argsSQL[0], sqlgen.QuoteLiteralStandard(sqlgen.TOCharFormat(format)))
	})
}

func GroupConcat(options GroupConcatOptions) *gooq.FuncExpr {
	return gooq.NewFunc(options.Field).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		separator := options.Separator
		if separator == "" {
			separator = ","
		}
		distinct := ""
		if options.Distinct {
			distinct = "DISTINCT "
		}
		sqlStr := fmt.Sprintf("LISTAGG(%s%s, %s)", distinct, argsSQL[0], sqlgen.QuoteLiteralStandard(separator))
		if len(options.OrderBy) > 0 {
			parts := make([]string, 0, len(options.OrderBy))
			for _, item := range options.OrderBy {
				parts = append(parts, rc.Render(item))
			}
			sqlStr += " WITHIN GROUP (ORDER BY " + strings.Join(parts, ", ") + ")"
		}
		return sqlStr
	})
}

func Median(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc(field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("MEDIAN(%s)", argsSQL[0])
	})
}
