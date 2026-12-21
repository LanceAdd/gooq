[English](dml.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 写操作

## 插入

```go
// 只写入调用过的 setter。SetAge(0) 会写入 0，SetDeletedAtNull 写入 NULL。
dsl.Insert(User).ValuesOf(model.NewUserRecord().SetName("john").SetAge(0))
// INSERT INTO `user` (`name`, `age`) VALUES (?, ?)

// 列值对应 + 多次 Values 批量。
dsl.Insert(User).Columns(User.Name, User.Age).Values("a", 1).Values("b", 2)
// INSERT INTO `user` (`name`, `age`) VALUES (?, ?), (?, ?)

// 多行写入记录。Batch 分批执行并聚合 RowsAffected。各片独立提交，需要原子性时由调用方包在 db.Transaction 里。
dsl.Insert(User).ValuesOf(
    model.NewUserRecord().SetName("a"),
    model.NewUserRecord().SetName("b"),
).Batch(100).Exec(ctx)

// 各行设置的列不同时，Exec 按列集合拆成多条 INSERT。
// 没写的列留给表默认值。这种形状 ToSql 会报错，改走 Exec。
// Batch 在每个列集合内部再切分，不会用 NULL 填没写的列。

// INSERT ... SELECT。
dsl.InsertFrom(User, dsl.Select(User.Name).From(User).Where(User.Age.Gt(18)))
// INSERT INTO `user` (`name`) SELECT `user`.`name` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL
```

## 更新

```go
// 链式 Set。
dsl.Update(User).Set(User.Name, "x").Set(User.Age, 20).Where(User.Id.Eq(1))
// UPDATE `user` SET `name` = ?, `age` = ? WHERE (`user`.`id` = ?)

// map 全量更新。
dsl.Update(User).Data(map[string]any{"age": 1, "name": "x"})
// UPDATE `user` SET `age` = ?, `name` = ?

// 表达式值渲染为 SQL 片段（字段算术、Raw 等）。
dsl.Update(User).Set(User.Age, User.Age.Add(1)).Where(User.Id.Eq(1))
// UPDATE `user` SET `age` = (`user`.`age` + ?) WHERE (`user`.`id` = ?)

// 一行记录变成 SET。多行按主键分别更新，RowsAffected 聚合。
dsl.Update(User).ValuesOf(model.NewUserRecord().SetName("x").SetAge(0)).Where(User.Id.Eq(1))
dsl.Update(User).ValuesOf(
    model.NewUserRecord().SetId(1).SetName("a"),
    model.NewUserRecord().SetId(2).SetName("b"),
).Exec(ctx)
// UPDATE `user` SET `name` = ? WHERE `id` = ?  ×2

// 多表更新（MySQL JOIN / PostgreSQL、SQLite、达梦 FROM）。
u := User.As("u"); r := Role.As("r")
dsl.Update(u).Set(u.Status, "vip").InnerJoin(r).On(r.Id.EqExpr(u.Id)).ToSql(mysql.Spec{})
// UPDATE `user` AS `u` INNER JOIN `role` AS `r` ON `r`.`id` = `u`.`id` SET `status` = ?
dsl.Update(u).Set(u.Status, "vip").InnerJoin(r).On(r.Id.EqExpr(u.Id)).ToSql(pgsql.Spec{})
// UPDATE "user" AS "u" SET "status" = $1 FROM "role" AS "r" WHERE "r"."id" = "u"."id"
// 连接里只要有 LEFT / RIGHT / FULL，PostgreSQL、GaussDB、SQLite、达梦都在渲染期返回错误。
// MySQL 保留外连接，写在 SET 前面。
```

`UPDATE` 不会自动加软删条件（JOIN 表也不会）。需要跳过已删除行时，显式加 `Where(User.DeletedAt.IsNull())`。

## 删除

```go
// 软删表：DELETE 自动转 UPDATE deleted_at。
dsl.Delete(User).Where(User.Id.Eq(1))
// UPDATE `user` SET `deleted_at` = ? WHERE (`user`.`id` = ?)

// Unscoped()：真删除。
dsl.Delete(User).Unscoped().Where(User.Id.Eq(1))
// DELETE FROM `user` WHERE (`user`.`id` = ?)

// 非软删表直接 DELETE。
dsl.Delete(UserRole).Where(UserRole.Id.Eq(1))
// DELETE FROM `user_role` WHERE (`user_role`.`id` = ?)

// 按主键批量删除。ValuesOf 不用于 Delete。
dsl.Delete(User).Where(User.Id.In(1, 2)).Exec(ctx)
```

## Upsert 与 Returning

```go
// MySQL：DoUpdate 写入传入的值。不需要 OnConflictKey。
dsl.Insert(User).Columns(User.Name, User.Age).Values("a", 1).
    OnConflictKey(User.Id).DoUpdate(User.Name, "x").ToSql(mysql.Spec{})
// INSERT INTO `user` (`name`, `age`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `name` = ?

// 写回本次插入的值：MySQL 为 VALUES(col)，PostgreSQL / SQLite 为 EXCLUDED.col。
dsl.Insert(User).Columns(User.Name, User.Age).Values("a", 1).
    DoUpdate(User.Name, gooq.Excluded(User.Name)).ToSql(mysql.Spec{})
// INSERT INTO `user` (`name`, `age`) VALUES (?, ?) ON DUPLICATE KEY UPDATE `name` = VALUES(`name`)

// MySQL：INSERT IGNORE。
dsl.Insert(User).Columns(User.Name).Values("a").DoNothing().ToSql(mysql.Spec{})
// INSERT IGNORE INTO `user` (`name`) VALUES (?)

// PG：ON CONFLICT。
dsl.Insert(User).Columns(User.Name, User.Age).Values("a", 1).
    OnConflictKey(User.Id).DoUpdate(User.Name, "x").ToSql(pgsql.Spec{})
// INSERT INTO "user" ("name", "age") VALUES ($1, $2) ON CONFLICT ("id") DO UPDATE SET "name" = $3
dsl.Insert(User).Columns(User.Name).Values("a").
    OnConflictKey(User.Id).DoNothing().ToSql(pgsql.Spec{})
// INSERT INTO "user" ("name") VALUES ($1) ON CONFLICT ("id") DO NOTHING

// Returning：PostgreSQL、GaussDB、SQLite 支持；MySQL 和达梦渲染报错。
dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).
    Returning(User.Id).ToSql(pgsql.Spec{})
// UPDATE "user" SET "status" = $1 WHERE "user"."id" = $2 RETURNING "user"."id"
```
