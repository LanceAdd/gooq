package gooq_test

import (
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
)

type rawSelectQuery struct{}

func (rawSelectQuery) BuildQuery(gooq.QueryScope) (gooq.QueryRef, error) {
	return gooq.QueryRef{Statement: &gooq.SelectStatement{
		Fields: []gooq.Expression{gooq.Raw("1")},
		From:   gooq.TableRef{Name: "t"},
	}}, nil
}

func TestConditionChain(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args := renderExpr(mysql.Spec{}, testUser.Age.Gt(11).Or(testUser.Age.Lt(-1)))
		t.Assert(sql, "(`user`.`age` > ? OR `user`.`age` < ?)")
		t.AssertEQ(args, []any{11, -1})

		sql, args = renderExpr(mysql.Spec{}, testUser.Name.Gt("m").Or(testUser.Age.Lt(-1)))
		t.Assert(sql, "(`user`.`name` > ? OR `user`.`age` < ?)")
		t.AssertEQ(args, []any{"m", -1})

		sql, args = renderExpr(mysql.Spec{}, testUser.Age.Gt(11).Or(testUser.Age.Lt(-1)).And(testUser.Status.Eq("vip")))
		t.Assert(sql, "((`user`.`age` > ? OR `user`.`age` < ?) AND `user`.`status` = ?)")
		t.AssertEQ(args, []any{11, -1, "vip"})

		sql, args = renderExpr(mysql.Spec{}, testUser.Age.Gt(11).Or(testUser.Age.Lt(-1).And(testUser.Status.Eq("vip"))))
		t.Assert(sql, "(`user`.`age` > ? OR (`user`.`age` < ? AND `user`.`status` = ?))")
		t.AssertEQ(args, []any{11, -1, "vip"})

		sql, args = renderExpr(mysql.Spec{}, testUser.Age.Gt(11).Or(testUser.Age.Lt(-1), testUser.Status.Eq("vip")))
		t.Assert(sql, "(`user`.`age` > ? OR `user`.`age` < ? OR `user`.`status` = ?)")
		t.AssertEQ(args, []any{11, -1, "vip"})

		sql, args = renderExpr(mysql.Spec{}, testUser.Age.Gt(11).Or(nil, testUser.Age.Lt(-1)))
		t.Assert(sql, "(`user`.`age` > ? OR `user`.`age` < ?)")
		t.AssertEQ(args, []any{11, -1})

		sql, _ = renderExpr(mysql.Spec{}, testUser.Status.Eq("banned").Not())
		t.Assert(sql, "(NOT `user`.`status` = ?)")

		sql, args = renderExpr(mysql.Spec{}, gooq.OR(testUser.Age.Gt(11), testUser.Age.Lt(-1)).And(testUser.Status.Eq("vip")))
		t.Assert(sql, "((`user`.`age` > ? OR `user`.`age` < ?) AND `user`.`status` = ?)")
		t.AssertEQ(args, []any{11, -1, "vip"})

		sql, args = renderExpr(mysql.Spec{}, gooq.Gt(testUser.Age.Add(1), 11).Or(gooq.Lt(testUser.Age, 0)))
		t.Assert(sql, "((`user`.`age` + ?) > ? OR `user`.`age` < ?)")
		t.AssertEQ(args, []any{1, 11, 0})

		sql, args = renderExpr(mysql.Spec{}, gooq.Exists(rawSelectQuery{}).And(testUser.Age.Gt(11)))
		t.Assert(sql, "(EXISTS (SELECT 1 FROM `t`) AND `user`.`age` > ?)")
		t.AssertEQ(args, []any{11})

		base := testUser.Age.Gt(11)
		t.Assert(gooq.Cond(base), base)
		t.Assert(gooq.Cond(nil), nil)
		sql, args = renderExpr(mysql.Spec{}, gooq.Cond(gooq.Raw("a = 1")).Or(testUser.Age.Lt(-1)))
		t.Assert(sql, "(a = 1 OR `user`.`age` < ?)")
		t.AssertEQ(args, []any{-1})

		t.Assert(gooq.ReferencesColumn([]gooq.Expression{testUser.Name.Gt("m").Or(testUser.Age.Lt(-1))}, testUser.TableBase, "age"), true)
		t.Assert(gooq.ReferencesColumn([]gooq.Expression{testUser.Name.Gt("m").Or(testUser.Age.Lt(-1))}, testUser.TableBase, "id"), false)
	})
}
