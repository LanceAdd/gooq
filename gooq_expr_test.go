// 本文件为表达式层单元测试：算术、CASE、RAW、CAST、函数片段与方言占位符（经 ResolveContext 归一后渲染）。
package gooq_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/pgsql"
	"github.com/lanceadd/gooq/dialect/sqlite"
)

// renderExpr 以指定方言渲染表达式并返回 SQL 与参数。
func renderExpr(spec gooq.DialectSpec, e gooq.Expression) (string, []any) {
	sql, args, _ := renderExprWithErr(spec, e)
	return sql, args
}

func renderExprWithErr(spec gooq.DialectSpec, e gooq.Expression) (string, []any, error) {
	rc := gooq.NewRenderContext(spec)
	resolve := gooq.NewResolveContext(nil, false, nil)
	normalized, err := resolve.Expr(e, gooq.QueryScope{})
	if err != nil {
		return "", nil, err
	}
	sql := rc.Render(normalized)
	return sql, rc.Args(), rc.Err()
}

func TestFuncExpr_InvalidFunc(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := renderExprWithErr(mysql.Spec{}, gooq.InvalidFunc(errors.New("bad option")))
		t.Assert(sql, "")
		t.AssertNE(err, nil)
		t.Assert(err.Error(), "bad option")

		_, _, err = renderExprWithErr(mysql.Spec{}, mysql.DateAdd(testUser.CreatedAt, 1, "WEEK"))
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "date unit"), true)
	})
}

func TestDsl_Arith(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		cases := []struct {
			expr gooq.Expression
			sql  string
			args []any
		}{
			{testUser.Age.Add(1), "(`user`.`age` + ?)", []any{1}},
			{testUser.Age.Sub(1), "(`user`.`age` - ?)", []any{1}},
			{testUser.Age.Mul(2), "(`user`.`age` * ?)", []any{2}},
			{testUser.Age.Div(2), "(`user`.`age` / ?)", []any{2}},
			{gooq.Add(testUser.Age, gooq.Mul(2, testUser.Age)), "(`user`.`age` + (? * `user`.`age`))", []any{2}},
			{gooq.Negate(testUser.Age), "(-`user`.`age`)", nil},
		}
		for _, c := range cases {
			sql, args := renderExpr(mysql.Spec{}, c.expr)
			t.Assert(sql, c.sql)
			if c.args == nil {
				t.Assert(len(args), 0)
			} else {
				t.AssertEQ(args, c.args)
			}
		}
	})
}

func TestDsl_Case(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args := renderExpr(mysql.Spec{}, gooq.Case().
			When(testUser.Age.Gt(60)).Then(gooq.Str("old")).
			When(testUser.Age.Gt(18)).Then(gooq.Str("adult")).
			Else(gooq.Str("young")).
			End().As("bucket"))
		t.Assert(sql, "CASE WHEN `user`.`age` > ? THEN 'old' WHEN `user`.`age` > ? THEN 'adult' ELSE 'young' END AS `bucket`")
		t.AssertEQ(args, []any{60, 18})
	})
}

func TestDsl_Raw(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args := renderExpr(mysql.Spec{}, gooq.Raw("JSON_EXTRACT(data, ?)", "$.name"))
		t.Assert(sql, "JSON_EXTRACT(data, ?)")
		t.AssertEQ(args, []any{"$.name"})
	})
}

func TestDsl_Cast(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _ := renderExpr(mysql.Spec{}, testUser.Age.Cast(gooq.LocalTypeString))
		t.Assert(sql, "CAST(`user`.`age` AS CHAR)")

		sql, _ = renderExpr(pgsql.Spec{}, gooq.Cast(testUser.Age, gooq.LocalTypeInt64))
		t.Assert(sql, `CAST("user"."age" AS BIGINT)`)

		sql, args := renderExpr(sqlite.Spec{}, gooq.Eq(testUser.Age.Cast(gooq.LocalTypeString), gooq.Str("18")))
		t.Assert(sql, `CAST("user"."age" AS TEXT) = '18'`)
		t.Assert(len(args), 0)

		sql, _ = renderExpr(pgsql.Spec{}, gooq.Str("a'b"))
		t.Assert(sql, `'a''b'`)
		sql, _ = renderExpr(mysql.Spec{}, gooq.Str(`a'b\`))
		t.Assert(sql, `'a''b\\'`)

		sql, _ = renderExpr(mysql.Spec{}, testUser.CreatedAt.Cast(gooq.LocalTypeDatetime))
		t.Assert(sql, "CAST(`user`.`created_at` AS DATETIME)")
	})
}

// customConcat 用显式片段构造函数语法：CONCAT(a, b)。
func customConcat(a gooq.Expression, b any) *gooq.FuncExpr {
	return gooq.NewCallParts(
		gooq.CallText("CONCAT("),
		gooq.CallOperand(a),
		gooq.CallText(", "),
		gooq.CallOperand(b),
		gooq.CallText(")"),
	)
}

func TestDsl_CallPartsFunction(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args := renderExpr(mysql.Spec{}, customConcat(testUser.Name, gooq.Str("-x")))
		t.Assert(sql, "CONCAT(`user`.`name`, '-x')")
		t.Assert(len(args), 0)

		sql, args = renderExpr(pgsql.Spec{}, customConcat(testUser.Name, "vip"))
		t.Assert(sql, `CONCAT("user"."name", $1)`)
		t.AssertEQ(args, []any{"vip"})
	})
}

func TestExpressionWalk_FunctionOrderBy(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		groupConcat := mysql.GroupConcat(mysql.GroupConcatOptions{
			Field:   testUser.Name,
			OrderBy: []gooq.Expression{testUser.Status.Asc()},
		})
		t.Assert(gooq.ReferencesColumn([]gooq.Expression{groupConcat}, testUser.TableBase, "status"), true)
		t.Assert(gooq.ReferencesColumn([]gooq.Expression{groupConcat}, testUser.TableBase, "age"), false)

		stringAgg := pgsql.StringAgg(pgsql.StringAggOptions{
			Field:   testUser.Name,
			OrderBy: []gooq.Expression{testUser.Status.Desc()},
		})
		t.Assert(gooq.ReferencesColumn([]gooq.Expression{stringAgg}, testUser.TableBase, "status"), true)
	})
}

func TestStringAggDistinctOrder(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		_, _, err := renderExprWithErr(pgsql.Spec{}, pgsql.StringAgg(pgsql.StringAggOptions{
			Field:    testUser.Name,
			Distinct: true,
			OrderBy:  []gooq.Expression{testUser.Status.Asc()},
		}))
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "STRING_AGG DISTINCT"), true)

		sql, _ := renderExpr(pgsql.Spec{}, pgsql.StringAgg(pgsql.StringAggOptions{
			Field:    testUser.Name,
			Distinct: true,
			OrderBy:  []gooq.Expression{testUser.Name.Asc()},
		}))
		t.Assert(sql, `STRING_AGG(DISTINCT "user"."name", ',' ORDER BY "user"."name" ASC)`)
	})
}

func TestDsl_Placeholder_Dialects(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args := renderExpr(pgsql.Spec{}, gooq.AND(testUser.Age.Gt(18), testUser.Status.Eq("vip")))
		t.Assert(sql, `("user"."age" > $1 AND "user"."status" = $2)`)
		t.AssertEQ(args, []any{18, "vip"})

		sql, args = renderExpr(sqlite.Spec{}, testUser.Age.In(1, 2, 3))
		t.Assert(sql, `"user"."age" IN (?, ?, ?)`)
		t.AssertEQ(args, []any{1, 2, 3})
	})
}
