// 本文件为表达式层单元测试：算术、CASE、RAW、CAST、自定义节点与方言占位符（直接渲染，不经构建器）。
package gooq_test

import (
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/pgsql"
	"github.com/lanceadd/gooq/dialect/sqlite"
)

// renderExpr 以指定方言渲染表达式并返回 SQL 与参数。
func renderExpr(spec gooq.DialectSpec, e gooq.Expression) (string, []any) {
	rc := gooq.NewRenderContext(spec)
	return rc.Render(e), rc.Args()
}

func TestFuncExprRequiresRenderer(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		rc := gooq.NewRenderContext(mysql.Spec{})
		sqlText := rc.Render(gooq.NewFunc(gooq.Raw("x")))
		t.Assert(sqlText, "")
		t.AssertNE(rc.Err(), nil)
		t.Assert(rc.Err().Error(), "gooq: function renderer is required")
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

// pgAwareConcat 是自定义节点示例：实现 Expression 即可参与渲染。
type pgAwareConcat struct {
	a, b gooq.Expression
}

func (c pgAwareConcat) Render(rc *gooq.RenderContext) string {
	aSQL := rc.Render(c.a)
	bSQL := rc.Render(c.b)
	if rc.Dialect() == pgsql.Dialect {
		return "(" + aSQL + " || " + bSQL + ")"
	}
	return "CONCAT(" + aSQL + ", " + bSQL + ")"
}

func (c pgAwareConcat) SubExpressions() []gooq.Expression {
	return []gooq.Expression{c.a, c.b}
}

func TestDsl_CustomNode(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _ := renderExpr(mysql.Spec{}, pgAwareConcat{a: testUser.Name, b: gooq.Str("-x")})
		t.Assert(sql, "CONCAT(`user`.`name`, '-x')")

		sql, _ = renderExpr(pgsql.Spec{}, pgAwareConcat{a: testUser.Name, b: gooq.Str("-x")})
		t.Assert(sql, `("user"."name" || '-x')`)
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
