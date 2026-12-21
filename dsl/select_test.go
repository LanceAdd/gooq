// 本文件为 SELECT 渲染单元测试：条件/软删/JOIN/子查询/分组/集合/CTE/锁/分页/窗口。
package dsl

import (
	"context"
	"strings"
	"testing"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/dm"
	"github.com/lanceadd/gooq/dialect/gaussdb"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/pgsql"
	"github.com/lanceadd/gooq/dialect/sqlite"

	"github.com/gogf/gf/v2/test/gtest"
)

func TestDsl_Select_GroupExtAlreadySet(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		_, _, err := Select(testUser.Status).From(testUser).
			GroupRollup(testUser.Status).
			GroupCube(testUser.Status).
			ToSql(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "GROUP BY extension is already set"), true)
	})
}

func TestDsl_Select_Basic(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args, err := Select(testUser.Id, testUser.Name).
			From(testUser).
			Where(testUser.Age.Gt(18)).
			Order(testUser.Id.Desc()).
			Limit(10).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id`, `user`.`name` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL ORDER BY `user`.`id` DESC LIMIT 10")
		t.AssertEQ(args, []any{18})

		sql, _, err = Select(testUser.Id).From(testUser).Offset(20).Limit(10).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 10 OFFSET 20")

		sql, _, err = Select(testUser.Id).From(testUser).Offset(20).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 18446744073709551615 OFFSET 20")

		sql, _, err = Select(testUser.Id).From(testUser).Offset(20).ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL OFFSET 20`)

		sql, _, err = Select(testUser.Id).From(testUser).Offset(20).ToSql(sqlite.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL LIMIT -1 OFFSET 20`)

		sql, _, err = Select(testUser.Id).From(testUser).Page(2, 10).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 10 OFFSET 10")

		sql, _, err = Select(testUser.Id).From(testUser).Distinct().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT DISTINCT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL")

		_, _, err = Select(testUser.Id).From(testUser).ToSql(nil)
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "dialect is required"), true)
	})
}

func TestDsl_Select_AllFields_FieldsEx(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.AllFields()).From(testUser).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id`, `user`.`name`, `user`.`age`, `user`.`status`, `user`.`created_at`, `user`.`deleted_at` FROM `user` WHERE `user`.`deleted_at` IS NULL")

		sql, _, err = Select(testUser.Id).From(testUser).FieldsEx(testUser.CreatedAt, testUser.DeletedAt).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id`, `user`.`name`, `user`.`age`, `user`.`status` FROM `user` WHERE `user`.`deleted_at` IS NULL")
	})
}

func TestDsl_Schema(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		su := newSchemaUserTable("")

		sql, _, err := Select(su.Id, su.Name).From(su).Where(su.Id.Eq(1)).ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "public"."user"."id", "public"."user"."name" FROM "public"."user" WHERE ("public"."user"."id" = $1)`)

		sql, _, err = Select(su.Id).From(su).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `public`.`user`.`id` FROM `public`.`user`")

		// 别名遮蔽 schema：字段用别名前缀。
		u1 := su.As("u1")
		sql, _, err = Select(u1.Id).From(u1).ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "u1"."id" FROM "public"."user" AS "u1"`)

		// DML：INSERT 与 DELETE 目标表带 schema 限定。
		sql, _, err = Insert(su).Columns(su.Name).Values("a").ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `INSERT INTO "public"."user" ("name") VALUES ($1)`)

		sql, _, err = Delete(su).Where(su.Id.Eq(1)).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "DELETE FROM `public`.`user` WHERE (`public`.`user`.`id` = ?)")
	})
}

func TestDsl_Select_SoftDelete(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.Id).From(testUser).Unscoped().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user`")

		sql, _, err = Select(testUser.Id).From(testUser).
			Where(testUser.DeletedAt.IsNull()).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (`user`.`deleted_at` IS NULL)")

		sql, _, err = Select(testUserRole.Id).From(testUserRole).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user_role`.`id` FROM `user_role`")

		// Eq(列, 值) 也算显式接管，不再补 IS NULL。
		sql, args, err := Select(testUser.Id).From(testUser).
			Where(gooq.Eq(testUser.DeletedAt, "2026-10-10")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (`user`.`deleted_at` = ?)")
		t.AssertEQ(args, []any{"2026-10-10"})
	})
}

func TestDsl_Select_JoinSoftDelete(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		u := testUser.As("u")
		r := testRole.As("r")

		sql, _, err := Select(u.Id).From(u).
			LeftJoin(r).On(r.Id.EqExpr(u.Id)).
			Where(u.DeletedAt.IsNotNull()).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u`.`id` FROM `user` AS `u` LEFT JOIN `role` AS `r` ON (`r`.`id` = `u`.`id`) AND `r`.`deleted_at` IS NULL WHERE (`u`.`deleted_at` IS NOT NULL)")

		flag := gooq.NewTableBase(&gooq.TableMeta{
			TableName: "flag",
			Fields: []gooq.FieldMeta{
				{ColumnName: "id", LocalType: gooq.LocalTypeInt64, Primary: true},
				{ColumnName: "deleted", LocalType: gooq.LocalTypeInt, SoftDelete: true},
			},
		})
		sql, args, err := Select(flag.Field("id")).From(flag).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `flag`.`id` FROM `flag` WHERE `flag`.`deleted` = 0")
		t.Assert(len(args), 0)

		bad := gooq.NewTableBase(&gooq.TableMeta{
			TableName: "note",
			Fields: []gooq.FieldMeta{
				{ColumnName: "id", LocalType: gooq.LocalTypeInt64},
				{ColumnName: "deleted_at", LocalType: gooq.LocalTypeString, SoftDelete: true},
			},
		})
		_, _, err = Select(bad.Field("id")).From(bad).ToSql(mysql.Spec{})
		t.AssertNE(err, nil)
	})
}

func TestDsl_Select_Join(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		u := testUser.As("u")
		ur := testUserRole.As("ur")
		r := testRole.As("r")

		sql, args, err := Select(u.Id, r.Name).
			From(u).
			InnerJoin(ur).On(ur.UserId.EqExpr(u.Id)).
			InnerJoin(r).On(r.Id.EqExpr(ur.RoleId)).
			Where(r.Name.Eq("admin")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u`.`id`, `r`.`name` FROM `user` AS `u` INNER JOIN `user_role` AS `ur` ON (`ur`.`user_id` = `u`.`id`) INNER JOIN `role` AS `r` ON (`r`.`id` = `ur`.`role_id`) WHERE (`r`.`name` = ?) AND `u`.`deleted_at` IS NULL AND `r`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{"admin"})

		sql, _, err = Select(u.Id).From(u).
			LeftJoin(r).On(r.Id.EqExpr(u.Id)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u`.`id` FROM `user` AS `u` LEFT JOIN `role` AS `r` ON (`r`.`id` = `u`.`id`) AND `r`.`deleted_at` IS NULL WHERE `u`.`deleted_at` IS NULL")

		// 无别名 JOIN：字段自动带表名前缀（避免同名列冲突）。
		sql, _, err = Select(testUser.Id).From(testUser).
			InnerJoin(testRole).On(testRole.Id.EqExpr(testUser.Id)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` INNER JOIN `role` ON (`role`.`id` = `user`.`id`) WHERE `user`.`deleted_at` IS NULL AND `role`.`deleted_at` IS NULL")
	})
}

func TestDsl_Select_Lateral(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		u := testUser.As("u")
		lt := Select(testCount(testUserRole.UserId).As("cnt")).
			From(testUserRole).Where(testUserRole.UserId.EqExpr(u.Id)).As("lt")

		sql, _, err := Select(u.Id, lt.Field("cnt")).From(u).
			LeftJoinLateral(lt).On(gooq.Raw("1 = 1")).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "u"."id", "lt"."cnt" FROM "user" AS "u" LEFT JOIN LATERAL (SELECT COUNT("user_role"."user_id") AS "cnt" FROM "user_role" WHERE ("user_role"."user_id" = "u"."id")) AS "lt" ON (1 = 1) WHERE "u"."deleted_at" IS NULL`)

		sql, _, err = Select(u.Id, lt.Field("cnt")).From(u).
			InnerJoinLateral(lt).On(gooq.Raw("1 = 1")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u`.`id`, `lt`.`cnt` FROM `user` AS `u` INNER JOIN LATERAL (SELECT COUNT(`user_role`.`user_id`) AS `cnt` FROM `user_role` WHERE (`user_role`.`user_id` = `u`.`id`)) AS `lt` ON (1 = 1) WHERE `u`.`deleted_at` IS NULL")

		_, _, err = Select(u.Id, lt.Field("cnt")).From(u).
			InnerJoinLateral(lt).On(gooq.Raw("1 = 1")).
			ToSql(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "LATERAL join is not supported"), true)

		_, _, err = Select(u.Id, lt.Field("cnt")).From(u).
			CrossJoinLateral(lt).
			ToSql(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "LATERAL join is not supported"), true)
	})
}

func TestDsl_Select_SelfJoin(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// 自连接：同一表的两个别名实例，字段随实例解析各自前缀。
		u1 := testUser.As("u1")
		u2 := testUser.As("u2")
		sql, _, err := Select(u1.Id, u2.Id).
			From(u1).
			InnerJoin(u2).On(u1.Id.EqExpr(u2.Id)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u1`.`id`, `u2`.`id` FROM `user` AS `u1` INNER JOIN `user` AS `u2` ON (`u1`.`id` = `u2`.`id`) WHERE `u1`.`deleted_at` IS NULL AND `u2`.`deleted_at` IS NULL")
	})
}

func TestDsl_Select_Subquery(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sub := Select(testRole.Id).From(testRole).Where(testRole.Name.Eq("admin"))

		sql, args, err := Select(testUser.Id).From(testUser).
			Where(testUser.Id.InExpr(sub)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (`user`.`id` IN (SELECT `role`.`id` FROM `role` WHERE (`role`.`name` = ?) AND `role`.`deleted_at` IS NULL)) AND `user`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{"admin"})

		sql, _, err = Select(testUser.Id).From(testUser).
			Where(gooq.Exists(sub)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (EXISTS (SELECT `role`.`id` FROM `role` WHERE (`role`.`name` = ?) AND `role`.`deleted_at` IS NULL)) AND `user`.`deleted_at` IS NULL")

		sql, _, err = Select(testUser.Id).From(testUser).
			Where(gooq.NotExists(sub)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (NOT EXISTS (SELECT `role`.`id` FROM `role` WHERE (`role`.`name` = ?) AND `role`.`deleted_at` IS NULL)) AND `user`.`deleted_at` IS NULL")

		sql, _, err = Select(testUser.Id).From(Select(testUser.Id).From(testUser).Where(testUser.Age.Gt(18)).As("t")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM (SELECT `user`.`id` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL) AS `t`")
	})
}

func TestDsl_Select_Correlated(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		// 相关子查询：子查询内引用外层别名，全限定前缀保证列归属。
		u := testUser.As("u")
		ur := testUserRole.As("ur")
		sql, _, err := Select(u.Id).From(u).
			Where(gooq.Exists(
				Select(ur.UserId).From(ur).Where(ur.UserId.EqExpr(u.Id)),
			)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `u`.`id` FROM `user` AS `u` WHERE (EXISTS (SELECT `ur`.`user_id` FROM `user_role` AS `ur` WHERE (`ur`.`user_id` = `u`.`id`))) AND `u`.`deleted_at` IS NULL")
	})
}

func TestDsl_Select_Group(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args, err := Select(testUser.Status, testCount(testUser.Id)).
			From(testUser).
			Group(testUser.Status).
			Having(gooq.Gt(testCount(testUser.Id), 2)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`status`, COUNT(`user`.`id`) FROM `user` WHERE `user`.`deleted_at` IS NULL GROUP BY `user`.`status` HAVING COUNT(`user`.`id`) > ?")
		t.AssertEQ(args, []any{2})

		sql, _, err = Select(testUser.Status).From(testUser).
			GroupRollup(testUser.Status).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`status` FROM `user` WHERE `user`.`deleted_at` IS NULL GROUP BY `user`.`status` WITH ROLLUP")

		sql, _, err = Select(testUser.Status).From(testUser).
			GroupCube(testUser.Status).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."status" FROM "user" WHERE "user"."deleted_at" IS NULL GROUP BY CUBE("user"."status")`)

		_, _, err = Select(testUser.Status).From(testUser).
			GroupCube(testUser.Status).
			ToSql(mysql.Spec{})
		t.AssertNE(err, nil)

		_, _, err = Select(testUser.Status).From(testUser).
			GroupRollup(testUser.Status).
			ToSql(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "ROLLUP is not supported"), true)
	})
}

func TestDsl_Select_SetOps(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(1)).
			UnionAll(Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(2))).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL UNION ALL SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL")

		sql, _, err = Select(testUser.Id).From(testUser).
			Intersect(Select(testUser.Id).From(testUser)).
			Except(Select(testUser.Id).From(testUser)).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL INTERSECT SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL EXCEPT SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL`)
	})
}

func TestDsl_Select_Cte(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := With("adults", Select(testUser.Id).From(testUser).Where(testUser.Age.Gt(18))).
			Fields(Cte("adults").Field("id")).From(Cte("adults")).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `WITH "adults" AS (SELECT "user"."id" FROM "user" WHERE ("user"."age" > $1) AND "user"."deleted_at" IS NULL) SELECT "adults"."id" FROM "adults"`)

		sql, _, err = With("Adults", Select(testUser.Id).From(testUser).Where(testUser.Age.Gt(18))).
			Fields(Cte("Adults").Field("id")).From(Cte("Adults")).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `WITH "Adults" AS (SELECT "user"."id" FROM "user" WHERE ("user"."age" > $1) AND "user"."deleted_at" IS NULL) SELECT "Adults"."id" FROM "Adults"`)

		sql, _, err = WithRecursive("t", Select(testUser.Id).From(testUser).Where(testUser.Id.Eq(1))).
			Fields(Cte("t").Field("id")).From(Cte("t")).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `WITH RECURSIVE "t" AS (SELECT "user"."id" FROM "user" WHERE ("user"."id" = $1) AND "user"."deleted_at" IS NULL) SELECT "t"."id" FROM "t"`)
	})
}

func TestDsl_Select_Lock(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.Id).From(testUser).LockForUpdate().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL FOR UPDATE")

		sql, _, err = Select(testUser.Id).From(testUser).LockInShareMode().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LOCK IN SHARE MODE")

		sql, _, err = Select(testUser.Id).From(testUser).LockInShareMode().ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL FOR SHARE`)

		sql, _, err = Select(testUser.Id).From(testUser).LockForUpdate().ToSql(sqlite.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL`)

		sql, _, err = Select(testUser.Id).From(testUser).LockForUpdate().SkipLocked().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL FOR UPDATE SKIP LOCKED")

		sql, _, err = Select(testUser.Id).From(testUser).LockForUpdate().NoWait().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL FOR UPDATE NOWAIT")

		sql, _, err = Select(testUser.Id).From(testUser).LockInShareMode().SkipLocked().ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LOCK IN SHARE MODE SKIP LOCKED")

		sql, _, err = Select(testUser.Id).From(testUser).LockInShareMode().NoWait().ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL FOR SHARE NOWAIT`)

		sql, _, err = Select(testUser.Id).From(testUser).LockForUpdate().SkipLocked().NoWait().ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL FOR UPDATE NOWAIT`)

		sql, _, err = Select(testUser.Id).From(testUser).LockForUpdate().SkipLocked().ToSql(gaussdb.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL FOR UPDATE SKIP LOCKED`)

		_, _, err = Select(testUser.Id).From(testUser).SkipLocked().ToSql(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "SKIP LOCKED requires LockForUpdate or LockInShareMode"), true)

		_, _, err = Select(testUser.Id).From(testUser).LockForUpdate().SkipLocked().ToSql(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "SKIP LOCKED is not supported by dialect sqlite"), true)

		_, _, err = Select(testUser.Id).From(testUser).LockForUpdate().NoWait().ToSql(dm.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "NOWAIT is not supported by dialect dm"), true)
	})
}

func TestDsl_Select_Conditions(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args, err := Select(testUser.Id).From(testUser).
			Where(testUser.Age.Lt(18).Or(testUser.Status.Eq("vip"))).
			Where(testUser.Name.Like("j%")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE ((`user`.`age` < ? OR `user`.`status` = ?)) AND (`user`.`name` LIKE ?) AND `user`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{18, "vip", "j%"})

		sql, _, err = Select(testUser.Id).From(testUser).
			Where(gooq.NOT(testUser.Status.Eq("banned"))).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE ((NOT `user`.`status` = ?)) AND `user`.`deleted_at` IS NULL")

		sql, args, err = Select(testUser.Id).From(testUser).
			Where(testUser.Age.Gt(11).Or(testUser.Age.Lt(-1))).
			Where(testUser.Status.Eq("vip")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE ((`user`.`age` > ? OR `user`.`age` < ?)) AND (`user`.`status` = ?) AND `user`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{11, -1, "vip"})

		sql, args, err = Select(testUser.Id).From(testUser).
			Where(testUser.Age.Between(18, 60)).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE (`user`.`age` BETWEEN ? AND ?) AND `user`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{18, 60})
	})
}

// TestDsl_Select_OrderRaw 验证 Raw 作为排序逃生舱：片段原样渲染（方向/NULLS 自定，不追加任何后缀）。
func TestDsl_Select_OrderRaw(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.Id).From(testUser).
			Order(gooq.Raw("`user`.`age` DESC NULLS LAST")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL ORDER BY `user`.`age` DESC NULLS LAST")

		sql, _, err = Select(testUser.Id).From(testUser).
			Order(gooq.Raw("RAND()")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL ORDER BY RAND()")
	})
}

func TestDsl_Select_Clone(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		base := Select(testUser.Id).From(testUser)
		sql1, _, err := base.Clone().Where(testUser.Age.Gt(18)).ToSql(mysql.Spec{})
		t.AssertNil(err)
		sql2, _, err := base.Clone().Where(testUser.Status.Eq("vip")).ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql1, "SELECT `user`.`id` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL")
		t.Assert(sql2, "SELECT `user`.`id` FROM `user` WHERE (`user`.`status` = ?) AND `user`.`deleted_at` IS NULL")
	})
}

// TestDsl_Select_OrderExpr 验证表达式排序：方向打包进表达式，Order/OrderAsc/OrderDesc 参数统一为 Expression。
func TestDsl_Select_OrderExpr(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := Select(testUser.Id).From(testUser).
			OrderDesc(gooq.Raw("ABS(`user`.`age`)")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL ORDER BY ABS(`user`.`age`) DESC")

		// Order 原样 + 链式追加混用；字段方向来自 Field.Desc()。
		sql, _, err = Select(testUser.Id).From(testUser).
			Order(testUser.Age.Desc()).
			OrderAsc(gooq.Raw("ABS(`user`.`age`)")).
			ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL ORDER BY `user`.`age` DESC, ABS(`user`.`age`) ASC")

		// 聚合排序：gooq.OrderDescExpr 包装任意表达式。
		sql, _, err = Select(testUser.Status, pgsql.Count(testUser.Id)).From(testUser).
			Group(testUser.Status).
			Order(gooq.OrderDescExpr(pgsql.Count(testUser.Id))).
			ToSql(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT "user"."status", COUNT("user"."id") FROM "user" WHERE "user"."deleted_at" IS NULL GROUP BY "user"."status" ORDER BY COUNT("user"."id") DESC`)
	})
}

// TestDsl_Select_CountGroup 验证分组计数外包子查询：COUNT 为分组结果行数。
func TestDsl_Select_CountGroup(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, _, err := SelectFrom(testUser).Group(testUser.Status).countSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT COUNT(*) FROM (SELECT * FROM `user` WHERE `user`.`deleted_at` IS NULL GROUP BY `user`.`status`) AS `t`")

		sql, _, err = SelectFrom(testUser).Group(testUser.Status).countSQL(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT COUNT(*) FROM (SELECT * FROM "user" WHERE "user"."deleted_at" IS NULL GROUP BY "user"."status") AS "t"`)

		sql, _, err = Select(testUser.Status).From(testUser).Distinct().countSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT COUNT(*) FROM (SELECT DISTINCT `user`.`status` FROM `user` WHERE `user`.`deleted_at` IS NULL) AS `t`")

		sql, _, err = Select(testUser.Status).From(testUser).Distinct().Limit(10).countSQL(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT COUNT(*) FROM (SELECT DISTINCT "user"."status" FROM "user" WHERE "user"."deleted_at" IS NULL) AS "t"`)

		sql, args, err := Select(testUser.Id, testUser.Name).From(testUser).
			Where(testUser.Age.Gt(18)).
			Order(testUser.Id.Desc()).
			Page(2, 10).
			countSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT COUNT(*) FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL")
		t.AssertEQ(args, []any{18})

		union := Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(1)).
			UnionAll(Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(2))).
			Order(testUser.Id.Asc()).
			Limit(5)
		sql, args, err = union.countSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT COUNT(*) FROM (SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL UNION ALL SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL) AS `t`")
		t.AssertEQ(args, []any{1, 2})
		unchanged, _, err := union.ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(strings.Contains(unchanged, "LIMIT 5"), true)
	})
}

func TestDsl_Select_ExistsSQL(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args, err := Select(testUser.Id, testUser.Name).From(testUser).
			Where(testUser.Age.Gt(18)).
			Order(testUser.Id.Desc()).
			Page(2, 10).
			existsSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT EXISTS (SELECT 1 FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL)")
		t.AssertEQ(args, []any{18})

		sql, args, err = Select(testUser.Id).From(testUser).
			Order(testUser.Id.Desc()).
			Page(2, 10).
			existsSQL(dm.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT COUNT(*) FROM (SELECT 1 FROM "USER" WHERE "USER"."DELETED_AT" IS NULL) WHERE ROWNUM = 1`)
		t.AssertEQ(len(args), 0)

		sql, _, err = Select(testUser.Status).From(testUser).
			Group(testUser.Status).
			Order(testUser.Status.Asc()).
			Limit(3).
			existsSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT EXISTS (SELECT 1 FROM (SELECT `user`.`status` FROM `user` WHERE `user`.`deleted_at` IS NULL GROUP BY `user`.`status`) AS `t`)")

		sql, _, err = Select(testUser.Status).From(testUser).Distinct().existsSQL(pgsql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, `SELECT EXISTS (SELECT 1 FROM (SELECT DISTINCT "user"."status" FROM "user" WHERE "user"."deleted_at" IS NULL) AS "t")`)

		sql, args, err = Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(1)).
			UnionAll(Select(testUser.Id).From(testUser).Where(testUser.Age.Eq(2))).
			Order(testUser.Id.Asc()).
			Limit(5).
			existsSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT EXISTS (SELECT 1 FROM (SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL UNION ALL SELECT `user`.`id` FROM `user` WHERE (`user`.`age` = ?) AND `user`.`deleted_at` IS NULL) AS `t`)")
		t.AssertEQ(args, []any{1, 2})
	})
}

func TestDsl_Select_OneRowSQL(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		offsetOnly := Select(testUser.Id).From(testUser).Offset(4)
		sql, _, err := offsetOnly.oneRowSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 1 OFFSET 4")
		unchanged, _, err := offsetOnly.ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(unchanged, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 18446744073709551615 OFFSET 4")

		limited := Select(testUser.Id).From(testUser).Limit(1).Offset(4)
		sql, _, err = limited.oneRowSQL(mysql.Spec{})
		t.AssertNil(err)
		same, _, err := limited.ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(sql, same)
		t.Assert(sql, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 1 OFFSET 4")

		pageOne := Select(testUser.Id).From(testUser).Page(3, 1)
		sql, _, err = pageOne.oneRowSQL(sqlite.Spec{})
		t.AssertNil(err)
		same, _, err = pageOne.ToSql(sqlite.Spec{})
		t.AssertNil(err)
		t.Assert(sql, same)
		t.Assert(sql, `SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL LIMIT 1 OFFSET 2`)

		widePage := Select(testUser.Id).From(testUser).Page(2, 10)
		_, _, err = widePage.oneRowSQL(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "limit 10"), true)
		unchanged, _, err = widePage.ToSql(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(unchanged, "SELECT `user`.`id` FROM `user` WHERE `user`.`deleted_at` IS NULL LIMIT 10 OFFSET 10")

		plain := Select(testUser.Id).From(testUser)
		sql, args, err := plain.oneRowSQL(mysql.Spec{})
		t.AssertNil(err)
		t.Assert(strings.Contains(sql, "LIMIT 1"), true)
		key, err := plain.cacheKey("row", sql, args)
		t.AssertNil(err)
		plainSQL, plainArgs, err := plain.ToSql(mysql.Spec{})
		t.AssertNil(err)
		plainKey, err := plain.cacheKey("row", plainSQL, plainArgs)
		t.AssertNil(err)
		t.AssertNE(key, plainKey)
		t.Assert(strings.HasPrefix(key, "gooq:query:default:row:"), true)

	})
}

func TestDsl_AggregateDialectCheck(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		b := Select(testUser.Status).From(testUser).GroupRollup(testUser.Status)
		_, _, err := b.countSQL(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "ROLLUP is not supported"), true)
		_, _, err = b.existsSQL(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "ROLLUP is not supported"), true)

		fe := &fakeExecutor{dialect: sqlite.Spec{}}
		b.executor = fe
		_, err = b.countValue(context.Background(), sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "ROLLUP is not supported"), true)
		t.AssertEQ(len(fe.calls), 0)

		broken := Select(testUser.Status).From(testUser).GroupRollup(testUser.Status).GroupCube(testUser.Status)
		_, _, err = broken.countSQL(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "GROUP BY extension is already set"), true)
		_, _, err = broken.existsSQL(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "GROUP BY extension is already set"), true)
	})
}

func TestDsl_NestedGroupExtRejected(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		cases := []struct {
			name  string
			query *SelectBuilder
		}{
			{"union", Select(testUser.Id).From(testUser).Union(Select(testUser.Status).From(testUser).GroupCube(testUser.Status))},
			{"cte", Select(testUser.Id).From(testUser).With("c", Select(testUser.Status).From(testUser).GroupCube(testUser.Status))},
			{"derived", Select(testUser.Id).From(Select(testUser.Status).From(testUser).GroupCube(testUser.Status).As("d"))},
			{"in-expr", Select(testUser.Id).From(testUser).Where(testUser.Id.InExpr(Select(testUser.Status).From(testUser).GroupCube(testUser.Status)))},
		}
		for _, c := range cases {
			sql, _, err := c.query.ToSql(sqlite.Spec{})
			t.AssertNE(err, nil)
			t.Assert(sql, "")
			t.Assert(strings.Contains(err.Error(), "CUBE is not supported by dialect sqlite"), true)
		}
	})
}

func TestDsl_NegativeLimit(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		_, _, err := Select(testUser.Id).From(testUser).Limit(-3).ToSql(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "LIMIT"), true)
		_, _, err = Select(testUser.Id).From(testUser).Limit(-3).oneRowSQL(sqlite.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "LIMIT"), true)
		_, _, err = Select(testUser.Id).From(testUser).Page(1, -5).ToSql(mysql.Spec{})
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "page size"), true)

		sql, _, err := Select(testUser.Id).From(testUser).Limit(0).ToSql(sqlite.Spec{})
		t.AssertNil(err)
		t.Assert(strings.Contains(sql, "LIMIT"), false)
	})
}
