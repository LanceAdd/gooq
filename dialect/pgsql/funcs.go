package pgsql

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

func Count(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("COUNT", field)
}

func CountDistinct(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("COUNT", gooq.Distinct(field))
}

func Sum(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("SUM", field)
}

func Avg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("AVG", field)
}

func Min(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("MIN", field)
}

func Max(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("MAX", field)
}

func AnyValue(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("ANY_VALUE", field)
}

func ArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("ARRAY_AGG", field)
}

func BitAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("BIT_AND", field)
}

func BitOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("BIT_OR", field)
}

func BitXor(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("BIT_XOR", field)
}

func BoolAnd(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("BOOL_AND", field)
}

func BoolOr(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("BOOL_OR", field)
}

func Every(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("EVERY", field)
}

func JsonArrayAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("JSON_ARRAYAGG", field)
}

func JsonObjectAgg(key, value any) *gooq.FuncExpr {
	return gooq.NewFunc("JSON_OBJECTAGG", key, value)
}

func Grouping(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("GROUPING", field)
}

func XmlAgg(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("XMLAGG", field)
}

func Concat(args ...any) *gooq.FuncExpr {
	return gooq.NewFunc("CONCAT", args...)
}

func Substring(s any, start, length any) *gooq.FuncExpr {
	return gooq.NewFunc("SUBSTRING", s, start, length)
}

func Upper(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("UPPER", e)
}

func Lower(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("LOWER", e)
}

func Trim(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("TRIM", e)
}

func Replace(s, old, new any) *gooq.FuncExpr {
	return gooq.NewFunc("REPLACE", s, old, new)
}

func Length(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("LENGTH", e)
}

func Abs(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("ABS", e)
}

func Ceil(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("CEIL", e)
}

func Floor(e gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("FLOOR", e)
}

func Mod(a, b any) *gooq.FuncExpr {
	return gooq.NewFunc("MOD", a, b)
}

func Coalesce(args ...any) *gooq.FuncExpr {
	return gooq.NewFunc("COALESCE", args...)
}

func Rank() *gooq.FuncExpr {
	return gooq.NewFunc("RANK")
}

func RowNumber() *gooq.FuncExpr {
	return gooq.NewFunc("ROW_NUMBER")
}

func DenseRank() *gooq.FuncExpr {
	return gooq.NewFunc("DENSE_RANK")
}

func Ntile(n int) *gooq.FuncExpr {
	return gooq.NewFunc("NTILE", n)
}

func Lag(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.NewFunc("LAG", field, offset, defaultValue)
}

func Lead(field gooq.Expression, offset, defaultValue any) *gooq.FuncExpr {
	return gooq.NewFunc("LEAD", field, offset, defaultValue)
}

func CumeDist() *gooq.FuncExpr {
	return gooq.NewFunc("CUME_DIST")
}

func PercentRank() *gooq.FuncExpr {
	return gooq.NewFunc("PERCENT_RANK")
}

func PercentileCont(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("PERCENTILE_CONT", fraction).RenderWith(
		func(rc *gooq.RenderContext, argsSQL []string) string {
			return fmt.Sprintf(
				"PERCENTILE_CONT(%s) WITHIN GROUP (ORDER BY %s)",
				argsSQL[0], sqlgen.RenderExprList(rc, orderBy),
			)
		},
	)
}

func PercentileDisc(fraction any, orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("PERCENTILE_DISC", fraction).RenderWith(
		func(rc *gooq.RenderContext, argsSQL []string) string {
			return fmt.Sprintf(
				"PERCENTILE_DISC(%s) WITHIN GROUP (ORDER BY %s)",
				argsSQL[0], sqlgen.RenderExprList(rc, orderBy),
			)
		},
	)
}

func Mode(orderBy ...gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("MODE").RenderWith(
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

// Round 先转成 numeric，避免 round(double precision, integer)。
func Round(e gooq.Expression, decimals any) *gooq.FuncExpr {
	return gooq.NewFunc("ROUND", e, decimals).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("ROUND((%s)::numeric, %s)", argsSQL[0], argsSQL[1])
	})
}

func IfNull(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("IFNULL", a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("COALESCE(%s, %s)", argsSQL[0], argsSQL[1])
	})
}

// Now 渲染事务开始时的带时区时间。
func Now() *gooq.FuncExpr {
	return gooq.NewFunc("NOW").RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "NOW()"
	})
}

func CurDate() *gooq.FuncExpr {
	return gooq.NewFunc("CURDATE").RenderWith(func(_ *gooq.RenderContext, _ []string) string {
		return "CURRENT_DATE"
	})
}

func DateAdd(date gooq.Expression, count any, unit string) *gooq.FuncExpr {
	return gooq.NewFunc("DATE_ADD", date, count).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		canonical, err := sqlgen.CanonicalDateUnit(unit)
		if err != nil {
			rc.Fail(err)
			return ""
		}
		arg := map[string]string{
			"YEAR": "years", "MONTH": "months", "DAY": "days",
			"HOUR": "hours", "MINUTE": "mins", "SECOND": "secs",
		}[canonical]
		return fmt.Sprintf("(%s + make_interval(%s => %s::int))", argsSQL[0], arg, argsSQL[1])
	})
}

func DateDiff(a, b gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("DATEDIFF", a, b).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("(%s)::date - (%s)::date", argsSQL[0], argsSQL[1])
	})
}

// DateFormat 日期格式化（TO_CHAR）；format 使用 MySQL 格式符（%Y-%m-%d 等），这里转换。
func DateFormat(field gooq.Expression, format string) *gooq.FuncExpr {
	return gooq.NewFunc("DATE_FORMAT", field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("TO_CHAR(%s, %s)", argsSQL[0], sqlgen.QuoteLiteralStandard(sqlgen.TOCharFormat(format)))
	})
}

// GroupConcat 渲染 STRING_AGG。DISTINCT 自 PostgreSQL 16 起可用。
func GroupConcat(options GroupConcatOptions) *gooq.FuncExpr {
	return gooq.NewFunc("GROUP_CONCAT", options.Field).RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
		separator := options.Separator
		if separator == "" {
			separator = ","
		}
		distinct := ""
		if options.Distinct {
			distinct = "DISTINCT "
		}
		var orderSQL string
		if len(options.OrderBy) > 0 {
			parts := make([]string, 0, len(options.OrderBy))
			for _, item := range options.OrderBy {
				parts = append(parts, rc.Render(item))
			}
			orderSQL = strings.Join(parts, ", ")
		}
		if options.Distinct && orderSQL != "" && !sqlgen.SameAggregateOrder(argsSQL[0], orderSQL) {
			rc.Fail(fmt.Errorf("gooq: GROUP_CONCAT DISTINCT with a different ORDER BY is not supported by dialect %s", Dialect))
			return ""
		}
		sqlStr := fmt.Sprintf("STRING_AGG(%s%s, %s", distinct, argsSQL[0], sqlgen.QuoteLiteralStandard(separator))
		if orderSQL != "" {
			sqlStr += " ORDER BY " + orderSQL
		}
		return sqlStr + ")"
	})
}

func Median(field gooq.Expression) *gooq.FuncExpr {
	return gooq.NewFunc("MEDIAN", field).RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
		return fmt.Sprintf("PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY %s)", argsSQL[0])
	})
}
