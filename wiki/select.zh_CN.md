[English](select.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 查询

## 基础

```go
// 全列 / 差集 / 别名 / 去重
dsl.Select(User.AllFields()).From(User)                                     // SELECT `user`.`id`, `user`.`name`, ...
dsl.Select(User.Id).From(User).FieldsEx(User.CreatedAt, User.DeletedAt)     // 差集：其余列
dsl.Select(User.Name.As("nickname")).From(User)                             // SELECT `user`.`name` AS `nickname`
dsl.Select(User.Id).From(User).Distinct()                                   // SELECT DISTINCT ...

// 分页
dsl.Select(User.Id).From(User).Limit(10)              // ... LIMIT 10
dsl.Select(User.Id).From(User).Offset(20).Limit(10)   // ... LIMIT 10 OFFSET 20
dsl.Select(User.Id).From(User).Offset(20)             // MySQL: LIMIT 18446744073709551615 OFFSET 20；PG: OFFSET 20；SQLite: LIMIT -1 OFFSET 20
dsl.Select(User.Id).From(User).Page(2, 10)            // ... LIMIT 10 OFFSET 10（页码从 1 起）

// 排序：方向属于表达式本身（Field.Asc()/Desc()、gooq.OrderAscExpr/DescExpr）
dsl.Select(User.Id).From(User).Order(User.Age.Desc(), User.Id.Asc()).ToSql(pgsql.Spec{})
// SELECT "user"."id" FROM "user" WHERE "user"."deleted_at" IS NULL ORDER BY "user"."age" DESC, "user"."id" ASC
dsl.Select(User.Id).From(User).OrderDesc(mysql.Count(User.Id))       // 糖：逐条包装 DESC
// 表达式/片段排序 —— Order 原样渲染（NULLS 等语法用 Raw 表达）
dsl.Select(User.Id).From(User).OrderDesc(gooq.Raw("ABS(`user`.`age`)"))
// ... ORDER BY ABS(`user`.`age`) DESC
dsl.Select(User.Id).From(User).Order(gooq.Raw("`user`.`age` DESC NULLS LAST"))
// ... ORDER BY `user`.`age` DESC NULLS LAST
```

## 条件

```go
// 字段操作符：值类型 T 编译期强约束。
User.Age.Gt(18)                       // `user`.`age` > ?
User.Age.Between(18, 60)              // `user`.`age` BETWEEN ? AND ?
User.Status.In("vip", "admin")        // `user`.`status` IN (?, ?)
User.Name.Like("j%")                  // `user`.`name` LIKE ?
User.DeletedAt.IsNull()               // `user`.`deleted_at` IS NULL

// 表达式操作数（列比较、子查询、Raw）走 EqExpr 系列。
OrderItem.UserId.EqExpr(User.Id)      // `order_item`.`user_id` = `user`.`id`
User.Id.InExpr(subquery)              // `user`.`id` IN (SELECT ...)

// 比较结果是 Condition，可继续 And / Or / Not。链左结合。
User.Age.Gt(11).Or(User.Age.Lt(-1))
// (`user`.`age` > ? OR `user`.`age` < ?)
User.Age.Gt(11).Or(User.Age.Lt(-1).And(User.Status.Eq("vip")))
// (`user`.`age` > ? OR (`user`.`age` < ? AND `user`.`status` = ?))
User.Status.Eq("banned").Not()
// (NOT `user`.`status` = ?)

// 多个 Where 用 AND 连接。字段之间的 OR / AND 用链式写法。
dsl.Select(User.Id).From(User).
    Where(User.Age.Gt(11).Or(User.Age.Lt(-1))).
    Where(User.Status.Eq("vip")).
    ToSql(mysql.Spec{})
// ... WHERE (`user`.`age` > ? OR `user`.`age` < ?) AND `user`.`status` = ? AND `user`.`deleted_at` IS NULL
// args: []any{11, -1, "vip"}

dsl.Select(User.Id).From(User).
    Where(User.Age.Lt(18).Or(User.Status.Eq("vip"))).
    Where(User.Name.Like("j%")).
    ToSql(mysql.Spec{})
// ... WHERE (`user`.`age` < ? OR `user`.`status` = ?) AND `user`.`name` LIKE ? AND `user`.`deleted_at` IS NULL
// args: []any{18, "vip", "j%"}

// 左边不是 Field[T] 时用 gooq.Gt / Eq 等。Raw 先用 Cond 包成条件。
gooq.Gt(User.Age.Add(1), 11).Or(gooq.Lt(User.Age, 0))
// ((`user`.`age` + ?) > ? OR `user`.`age` < ?)
gooq.Cond(gooq.Raw("a = 1")).Or(User.Age.Lt(-1))
// (a = 1 OR `user`.`age` < ?)

// 动态组装：Clone 复用基准构建器。同一个 builder 不能并发使用，执行前会把执行器写回它。
base := dsl.Select(User.Id).From(User)
q1 := base.Clone().Where(User.Age.Gt(18))
q2 := base.Clone().Where(User.Status.Eq("vip")) // 互不干扰

// Fields 的字符串参数按 Raw 拼进 SQL，不做标识符转义。列对象走字段渲染。
```

`In` 和 `NotIn` 的值列表长度为 0 时不生成条件。`nil`、空切片和不传参数一样，`WHERE` 丢掉这段空条件。库不改成 `(1 = 0)`、`(1 = 1)`，也不报错。要限制行数时，调用方在长度为 0 时不要执行这条语句。

## JOIN

```go
u := User.As("u")
ur := UserRole.As("ur")
r := Role.As("r")

dsl.Select(u.Id, r.Name).From(u).
    InnerJoin(ur).On(ur.UserId.EqExpr(u.Id)).
    InnerJoin(r).On(r.Id.EqExpr(ur.RoleId)).
    Where(r.Name.Eq("admin")).
    ToSql(mysql.Spec{})
// SELECT `u`.`id`, `r`.`name` FROM `user` AS `u` INNER JOIN `user_role` AS `ur` ON (`ur`.`user_id` = `u`.`id`) INNER JOIN `role` AS `r` ON (`r`.`id` = `ur`.`role_id`) WHERE (`r`.`name` = ?) AND `u`.`deleted_at` IS NULL AND `r`.`deleted_at` IS NULL

// 自连接：同一表的两个别名实例。
u1 := User.As("u1")
u2 := User.As("u2")
dsl.Select(u1.Id, u2.Id).From(u1).InnerJoin(u2).On(u1.Id.EqExpr(u2.Id))
// SELECT `u1`.`id`, `u2`.`id` FROM `user` AS `u1` INNER JOIN `user` AS `u2` ON (`u1`.`id` = `u2`.`id`) WHERE `u1`.`deleted_at` IS NULL AND `u2`.`deleted_at` IS NULL

// LATERAL 派生表。SQLite 3.46 不支持 LATERAL，渲染期返回错误。
lt := dsl.Select(pgsql.Count(UserRole.UserId).As("cnt")).
    From(UserRole).Where(UserRole.UserId.EqExpr(u.Id)).As("lt")
dsl.Select(u.Id, lt.Field("cnt")).From(u).LeftJoinLateral(lt).On(gooq.Raw("1 = 1")).ToSql(pgsql.Spec{})
// ... LEFT JOIN LATERAL (SELECT COUNT("user_role"."user_id") AS "cnt" FROM "user_role" WHERE "user_role"."user_id" = "u"."id") AS "lt" ON 1 = 1 ...
```

## 子查询

```go
sub := dsl.Select(Role.Id).From(Role).Where(Role.Name.Eq("admin"))

dsl.Select(User.Id).From(User).Where(User.Id.InExpr(sub))
// ... WHERE (`user`.`id` IN (SELECT `role`.`id` FROM `role` WHERE (`role`.`name` = ?) AND `role`.`deleted_at` IS NULL)) ...

dsl.Select(User.Id).From(User).Where(gooq.Exists(sub))
// ... WHERE EXISTS (SELECT ...) ...
dsl.Select(User.Id).From(User).Where(gooq.NotExists(sub))

// 派生表。
dsl.Select(User.Id).From(
    dsl.Select(User.Id).From(User).Where(User.Age.Gt(18)).As("t"),
)
// SELECT `user`.`id` FROM (SELECT `user`.`id` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL) AS `t`

// 相关子查询：子查询内引用外层别名。
u := User.As("u")
ur := UserRole.As("ur")
dsl.Select(u.Id).From(u).Where(gooq.Exists(
    dsl.Select(ur.UserId).From(ur).Where(ur.UserId.EqExpr(u.Id)),
))
// ... WHERE (EXISTS (SELECT `ur`.`user_id` FROM `user_role` AS `ur` WHERE (`ur`.`user_id` = `u`.`id`))) ...
```

## 分组聚合

```go
dsl.Select(User.Status, mysql.Count(User.Id)).
    From(User).
    Group(User.Status).
    Having(gooq.Gt(mysql.Count(User.Id), 2)).
    ToSql(mysql.Spec{})
// SELECT `user`.`status`, COUNT(`user`.`id`) FROM `user` WHERE `user`.`deleted_at` IS NULL GROUP BY `user`.`status` HAVING COUNT(`user`.`id`) > ?
// args: []any{2}

// 分组扩展（方言感知：Rollup 支持 MySQL/PG，Cube/GroupingSets 仅 PG，MySQL 渲染报错）。
dsl.Select(User.Status).From(User).GroupRollup(User.Status).ToSql(mysql.Spec{})
// ... GROUP BY `user`.`status` WITH ROLLUP
dsl.Select(User.Status).From(User).GroupCube(User.Status).ToSql(pgsql.Spec{})
// ... GROUP BY CUBE("user"."status")
```

## 集合操作与 CTE

```go
dsl.Select(User.Id).From(User).Where(User.Age.Eq(1)).
    UnionAll(dsl.Select(User.Id).From(User).Where(User.Age.Eq(2)))
// ... UNION ALL ...
// 集合操作之后的 ORDER BY 只能写结果列名。带表名的列在 MySQL、TiDB、OceanBase 上报 1250，PostgreSQL 家族同样拒绝。
// dsl.Select(User.Id).From(User).UnionAll(...).Order(gooq.Raw("id"))

dsl.Select(User.Id).From(User).
    Intersect(dsl.Select(User.Id).From(User)).
    Except(dsl.Select(User.Id).From(User))
// ... INTERSECT ... EXCEPT ...

// CTE / 递归 CTE。
dsl.With("adults", dsl.Select(User.Id).From(User).Where(User.Age.Gt(18))).
    Fields(dsl.Cte("adults").Field("id")).From(dsl.Cte("adults")).ToSql(pgsql.Spec{})
// WITH adults AS (SELECT "user"."id" FROM "user" WHERE "user"."age" > $1 AND "user"."deleted_at" IS NULL) SELECT "adults"."id" FROM "adults"

dsl.WithRecursive("t", dsl.Select(User.Id).From(User).Where(User.Id.Eq(1)))
// WITH RECURSIVE t AS (...)
```

## 表达式与函数

```go
// 函数来自目标数据库的方言包（这里是 mysql）。
mysql.Concat(User.Name, gooq.Str(","), User.Status)   // CONCAT(`user`.`name`, ',', `user`.`status`)
mysql.Coalesce(User.Name, gooq.Str("unknown"))        // COALESCE(`user`.`name`, 'unknown')
mysql.Substring(User.Name, 1, 3)                      // SUBSTRING(`user`.`name`, ?, ?)
mysql.DateDiff(User.CreatedAt, mysql.Now())        // DATEDIFF(`user`.`created_at`, NOW())
mysql.CountDistinct(User.Status)                      // COUNT(DISTINCT `user`.`status`)

// 日期格式化：每个方言包导出本库函数和对应的格式语法。
dsl.Select(mysql.DateFormat(User.CreatedAt, "%Y-%m-%d")).From(User).ToSql(mysql.Spec{})
// SELECT DATE_FORMAT(`user`.`created_at`, '%Y-%m-%d') FROM ...
dsl.Select(pgsql.ToChar(User.CreatedAt, "YYYY-MM-DD")).From(User).ToSql(pgsql.Spec{})
// SELECT TO_CHAR("user"."created_at", 'YYYY-MM-DD') FROM ...
dsl.Select(sqlite.Strftime("%Y-%m-%d", User.CreatedAt)).From(User).ToSql(sqlite.Spec{})
// SELECT strftime('%Y-%m-%d', "user"."created_at") FROM ...

// 字符串聚合使用本库函数名：mysql.GroupConcat / pgsql.StringAgg / dm.ListAgg / sqlite.GroupConcat。
mysql.GroupConcat(mysql.GroupConcatOptions{
    Field: User.Name, Separator: "-", OrderBy: []gooq.Expression{User.Name.Asc()},
}).ToSql(...)  // GROUP_CONCAT(`user`.`name` ORDER BY `user`.`name` ASC SEPARATOR '-')

// 窗口函数。
mysql.Rank().Over([]gooq.Expression{User.Status}, []gooq.Expression{User.Age.Desc()}).As("r")
// RANK() OVER (PARTITION BY `user`.`status` ORDER BY `user`.`age` DESC) AS `r`
mysql.RowNumber().Over(nil, []gooq.Expression{User.Id.Asc()})
// ROW_NUMBER() OVER (ORDER BY `user`.`id` ASC)
mysql.Sum(User.Age).OverFrame(
    []gooq.Expression{User.Status},
    []gooq.Expression{User.Id.Asc()},
    gooq.RowsFrame("UNBOUNDED PRECEDING", "CURRENT ROW"),
)
// SUM(`user`.`age`) OVER (PARTITION BY `user`.`status` ORDER BY `user`.`id` ASC ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)

// CASE 条件表达式。
gooq.Case().When(User.Age.Gt(60)).Then(gooq.Str("old")).
    When(User.Age.Gt(18)).Then(gooq.Str("adult")).
    Else(gooq.Str("young")).End().As("bucket")
// CASE WHEN `user`.`age` > ? THEN 'old' WHEN `user`.`age` > ? THEN 'adult' ELSE 'young' END AS `bucket`

// 算术与类型转换。
User.Age.Mul(2)                                 // (`user`.`age` * ?)
gooq.Add(User.Age, gooq.Mul(2, User.Age))       // (`user`.`age` + (? * `user`.`age`))
gooq.Negate(User.Age)                           // (-`user`.`age`)
User.Age.Cast(gooq.LocalTypeString)             // CAST(`user`.`age` AS CHAR)（PG: TEXT / SQLite: TEXT）

// Raw：结构化 SQL，参数绑定。占位符不会被改写。
// MySQL / SQLite 写 ?。PostgreSQL 保持原文，需要自己写 $n。
gooq.Raw("JSON_EXTRACT(data, ?)", "$.name")
dsl.Select(User.Id).From(User).Where(gooq.Raw("age > ?", 18))

// 自定义函数：写成可复用的构造函数，由 RenderWith 提供 SQL。
func jsonExtract(field gooq.Expression, path string) *gooq.FuncExpr {
    return gooq.NewFunc(field, gooq.Str(path)).
        RenderWith(func(_ *gooq.RenderContext, argsSQL []string) string {
            return "JSON_EXTRACT(" + argsSQL[0] + ", " + argsSQL[1] + ")"
        })
}

dsl.Select(jsonExtract(User.Name, "$.key")).From(User)
// SELECT JSON_EXTRACT(`user`.`name`, '$.key') FROM ...

// 跨方言渲染同样写在构造函数里（实例级，无全局注册表）；未挂 RenderWith 的 FuncExpr 渲染失败。
func concatPipe(a, b gooq.Expression) *gooq.FuncExpr {
    return gooq.NewFunc(a, b).
        RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
            if rc.Dialect() == pgsql.Dialect {
                return "(" + argsSQL[0] + " || " + argsSQL[1] + ")"
            }
            return "CONCAT(" + argsSQL[0] + ", " + argsSQL[1] + ")"
        })
}

dsl.Select(concatPipe(User.Name, gooq.Str("-x"))).From(User)
// 自定义表达式节点实现 gooq.Expression。Render 只返回 SQL，参数经 rc.AddArg 累积。
```

## 行锁

```go
dsl.Select(User.Id).From(User).LockForUpdate().ToSql(mysql.Spec{})   // ... FOR UPDATE
dsl.Select(User.Id).From(User).LockInShareMode().ToSql(mysql.Spec{}) // ... LOCK IN SHARE MODE
dsl.Select(User.Id).From(User).LockInShareMode().ToSql(pgsql.Spec{}) // ... FOR SHARE
dsl.Select(User.Id).From(User).LockForUpdate().ToSql(sqlite.Spec{})  // SQLite 忽略
dsl.Select(User.Id).From(User).LockForUpdate().SkipLocked().ToSql(mysql.Spec{})
// ... FOR UPDATE SKIP LOCKED
dsl.Select(User.Id).From(User).LockForUpdate().NoWait().ToSql(pgsql.Spec{})
// ... FOR UPDATE NOWAIT
```

`SkipLocked()` 和 `NoWait()` 必须跟在 `LockForUpdate()` 或 `LockInShareMode()` 后面。后调用的等待策略覆盖先调用的。MySQL 家族、PostgreSQL 和 GaussDB 会写出子句。SQLite 和达梦在 `ToSql` 失败，不会把子句丢掉后继续执行。
