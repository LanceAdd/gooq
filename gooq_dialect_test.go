package gooq_test

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/dm"
	"github.com/lanceadd/gooq/dialect/gaussdb"
	"github.com/lanceadd/gooq/dialect/mariadb"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/oceanbase"
	"github.com/lanceadd/gooq/dialect/pgsql"
	"github.com/lanceadd/gooq/dialect/sqlite"
	"github.com/lanceadd/gooq/dialect/tidb"
)

type bracketDialect struct{}

func (bracketDialect) Name() gooq.Dialect { return "bracket" }

func (bracketDialect) Quote(ident string) string { return "[" + ident + "]" }

func (bracketDialect) Placeholder(int) string { return "?" }

func (bracketDialect) CastType(gooq.LocalType) string { return "TEXT" }

func (bracketDialect) ShareLock() string { return "" }

func (bracketDialect) Returning() string { return "" }

func (bracketDialect) RenderLimit(*gooq.RenderContext, int, int) string { return "" }

func (bracketDialect) InsertKeyword(doNothing bool) string {
	if doNothing {
		return "INSERT IGNORE"
	}
	return "INSERT"
}

func (bracketDialect) RenderUpsert(*gooq.RenderContext, gooq.UpsertClause) (string, error) {
	return "", nil
}

func (bracketDialect) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

func (bracketDialect) RenderDelete(*gooq.RenderContext, string, []gooq.JoinRender, string) (string, error) {
	return "", nil
}

func (bracketDialect) RenderExists(_ *gooq.RenderContext, subSQL string) string {
	return "SELECT EXISTS (" + subSQL + ")"
}

func (bracketDialect) RenderUpdate(*gooq.RenderContext, string, string, string, []gooq.JoinRender) (string, error) {
	return "", nil
}

func (bracketDialect) JoinKeyword(keyword string) string { return keyword }

func (bracketDialect) SupportsGroup(string) error { return nil }

func (bracketDialect) RollupWith() bool { return false }

func (bracketDialect) OmitLock() bool { return false }

func (bracketDialect) QuoteLiteral(s string) string { return "'" + s + "'" }

func TestDialectSpec_BuiltinAndCustom(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		mysqlSpec := mysql.Spec{}
		t.Assert(mysqlSpec.Quote("user"), "`user`")
		t.Assert(mysqlSpec.Placeholder(1), "?")

		rc := gooq.NewRenderContext(sqlite.Spec{})
		sqlText, err := sqlite.Spec{}.RenderUpsert(rc, gooq.UpsertClause{
			ConflictCols: []string{"id"},
			Updates:      map[string]any{"name": "x"},
		})
		t.AssertNil(err)
		t.Assert(strings.Contains(sqlText, "ON CONFLICT"), true)
		t.Assert(strings.Contains(sqlText, "ON DUPLICATE KEY"), false)

		t.Assert(mysqlSpec.RenderExists(nil, "SELECT 1"), "SELECT EXISTS (SELECT 1)")
		t.Assert(dm.Spec{}.RenderExists(nil, "SELECT 1"), "SELECT COUNT(*) FROM (SELECT 1) WHERE ROWNUM = 1")

		var bracket gooq.DialectSpec = bracketDialect{}
		t.Assert(bracket.Name(), gooq.Dialect("bracket"))
		t.Assert(bracket.Quote("user"), "[user]")
		t.Assert(bracket.InsertKeyword(true), "INSERT IGNORE")
	})
}

func TestRenderCreateTableLike(t *testing.T) {
	cases := []struct {
		spec gooq.DialectSpec
		want string
	}{
		{mysql.Spec{}, "CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1`"},
		{mariadb.Spec{}, "CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1`"},
		{tidb.Spec{}, "CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1`"},
		{oceanbase.Spec{}, "CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1`"},
		{pgsql.Spec{}, `CREATE TABLE IF NOT EXISTS "employee_3" (LIKE "employee_1" INCLUDING ALL)`},
		{gaussdb.Spec{}, `CREATE TABLE IF NOT EXISTS "employee_3" (LIKE "employee_1" INCLUDING ALL)`},
	}
	for _, c := range cases {
		renderer, ok := c.spec.(gooq.TableLikeRenderer)
		if !ok {
			t.Fatalf("%s does not implement TableLikeRenderer", c.spec.Name())
		}
		got, err := renderer.RenderCreateTableLike(gooq.NewRenderContext(c.spec), "employee_1", "employee_3")
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Fatalf("%s: %s", c.spec.Name(), got)
		}
	}
	for _, spec := range []gooq.DialectSpec{sqlite.Spec{}, dm.Spec{}} {
		if _, ok := spec.(gooq.TableLikeRenderer); ok {
			t.Fatalf("%s should not support CREATE TABLE LIKE", spec.Name())
		}
	}
}

func TestRenderExcluded(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		cases := []struct {
			spec gooq.DialectSpec
			want string
		}{
			{mysql.Spec{}, "VALUES(`name`)"},
			{pgsql.Spec{}, `EXCLUDED."name"`},
			{sqlite.Spec{}, `EXCLUDED."name"`},
			{dm.Spec{}, `T2."NAME"`},
		}
		for _, c := range cases {
			rc := gooq.NewRenderContext(c.spec)
			sql := gooq.Excluded(testUser.Name).Render(rc)
			t.Assert(sql, c.want)
			t.Assert(len(rc.Args()), 0)
		}
		rc := gooq.NewRenderContext(nil)
		sql := gooq.Excluded(testUser.Name).Render(rc)
		t.Assert(sql, "")
		t.Assert(len(rc.Args()), 0)
		t.AssertNE(rc.Err(), nil)
	})
}
