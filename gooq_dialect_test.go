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

func (bracketDialect) QuoteLiteral(s string) string { return "'" + s + "'" }

func (bracketDialect) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

func (bracketDialect) RenderSelect(*gooq.RenderContext, gooq.SelectStatement) (string, error) {
	return "SELECT", nil
}

func (bracketDialect) RenderInsert(_ *gooq.RenderContext, stmt gooq.InsertStatement) (string, error) {
	if stmt.Upsert != nil && stmt.Upsert.DoNothing {
		return "INSERT IGNORE", nil
	}
	return "INSERT", nil
}

func (bracketDialect) RenderUpdate(*gooq.RenderContext, gooq.UpdateStatement) (string, error) {
	return "UPDATE", nil
}

func (bracketDialect) RenderDelete(*gooq.RenderContext, gooq.DeleteStatement) (string, error) {
	return "DELETE", nil
}

func (bracketDialect) RenderExists(*gooq.RenderContext, gooq.SelectStatement) (string, error) {
	return "EXISTS", nil
}

var dialectTestTable = gooq.NewTableBase(&gooq.TableMeta{TableName: "t"})

func TestDialectSpec_BuiltinAndCustom(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		mysqlSpec := mysql.Spec{}
		t.Assert(mysqlSpec.Quote("user"), "`user`")
		t.Assert(mysqlSpec.Placeholder(1), "?")

		rc := gooq.NewRenderContext(sqlite.Spec{})
		sqlText, err := sqlite.Spec{}.RenderInsert(rc, gooq.InsertStatement{
			Table:   dialectTestTable,
			Columns: []string{"id", "name"},
			Rows:    [][]gooq.Value{{{Value: 1}, {Value: "x"}}},
			Upsert: &gooq.UpsertClause{
				ConflictCols: []string{"id"},
				Updates:      []gooq.Assignment{{Column: "name", Value: "x"}},
			},
		})
		t.AssertNil(err)
		t.Assert(strings.Contains(sqlText, "ON CONFLICT"), true)
		t.Assert(strings.Contains(sqlText, "ON DUPLICATE KEY"), false)

		existsStmt := gooq.SelectStatement{
			Fields: []gooq.Expression{gooq.Raw("1")},
			From:   dialectTestTable,
		}
		existsSQL, err := mysqlSpec.RenderExists(gooq.NewRenderContext(mysqlSpec), existsStmt)
		t.AssertNil(err)
		t.Assert(existsSQL, "SELECT EXISTS (SELECT 1 FROM `t`)")
		existsSQL, err = dm.Spec{}.RenderExists(gooq.NewRenderContext(dm.Spec{}), existsStmt)
		t.AssertNil(err)
		t.Assert(existsSQL, `SELECT COUNT(*) FROM (SELECT 1 FROM "T") WHERE ROWNUM = 1`)

		var bracket gooq.DialectSpec = bracketDialect{}
		t.Assert(bracket.Name(), gooq.Dialect("bracket"))
		t.Assert(bracket.Quote("user"), "[user]")
		insertSQL, err := bracket.RenderInsert(gooq.NewRenderContext(bracket), gooq.InsertStatement{
			Upsert: &gooq.UpsertClause{DoNothing: true},
		})
		t.AssertNil(err)
		t.Assert(insertSQL, "INSERT IGNORE")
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
