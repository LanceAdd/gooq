[English](README.md) | 简体中文

# gooq

`gooq` 是面向 [GoFrame](https://goframe.org) 的类型安全 SQL 查询 DSL，灵感来自 [jOOQ](https://www.jooq.org/)。

- **类型安全** — `Field[T]` 在编译期携带列类型，`User.Age.Gt(18)` 编译通过，`User.Age.Gt("x")` 直接报错。
- **离线渲染** — `ToSql(dialect)` 在任何环境产出 SQL + 参数，不连库；执行可用标准库或 `gooq/db`。
- **方言感知** — MySQL / MariaDB / TiDB / OceanBase / PostgreSQL / GaussDB / 达梦 / SQLite 各有独立 `dialect/<db>` 包实现 `DialectSpec`；把它导出的 `Spec` 值（如 `mysql.Spec{}`）传给 `ToSql` 或驱动即可。新方言实现 `DialectSpec` 后同样直接传入。连接驱动通过 `db.Register` 单独注册。
- **运行时零猜测** — 软删除自动条件、全列派生来自生成期静态化的 `TableMeta`。INSERT 和 UPDATE 只写被设置过的列。
- **分层子包** — `gooq`（核心：字段/表/表达式语言/渲染契约）、`gooq/db`（连接、事务、扫描）、`gooq/dsl`（查询与 DML 构建器）、`gooq/dialect/<db>`（每库一包：方言规格与函数）；生成代码只依赖 `gooq`。

下文所有示例的渲染输出均来自测试断言，可直接运行验证。

## 目录

- [功能](#功能)
- [快速开始](#快速开始)
- [查询](#查询)
  - [基础](#基础)
  - [条件](#条件)
  - [JOIN](#join)
  - [子查询](#子查询)
  - [分组聚合](#分组聚合)
  - [集合操作与 CTE](#集合操作与-cte)
  - [表达式与函数](#表达式与函数)
  - [行锁](#行锁)
- [写操作](#写操作)
  - [插入](#插入)
  - [更新](#更新)
  - [删除](#删除)
  - [Upsert 与 Returning](#upsert-与-returning)
- [执行](#执行)
- [配置与连接](#配置与连接)
- [事务](#事务)
- [缓存](#缓存)
- [方言](#方言)
  - [自定义方言](#自定义方言)
  - [驱动](#驱动)
  - [方言说明](#方言说明)
- [多租户](#多租户)
  - [配置](#配置)
  - [取值](#取值)
  - [作用域](#作用域)
  - [租户表连接](#租户表连接)
  - [写入](#写入)
  - [租户缓存](#租户缓存)
  - [软删除](#软删除)
- [分片](#分片)
  - [分组](#分组)
  - [规则与 ShardBy](#规则与-shardby)
  - [物理表与生成](#物理表与生成)
  - [分片缓存](#分片缓存)
  - [约定](#约定)
  - [创建分片表](#创建分片表)
- [gooq-gen（代码生成工具）](#gooq-gen代码生成工具)
- [测试](#测试)

## 功能

**查询构建**
- 离线渲染：`ToSql(dialect)` 不连库产出 SQL 和参数；执行是独立一层。
- 类型化字段与条件：`Field[T]` 运算符、`IN` / `BETWEEN` / `LIKE` / `IS NULL`、表达式比较、`AND` / `OR` / `NOT` 链、`EXISTS`。
- SELECT：JOIN（含 LATERAL）、自连接、派生表、相关子查询、CTE / 递归 CTE、`UNION` / `INTERSECT` / `EXCEPT`。
- 分组与排序：`ROLLUP` / `CUBE` / `GROUPING SETS`、`HAVING`、`DISTINCT`、按表达式排序、`LIMIT` / `OFFSET` / `Page`。
- 行锁：`FOR UPDATE`、共享锁、`SKIP LOCKED`、`NOWAIT`（方言支持时）。
- 表达式：算术、`CASE`、`CAST`、带参数的 `Raw`、自定义 `Expression` 节点。
- 函数（`dialect/<db>`）：字符串、数学、日期、聚合、窗口、`FILTER`、`GROUP_CONCAT`、`DATE_FORMAT`。每个数据库包导出该方言的全套函数（如 `mysql.Count`、`pgsql.DateFormat`）；SQLite 不提供 `Median`。

**DML**
- INSERT：位置值、生成记录、分批提交、`INSERT ... SELECT`。
- Upsert：`ON DUPLICATE KEY`、`ON CONFLICT`、`MERGE`、`DoNothing`、`Excluded`。
- UPDATE：链式 `Set`、map `Data`、生成记录、表达式值、多表 JOIN。
- DELETE：软删改写、`Unscoped()` 硬删、按主键批量删除。
- 支持的方言可用 `RETURNING`；不支持的组合在产出 SQL 前报错。

**执行与数据库**
- 读取：`Rows`、`Structs`、`Row`、`Value`、`Column`、`Count`、`Exists`、带计数的分页读取。
- 配置组、主从路由与权重、`DB(name)`、`Master()`、`Slave()`、`Schema()`。
- 事务：ctx 传播、嵌套保存点、七种传播行为、显式 `Tx(tx)`。
- 调试 SQL 日志、dry run、预编译语句、OpenTelemetry span。
- 结果映射：有序 `Result`、按列名索引的 `Record`、类型化单元格（`db.Get` / `db.Value` / `db.Assign`）、`orm` 标签、`sql.Scanner` / `time.Time` 单元格。

**内置策略**
- 软删除：来自 `TableMeta` 的自动条件、JOIN 感知、删除自动改写。
- 行级多租户：自动条件、ctx 或语句级值、作用域内 `UnTenant()`、写入与冲突目标检查。
- 分片：注入 `ShardingRule`、表级或查询级 `ShardBy`、`Physical()`、作用域隔离、缺分片值报错、`CreateTableLike` 动态建分片。
- 缓存：单查询缓存和分页计数缓存、可插拔适配器与编码、按配置组区分 key。
- 校验：构建期错误、方言能力检查、不支持的功能在执行前失败。

**方言与工具**
- 内置 MySQL、MariaDB、TiDB、OceanBase、PostgreSQL、GaussDB、达梦、SQLite 八种方言，分别在各 `dialect/<db>` 包中；支持自定义 `DialectSpec` 和可选能力接口。
- 内置对应驱动且各自返回同方言包的 `Spec`，空导入驱动同时提供连接与方言；支持自定义 `db.Driver` 注册。
- `gooq-gen`：类型化 table/model、自定义模板、分片分组、租户列、`tables init/check/diff`、动态分片忽略规则。

## 快速开始

需要 Go 1.24 或更高版本。先添加模块：

```bash
go get github.com/lanceadd/gooq@latest
```

### 1. 生成表对象

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest
gooq-gen init                                       # 可选：初始化 hack/gooq.yaml + 模板
gooq-gen -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
```

一次生成所有表的 gooq 类型化表对象（`table/`）和 `model/`；存在 `hack/gooq.tables.yaml` 时，只生成其中列出的分组。每张逻辑表生成 `table/user.table.go`（类型和辅助方法）、`table/user.meta.go`（`TableMeta`）、`model/user.model.go`（`UserModel`）和 `model/user.record.go`（`UserRecord`）。分片表还会生成 `table/user.sharding.go`；存在分片组时生成 `table/gooq_sharding.go`。`gooq-gen` 也可不传命令行参数，改为从 `hack/gooq.yaml` 的 `gooq.gen` 节点读取配置。详细配置、分片分组和租户设置见下面的 gooq-gen 章节。

### 2. 手写表对象

下面是手写示例。生成产物会把类型和元数据拆到 `table/user.table.go` 和 `table/user.meta.go`，完整布局见 [gooq-gen](#gooq-gen代码生成工具)。

```go
type UserTable struct {
    *gooq.TableBase
    Id        gooq.Field[int64]
    Name      gooq.Field[string]
    Age       gooq.Field[int]
    Status    gooq.Field[string]
    CreatedAt gooq.Field[time.Time]
    DeletedAt gooq.Field[time.Time] // 标记为软删列
}

var UserMeta = &gooq.TableMeta{
    TableName: "user",
    Fields: []gooq.FieldMeta{
        {ColumnName: "id", LocalType: gooq.LocalTypeInt64, Primary: true, AutoIncrement: true},
        {ColumnName: "name", LocalType: gooq.LocalTypeString},
        {ColumnName: "age", LocalType: gooq.LocalTypeInt},
        {ColumnName: "status", LocalType: gooq.LocalTypeString},
        {ColumnName: "created_at", LocalType: gooq.LocalTypeDatetime},
        {ColumnName: "deleted_at", LocalType: gooq.LocalTypeDatetime, SoftDelete: true},
    },
}

// 构造函数模式：字段经 NewFieldAt 绑定实例，As/Clone 一行重建。
func newUserTable(alias ...string) *UserTable {
    t := &UserTable{TableBase: gooq.NewTableBase(UserMeta)}
    if len(alias) > 0 {
        t.TableBase = t.TableBase.As(alias[0])
    }
    t.Id = gooq.NewFieldAt[int64](t.TableBase, "id")
    t.Name = gooq.NewFieldAt[string](t.TableBase, "name")
    t.Age = gooq.NewFieldAt[int](t.TableBase, "age")
    t.Status = gooq.NewFieldAt[string](t.TableBase, "status")
    t.CreatedAt = gooq.NewFieldAt[time.Time](t.TableBase, "created_at")
    t.DeletedAt = gooq.NewFieldAt[time.Time](t.TableBase, "deleted_at")
    return t
}

var User = newUserTable() // 包级表对象

func (t *UserTable) As(alias string) *UserTable    { return newUserTable(alias) } // JOIN / 自连接
func (t *UserTable) Clone() *UserTable             { return newUserTable() }
```

### 3. 第一个查询

```go
import (
    "github.com/lanceadd/gooq"               // 核心：Field/Table/Expression
    "github.com/lanceadd/gooq/dialect/mysql" // 方言：SQL 渲染与函数
    "github.com/lanceadd/gooq/dsl"           // 构建器：Select/Insert/Update/Delete
)

sql, args, err := dsl.Select(User.Id, User.Name).
    From(User).
    Where(User.Age.Gt(18)).
    Order(User.Id.Desc()).
    Limit(10).
    ToSql(mysql.Spec{})
// sql:  SELECT `user`.`id`, `user`.`name` FROM `user` WHERE (`user`.`age` > ?) AND `user`.`deleted_at` IS NULL ORDER BY `user`.`id` DESC LIMIT 10
// args: []any{18}
```

`deleted_at IS NULL` 自动出现——软删条件来自 `TableMeta`，无需手动过滤。`ToSql` 必须传方言实现（`mysql.Spec{}`），不传直接报错。

### 4. 执行

```go
import (
    "github.com/lanceadd/gooq/db"
    _ "github.com/lanceadd/gooq/drivers/mysql" // 自带 dialect/mysql；pgsql、sqlite 分别是 drivers/pgsql、drivers/sqlite
)

err := db.SetConfig(db.DefaultGroupName, db.Config{
    Link: "mysql:root:pass@tcp(127.0.0.1:3306)/app",
})

var users []model.UserModel
rows, err := dsl.Select(User.AllFields()).From(User).
    Where(User.Age.Gt(18)).
    Rows(ctx)
err = rows.Structs(&users)
```

## 查询

### 基础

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

### 条件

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

### JOIN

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

### 子查询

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

### 分组聚合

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

### 集合操作与 CTE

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

### 表达式与函数

```go
// 函数来自目标数据库的方言包（这里是 mysql）。
mysql.Concat(User.Name, gooq.Str(","), User.Status)   // CONCAT(`user`.`name`, ',', `user`.`status`)
mysql.Coalesce(User.Name, gooq.Str("unknown"))        // COALESCE(`user`.`name`, 'unknown')
mysql.Substring(User.Name, 1, 3)                      // SUBSTRING(`user`.`name`, ?, ?)
mysql.DateDiff(User.CreatedAt, mysql.Now())        // DATEDIFF(`user`.`created_at`, NOW())
mysql.CountDistinct(User.Status)                      // COUNT(DISTINCT `user`.`status`)

// 日期格式化：每个方言包各自导出 DateFormat。
dsl.Select(mysql.DateFormat(User.CreatedAt, "%Y-%m-%d")).From(User).ToSql(mysql.Spec{})
// SELECT DATE_FORMAT(`user`.`created_at`, '%Y-%m-%d') FROM ...
dsl.Select(pgsql.DateFormat(User.CreatedAt, "%Y-%m-%d")).From(User).ToSql(pgsql.Spec{})
// SELECT TO_CHAR("user"."created_at", 'YYYY-MM-DD') FROM ...
dsl.Select(sqlite.DateFormat(User.CreatedAt, "%Y-%m-%d")).From(User).ToSql(sqlite.Spec{})
// SELECT strftime('%Y-%m-%d', "user"."created_at") FROM ...

// 字符串聚合（MySQL GROUP_CONCAT / PG STRING_AGG / SQLite GROUP_CONCAT），按方言包导出。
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

// 自定义或通用函数：gooq.NewFunc 按 NAME(args...) 原样渲染。
dsl.Select(gooq.NewFunc("JSON_EXTRACT", User.Name, gooq.Str("$.key"))).From(User)
// SELECT JSON_EXTRACT(`user`.`name`, '$.key') FROM ...

// 任意 FuncExpr 可挂方言渲染策略（实例级，无全局注册表）：
concatPipe := gooq.NewFunc("CONCAT", User.Name, gooq.Str("-x")).
    RenderWith(func(rc *gooq.RenderContext, argsSQL []string) string {
        if rc.Dialect() == pgsql.Dialect {
            return "(" + argsSQL[0] + " || " + argsSQL[1] + ")"
        }
        return "CONCAT(" + argsSQL[0] + ", " + argsSQL[1] + ")"
    })
// 自定义表达式节点实现 gooq.Expression。Render 只返回 SQL，参数经 rc.AddArg 累积。
```

### 行锁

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

## 写操作

### 插入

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

### 更新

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

### 删除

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

### Upsert 与 Returning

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

## 执行

```go
// 查询填进结构体切片。不写 DB 时走默认组。
var users []model.UserModel
rows, err := dsl.Select(User.AllFields()).From(User).
    Where(User.Age.Gt(18)).Order(User.Id.Desc()).Limit(10).
    Rows(ctx)
err = rows.Structs(&users)

var count int64
err = dsl.Select(mysql.Count(User.Id)).From(User).Value(ctx, &count)

// 单列。time.Time 和 sql.Null* 是单元格，用 Value 或 Column。
// 一行结构体用 Row 再 db.Record.Struct。
var created time.Time
err = dsl.Select(User.CreatedAt).From(User).Where(User.Id.Eq(1)).Value(ctx, &created)
var names []string
err = dsl.Select(User.Name).From(User).Column(ctx, &names)

// 写操作。
_, err = dsl.Insert(User).ValuesOf(model.NewUserRecord().SetName("john")).Exec(ctx)
_, err = dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).Exec(ctx)

// Count 统计去掉分页和排序后的结果行数。DISTINCT、分组或集合操作套子查询再 COUNT(*)。
// Exists 判断这批行是否至少有一行：选择列表换成 1，同样去掉分页和排序。
// 达梦是 SELECT COUNT(*) FROM (SELECT 1 ...) WHERE ROWNUM = 1，其他方言是 SELECT EXISTS (SELECT 1 ...)。
// Value 和 Column 要求恰好一列，RETURNING 也一样。Row 和 Value 在没有 Limit 时补 LIMIT 1；Limit 大于 1 时返回错误。
total, err := dsl.SelectFrom(User).Where(User.Status.Eq("vip")).Count(ctx)
exists, err := dsl.Select(User.Id).From(User).Where(User.Account.Eq("x")).Exists(ctx)

// 行级类型化读取：类型 T 在编译期被消费。
row, err := dsl.Select(User.Id, User.Name, User.Age).From(User).
    Where(User.Name.Eq("john")).Row(ctx)
id := db.Get(row, User.Id)      // int64
name := db.Get(row, User.Name)  // string
```

执行时绑定 `DB(name)` 或默认配置组，并加入 ctx 里的事务。见 [配置与连接](#配置与连接) 和 [事务](#事务)。

## 配置与连接

`DB("orders")` 使用该配置组。不写 `DB` 时走默认组。`LoadConfig` 通过 gcfg 读取 `gooq.database`、`gooq.defaultGroup` 和 `gooq.logger`。运行时只读取名为 `gooq` 的配置文件，例如 `gooq.yaml`，不读取 `config.yaml`。

`database` 是配置组列表：`name` 是组名，`endpoints` 是这一组的主从节点。只有一组时可以不写 `name`，加载后记成 `default`。多于一组时每组都要写 `name`。`defaultGroup` 选择不写组名时使用的组，必须是本次文件里的组名；不写时是 `default`。

组内有从库时读走从库，写和 `BEGIN` 走主库。`Master()` / `Slave()` 强制指定。`SetDebug` 打印 SQL，`SetDryRun` 跳过执行，`Prepare` 预处理语句，`Schema` 切换 MySQL 库名或 PostgreSQL search_path。

`SetSQLFormat` 选择 debug 日志里的参数展示方式。`args` 是默认值：SQL 原样输出，下面按编号列参数。`inline` 把参数写回 SQL。inline 只用于阅读：不保证可以直接执行，参数值会写进日志，字符串字面量或原始 SQL 里的占位符不会被识别。需要可执行的 SQL 用 `ToSql`。配置文件里对应 `gooq.logger.sqlFormat`。

```yaml
gooq:
  logger:
    sqlFormat: inline
```

```yaml
gooq:
  defaultGroup: orders
  database:
    - name: default
      endpoints:
        - link: "pgsql:postgres:postgres@tcp(127.0.0.1:5432)/test"
          role: master
          debug: true
    - name: orders
      endpoints:
        - link: "pgsql:postgres:postgres@tcp(127.0.0.1:5432)/orders"
          role: master
        - link: "pgsql:postgres:postgres@tcp(127.0.0.1:5433)/orders"
          role: slave
```

## 事务

`Transaction` 把事务放进 ctx，回调里的查询会自动加入：

```go
database, err := db.Instance()
err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
    _, err = dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).Exec(ctx)
    return err
})
```

事务从 ctx 读取，只加入开启它的连接池。别的已注册组、另一次 `Open`、以及 `Schema` 另开的池都不使用该事务，也不因此失败。共用池的 `Master`、`Slave`、`WithRoute` 和会话语句为空的 `Schema` 仍加入。

多个请求可以共用同一个 DB，事务在各自的 ctx 里。不要把带事务的 ctx 或 `Tx` 交给另一个请求，也不要让同一个 `Tx` 并发执行。`dsl Tx(tx)` 让这一条语句走传入的连接；不调用时仍从 ctx 加入。

## 缓存

```go
// 全局注入缓存适配器（如 gredis 实现）。
dsl.SetCacheAdapter(redisAdapter)
dsl.SetHashCacheAdapter(redisHashAdapter)
// 缓存值默认是 JSON。SetCacheCodec 换成别的实现，整个进程共用。
// Row 和 Rows 命中后的数字、时间类型由这个实现决定。JSON 下整数是 json.Number，时间是 RFC3339 字符串。
dsl.SetCacheCodec(codec)

// 单查询缓存：Value、Column、Row、Rows、Count、Exists 走缓存。
// Cache() 无参或零值 option 不开启；自定义 Name 固定 key（便于手动失效）。
// 参数 key 带类型名，int64(1) 与 "1" 不会共用一把 key。
// 自动生成的 key 含实际执行的配置组名。省略 DB() 时用当前默认组。自定义 Name 不加组名。
rows, err := dsl.Select(User.AllFields()).From(User).
    Cache(dsl.CacheOption{Duration: time.Minute}).
    Rows(ctx)

// 复合查询：count 先行、rows 后查，count=0 短路不查 rows。
rows, total, err := dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    Page(1, 10).RowsAndCount(ctx)

// PageCache 把带总数的分页缓存成一条 hash 记录（field 为 "count" 与 "rows"）。
// 用于 RowsAndCount、StructsAndCount、ColumnAndCount。
// 需要 SetHashCacheAdapter。key 由总数 SQL 和当前页 SQL 连同参数一起哈希，
// 选择列、条件、排序或页码不同都会得到不同的 key。
// RowsField/CountField 可覆盖 field 名；Force 开启后 count=0 也会缓存（默认跳过空结果）。
rows, total, err = dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    PageCache(dsl.CacheOption{Duration: time.Minute}).
    Page(1, 10).RowsAndCount(ctx)

// StructsAndCount 把当前页填进结构体切片并返回总数。
// 内部是 RowsAndCount 再 Result.Structs，并共用这份分页缓存。
var vips []User
total, err = dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    PageCache(dsl.CacheOption{Duration: time.Minute}).
    Page(1, 10).StructsAndCount(ctx, &vips)
```

## 方言

| 方言 | 占位符 | 引号 | 分页 |
| --- | --- | --- | --- |
| mysql、mariadb、tidb、oceanbase | `?` | `` ` `` | LIMIT |
| pgsql、gaussdb | `$n` | `"` | LIMIT |
| sqlite | `?` | `"` | LIMIT |
| dm | `?` | `"`（大写） | LIMIT |

每个数据库在 `dialect/` 下有独立包（如 `dialect/mysql`，包名 `mysql`）。把它的 `Spec` 值传给 `ToSql`（`ToSql(mysql.Spec{})`）或驱动，没有全局方言注册表。每个方言包导出 `Dialect` 名字常量、`Spec` 和该方言的全套函数。

### 自定义方言

- 自定义方言实现 `DialectSpec`。可嵌入 `mysql.Spec`、`pgsql.Spec` 或 `sqlite.Spec`，只覆盖有差异的方法，然后把实现值传给 `ToSql`（或从自定义 `db.Driver` 返回）。nil 或没有名字的方言实现报 `dialect is required`。
- `DialectSpec` 只约束语句形状：分页、行锁、`JOIN` 改写、upsert、删除、多表 `UPDATE`（`RenderUpdate`）、存在性查询（`RenderExists`）。`DATE_FORMAT`、`GROUP_CONCAT`、`IFNULL`、`CURDATE`、`DATE_ADD`、`DATEDIFF`、`ROUND`、`MEDIAN` 等函数由各方言包作为普通函数导出，不在 `DialectSpec` 里；SQLite 不导出 `Median`。SQLite 的 upsert 使用 `ON CONFLICT`。
- 自定义方言使用位置占位符时，参数顺序必须和 SQL 文本一致：
  - `UPDATE` 的 `JOIN` 写在 `SET` 前面时，实现 `UpdateJoinsBeforeSet() bool`（MySQL 方言已实现）。
  - 数据库把大小写不同的标识符当成同一列时，实现 `FoldIdent() bool`，租户写校验会用到。编号占位符（`$n`）两个都不需要。
  - upsert 使用显式冲突目标（`ON CONFLICT` 或 `MERGE`）时，实现 `UpsertConflictTarget() bool` 并返回 true。不实现就默认跳过租户冲突目标检查。
  - 数据库没有 `RELEASE SAVEPOINT` 时，实现 `ReleaseSavepoint() bool` 并返回 false；嵌套事务提交会保留保存点，由外层事务释放。
- 表别名、列别名和函数别名都走 `Quote`。`numeric` / `decimal` 生成 `string`。PostgreSQL 数组按元素类型生成切片。

### 驱动

- 打开连接需要空白导入对应驱动包（`drivers/mysql`、`drivers/mariadb`、`drivers/tidb`、`drivers/oceanbase`、`drivers/pgsql`、`drivers/gaussdb`、`drivers/dm`、`drivers/sqlite`）。驱动在 `init` 里调用 `db.Register` 并导入同方言包，所以空导入驱动会同时提供连接与方言；离线渲染只需要 `dialect/<db>` 包。`gooq-gen` 会导入这些驱动。

### 方言说明

- MariaDB、TiDB 和 OceanBase 使用 MySQL 协议，语句形状与 MySQL 相同。MariaDB 从 `information_schema` 读列，因此 `longtext` 加上 `json_valid` 检查的 JSON 列会标成 `json`。`LockInShareMode` 在 TiDB 上默认报错；打开 `tidb_enable_noop_functions` 后语句能执行，但不会加共享锁。`LockForUpdate` 正常。
- GaussDB 指 openGauss。引号、占位符、行锁、`RETURNING`、删除和更新跟随 PostgreSQL。`DATE_ADD` 写成间隔乘法，不用 `make_interval`。冲突更新是 `ON DUPLICATE KEY UPDATE`，本次插入值写成 `VALUES(col)`。GaussDB 没有 `ON CONFLICT DO NOTHING`，`DoNothing` 返回错误。`database/sql` 的驱动名是 `opengauss`。
- 达梦（`dm`）：
  - 把标识符渲染成大写双引号，对上未加引号建表时折成大写的名字。
  - 冲突插入写成 `MERGE`，必须给出 `OnConflictKey`，冲突列还要出现在插入列里。`DoNothing` 只在未匹配时插入。
  - 没有 `RETURNING`，也没有 `RELEASE SAVEPOINT`；嵌套事务提交时保留保存点，由外层事务结束或同名保存点覆盖。
  - `Exists` 写成 `SELECT COUNT(*) FROM (子查询) WHERE ROWNUM = 1`。`GROUP_CONCAT` 写成 `LISTAGG`，`DATE_FORMAT` 写成 `TO_CHAR`，`IFNULL` 写成 `NVL`，`DATE_ADD` 写成 `DATEADD`。
  - `time.Time` 绑成时间字符串，零值写成 `NULL`。配置里的 IANA 时区换成分钟偏移，超出 ±12 小时会失败。
  - 带连接的 `DELETE` 和带外连接的 `UPDATE` 返回错误。自增列不会标成 `AutoIncrement`。
  - `database/sql` 的驱动名是 `dm`。链接示例：`dm:SYSDBA:SYSDBA001@tcp(127.0.0.1:5236)/SYSDBA`。
- 带 schema 的表渲染 `schema.table.column` 三级限定（别名遮蔽 schema）；gooq-gen 仅对 PG 填充 schema（`current_schema()`）。
- PostgreSQL 16 起可用 `STRING_AGG(DISTINCT ...)`、`JSON_ARRAYAGG` 和 `ANY_VALUE`。

## 多租户

### 配置

租户列写在 `TableMeta` 里，和主键、软删列一样。`hack/gooq.yaml` 里 `gooq.gen.tenant.column` 有值时，`gooq-gen` 才给列打上 `Tenant`。没有 `tenant` 节点或节点为 null 时，生成结果不变；节点存在时必须是 map，`column` 必填且不能为空，未知字段会报错。`tables` 给一张逻辑表换列名。空字符串表示这张表不标。

```yaml
gooq:
  gen:
    tenant:
      column: tenant_id
      tables:
        shop_order: org_id
        dict: ""
```

生成期列名匹配忽略大小写和下划线。运行时的租户列名检查按方言处理：MySQL 家族、SQLite、DM 忽略大小写；PostgreSQL 和 GaussDB 精确比较。值可以是 `string`、`uuid.UUID` 和各种整数宽度。`int` 和 `int64` 不是同一种类型。

### 取值

租户值来自 `dsl.WithTenant(ctx, id)`，或这条构建器上的 `Tenant(id)`。`WithTenant` 每个请求只放一个值；`Tenant(ids...)` 只作用于这条语句，渲染成 `tenant_col IN (...)`。写路径（`INSERT`，以及 `UPDATE` 设置租户列）只接受单个值；给 `WithTenant` 传切片不会变成多租户，会按类型报错。`ToSql` 不读 ctx。执行时先把 ctx 里的值记到构建器上，再放进这次新建的 `RenderContext`。语句碰到租户表却没有值时返回错误，不生成 `IS NULL`。

### 作用域

`Tenant(id)` 作用在这个构建器以及它里面渲染的查询上。内层构建器可以再写 `Tenant(other)` 或 `UnTenant()`。后调用的生效：`UnTenant().Tenant(7)` 会加条件，`Tenant(7).UnTenant()` 不加。不带参数的 `Tenant()` 只重新打开过滤。之前写过的 `Tenant(id)` 还在；没写过就用请求 ctx 里的值。`UnTenant()` 关掉这个构建器渲染出去的整棵查询树：主表、`JOIN`、子查询、CTE 和 `UNION` 分支都不加租户条件，也不因缺值报错。内层要过滤时，自己调用 `Tenant(id)`。

### 租户表连接

`LEFT JOIN`、`LEFT JOIN LATERAL`、`INNER JOIN`、`INNER JOIN LATERAL`、`CROSS JOIN LATERAL` 保持原来的形状。一条语句碰到任意租户表，又写出 `RIGHT JOIN` 或 `FULL JOIN`，渲染直接报错。把这条连接改成 `LEFT JOIN`，或调用 `UnTenant()`。

### 写入

- 向租户表 `INSERT` 时必须写入租户列，而且值等于当前这一个租户值。库不自动补列。`INSERT ... SELECT` 必须逐项写出具名列，并且包含租户列。`Select().From(src)` 和 `Raw` 选择项在生成 SQL 前失败。`UnTenant()` 跳过这些检查。
- `UPDATE` 和 upsert 的赋值不要写租户列。写了的话，值必须等于当前租户；写成别的值、`NULL` 或表达式都会报错。
- `INSERT ... SELECT` 只校验列清单，选出的值不做静态比较。
- 库不改写 `OnConflictKey`。PostgreSQL、SQLite 和达梦上，租户表的 `OnConflictKey` 必须包含租户列，`DoUpdate` 和 `DoNothing` 都查。MySQL、MariaDB、TiDB、OceanBase 和 GaussDB 由数据库选择唯一键，租户表的每个唯一键都要包含租户列。
- `Unscoped()` 只跳过软删除，`UnTenant()` 只跳过租户，两者独立。

### 租户缓存

`CacheOption.Name` 原样作为缓存键。名字里要自己带上租户。没有 `Name` 时，键是 SQL 和参数的哈希，不同租户不会共用一条缓存。

### 软删除

每一段用户 `WHERE` 和 `ON` 会先加括号，再用 `AND` 接上软删除和租户条件。

分片表经过 `Physical()` 仍保留租户标记；跨租户扫描或迁移时显式调用 `UnTenant()`。

## 分片

### 分组

分组写在 `hack/gooq.tables.yaml`。`single` 是普通表，`groups` 是分表。没有这份文件时，每张物理表各生成一个对象。`gooq-gen tables init` 把库里的表都写进 `single`。`tables check` 打印重复、缺失和多余的表名。`tables diff` 打印库里新增和配置里已不用的表名。这两条命令都不改文件。匹配 `gooq.tables.check.ignore` 的表不进缺失报告，也不出现在 `diff` 的新表里；文件里列出的表仍然必须存在。

```yaml
# hack/gooq.tables.yaml
single:
  - "dict"
  - "user"

groups:
  - name: "order"
    table:
      - "order_00"
      - "order_01"
```

组里的第一张表提供生成用的 schema，组内所有表都必须和它一致。`name` 是逻辑表名，所以这个示例会生成 `table/order.table.go`、`table/order.meta.go`、`table/order.sharding.go` 和 `table/gooq_sharding.go`。`gooq-gen tables init` 只填 `single`，`groups` 保持 `[]`，分组由调用方自己编辑。

### 规则与 ShardBy

一组生成一个逻辑表、`RegisterXxxSharding`，以及包级的 `RegisterSharding`。同一种分片方式调用一次 `RegisterSharding`，它把这个规则赋给所有分片逻辑表。某张表算法不同时，再用 `RegisterXxxSharding` 盖掉。nil 会 panic，再次注册覆盖。规则挂在 `TableMeta.Sharding` 上。

```go
// 生成物 table/user.sharding.go —— 仅分片表
func RegisterUserSharding(rule gooq.ShardingRule) {
    if rule == nil {
        panic("gooq: sharding rule is required")
    }
    UserMeta.Sharding = rule
}

// 应用侧包（被空白导入，保证 init 先跑）
type userRule struct {
    shards int64
}

func (r userRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
    uid, ok := value.(int64)
    if !ok {
        return "", fmt.Errorf("user shard key must be int64, got %T", value)
    }
    n := uid % r.shards
    if n < 0 {
        n += r.shards
    }
    return fmt.Sprintf("%s_%02d", table.LogicalName, n), nil
}

func init() { table.RegisterSharding(userRule{shards: 16}) }

// ShardBy 只作用于主表（From / Insert / Update / Delete）
err := dsl.Select(table.User.Id, table.User.Name).From(table.User).
    ShardBy(uid).Value(ctx, &name)

// JOIN 的分片表自己带分片值；普通表不用
r := table.UserRole.ShardBy(uid)
err = dsl.Select(table.User.Name, r.Name).From(table.User).
    InnerJoin(r).On(r.UserId.EqExpr(table.User.Id)).
    ShardBy(uid).Value(ctx, &name)
```

- `TableName` 的第一个参数是 `ShardingTableMeta`。`LogicalName` 是逻辑表名，`ShardNames` 是生成时库里的物理分表名，仅作参考；返回值不要求在清单里。返回值是一个未加引号的表名，例如 `user_03`。gooq 负责加引号。schema 留在 `TableMeta` 上，不要写进返回值。id 确定非负时可以直接 `uid % shards`。不要先取绝对值，否则 `-3` 和 `3` 会落在同一片。不要用 `len(ShardNames)` 当除数，列表只是当时存在的表。
- 查询上的 `ShardBy` 只作用于这条查询的主表。子查询、CTE、`UNION` 的每一支各自设置，不沿用外层的值。同一条查询里的其他分片表调用 `ShardBy`，返回新表对象；`As` 和 `Clone` 会带上这个值。还挂着规则、又没有 `ShardBy` 或 `Physical` 的表，在 `ToSql` 失败。
- `role.ShardBy(uid)` 不改原来的 `role`。`ON` 和选择列要用返回的新对象上的字段。`role.UserId` 仍绑在原表上，没有这次的分片值。
- 子查询里引用外层的分片表列时，外层那张表要用表级 `ShardBy`（`u := table.User.ShardBy(uid)`），子查询里也用新对象上的字段。外层只挂查询级 `ShardBy` 会在渲染时报缺值。
- 两张分片表可以各自带不同的分片值。库不检查它们是不是同一套规则，值对不上时 SQL 仍能执行。

### 物理表与生成

- `Physical("user_05")` 清空规则并使用这个表名。空名字 panic。
- 生成时按组里第一张表比对列名、顺序、`LocalType`、可空、主键、自增和唯一。组里只有一张表时跳过。字符串长度、默认值、注释不比对。

### 分片缓存

- 分片查询可以用 `Cache` 和 `PageCache`。没写 `Name` 时，键在 SQL 渲染之后计算，包含物理表名、参数、结果形状和数据库组，不同片不会撞，适合多读、靠过期刷新的数据。写了 `Name` 时键就是这个字符串，SQL 和参数不再参与。包住查询的函数要用输入把名字区分开，例如 `user-name:19`，不必写成 `user_03`。固定的 `Name: "user-name"` 会让不同输入共用一条缓存。写入不会自动删缓存；用显式名字时，由应用删掉同一个名字。

### 约定

- 约定由调用方自己遵守，库不拦截。库里不保留逻辑占位表；片键进 `WHERE`；不用自增主键（用业务键或嵌分片位的雪花 id）。分片场景不要做跨分片事务、跨库 join、自动归并或广播；用了这些，语句仍然能执行。跨分片读是应用层显式循环（逐片 `Physical`）。多行写入先按片分组，一次 `ShardBy` 只写一张物理表；不同片的行放进同一次写入，也会进这一张表，不会报错。`Batch` 只把这张表上的行分批提交。

### 创建分片表

`db.DB.CreateTableLike` 用一张现成分片克隆出新的物理分片：

```go
name, err := EmployeeMeta.Sharding.TableName(gooq.ShardingTableMeta{
    LogicalName: EmployeeMeta.TableName,
    ShardNames:  EmployeeMeta.ShardNames,
}, companyID)
if err != nil {
    return err
}
err = database.CreateTableLike(ctx, "employee_1", name)
```

- MySQL 家族：`CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1``。
- PostgreSQL 和 GaussDB：`CREATE TABLE IF NOT EXISTS "employee_3" (LIKE "employee_1" INCLUDING ALL)`。
- 复制索引、默认值和约束，不复制数据。
- `IF NOT EXISTS` 让重复调用安全；目标表已存在时保持原样，也不会与模板比对结构。
- SQLite 和达梦在发 SQL 之前返回 `does not support CREATE TABLE LIKE` 错误。

两个参数都传未加引号的表名，方言负责加引号；目标名用查询路径同一套 `ShardingRule` 算出来。方法使用 `db.DB` 实例的方言并通过 `Exec` 执行，因此会加入 ctx 里已打开的事务。

两张表必须在同一个 schema。方法不读 `TableMeta.Schema`；非默认 schema 要在 `Schema(name)` 视图上调用。DDL 权限给独立的高权限连接或配置组，不要授予日常读写池。MySQL 家族的 DDL 会隐式提交，不能和应用写入放在一个原子事务里。新分片克隆模板表当前结构，已有分片要单独迁移。查询不会自动建表；新分片的第一次读写之前必须显式调用本方法。PostgreSQL 并发建同名表仍可能报系统目录唯一键冲突，重试即可。

## gooq-gen（代码生成工具）

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest             # 安装已发布版本
# 或在仓库目录内运行：
cd cmd/gooq-gen && go run . init                                    # 初始化 hack/gooq.yaml + hack/template/{table,meta,sharding,register,model,record}.tmpl
cd cmd/gooq-gen && go run . -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
cd cmd/gooq-gen && go run . -l "sqlite::@file(./test.db)"            # SQLite 示例
```

`gooq-gen` 从当前目录向上查找 `hack` 目录，找到后使用 `hack/gooq.yaml`。命令行参数优先于文件配置。完整的命令、参数、模板和产物示例见 [cmd/gooq-gen/README.zh_CN.MD](cmd/gooq-gen/README.zh_CN.MD)。

```yaml
gooq:
  gen:
    link: "mysql:root:pass@tcp(127.0.0.1:3306)/db"
    path: internal
    tenant:
      column: tenant_id
      tables:
        shop_order: org_id
        dict: ""
  tables:
    check:
      ignore:
        - "employee_*"
```

### 使用流程

1. 执行一次 `gooq-gen init`，生成 `hack/gooq.yaml` 和模板。
2. 在 `hack/gooq.yaml` 里填 `gooq.gen.link`（需要时再填 `path`），或每次运行用 `-l` / `-p` 传入；命令行参数优先。
3. 有分表时，先执行一次 `gooq-gen tables init`，再编辑 `hack/gooq.tables.yaml` 的 `groups`。文件格式、校验和 ignore 规则见 [分片](#分片)。
4. schema 变更后，先跑 `gooq-gen tables diff` 查看新增/删除的表，更新 `hack/gooq.tables.yaml`，再跑 `gooq-gen tables check`。
5. 执行 `gooq-gen`（或 `gooq-gen -l ... -p ...`）重新生成 `table/` 和 `model/`。
6. 定制模板写在 `hack/template/`，不要手改生成文件；模板不会被覆盖。

重新生成会覆盖当前表的生成文件。库里或 `hack/gooq.tables.yaml` 里已删除的表，旧文件不会自动删除，需要手工清理。没有分片组时 `table/gooq_sharding.go` 会自动删除。使用租户时，先生成配置再运行。

非分片表生成：

```text
table/<逻辑表>.table.go    类型、字段、构造、As/Clone
table/<逻辑表>.meta.go     TableMeta
model/<逻辑表>.model.go    扫描模型
model/<逻辑表>.record.go   写入记录
```

分片表额外生成 `table/<逻辑表>.sharding.go`（`RegisterXxxSharding`、`Physical`、`ShardBy`）；存在分片组时才生成 `table/gooq_sharding.go`。

- `init` 生成 `hack/gooq.yaml`，以及 `hack/template/table.tmpl`、`meta.tmpl`、`sharding.tmpl`、`register.tmpl`、`model.tmpl`、`record.tmpl`；已存在的文件不覆盖。
- `-d/--debug` 打开调试日志。
- `-p internal`（默认值）会生成 `internal/table/` 和 `internal/model/`；包名取目录名（`table`、`model`）。只有 `hack/gooq.tables.yaml` 配置了分片组时才生成 `table/gooq_sharding.go`。
- 配置文件：从 `hack/gooq.yaml` 的 `gooq.gen` 读取 `link` 和 `path`；命令行参数优先。`gooq.gen.tenant` 由 CLI 读出后传给生成。见上面的多租户。`gooq.tables.check.ignore` 是通配符列表，跳过哪些表见 [分片](#分片)。
- 模板：`<hack>/template/table.tmpl`、`meta.tmpl`、`sharding.tmpl`、`register.tmpl`、`model.tmpl`、`record.tmpl` 优先于内置模板（删除其中一个即回退内置）。`sharding.tmpl` 生成单表分片文件；`register.tmpl` 生成包级 `gooq_sharding.go`。
- `-l/--link` 数据库连接；`-p/--path` 输出目录（默认 `internal`）。
- 分片分组在 `hack/gooq.tables.yaml`，用 `gooq-gen tables init`、`tables check`、`tables diff` 维护；文件格式和 ignore 规则见 [分片](#分片)。
- `model/<逻辑表>.model.go` 定义 `UserModel`，是带 `json`、`orm` 标签的普通结构体，给 `db.Result.Structs` 和 JSON 用。`model/<逻辑表>.record.go` 定义 `UserRecord`，字段是 `gooq.Property[T]`。`model.NewUserRecord().SetName("john")` 标记要写入的列，交给 `ValuesOf`。可空列另外生成 `SetXxxNull`。`ToModel()` 把已设置的值抄进 `UserModel`。`NewUserRecordFrom` 把 `UserModel` 的每一列做成全量快照。
- 元数据推导：主键（`PRI`）、自增（`auto_increment`）、软删（列名折叠后为 `deletedat` 或 `deleteat`，例如 `deleted_at` / `delete_at`）、唯一（`UNI`）、`LocalType` 标记；字段命名（`id` → `Id`，与 `gf gen dao` 产物一致）；与即将生成的字段或方法同名时，生成失败并写出原列名和冲突声明。
- 内置连接驱动在 `drivers/mysql`、`drivers/mariadb`、`drivers/tidb`、`drivers/oceanbase`、`drivers/pgsql`、`drivers/gaussdb`、`drivers/dm`、`drivers/sqlite`。`gooq-gen` 会导入它们；库代码按需空白导入驱动（驱动自带同方言包）或 `dialect/<db>`。链接前缀分别是 `mysql`、`mariadb`、`tidb`、`oceanbase`、`pgsql`/`postgres`、`gaussdb`、`dm`、`sqlite`。

## 测试

```bash
go test ./... -count=1                  # 主模块：渲染、dsl、db、方言、驱动
cd cmd/gooq-gen && go test ./...        # gooq-gen 端到端（sqlite）

# 真实库套件按 build tag + 环境变量门控
GOOQ_MYSQL_LINK="mysql:root:pass@tcp(127.0.0.1:3306)/test" go test -tags mysql ./drivers/mysql
GOOQ_PG_LINK="pgsql:postgres:postgres@tcp(127.0.0.1:5432)/test" go test -tags pgsql ./drivers/pgsql
```

tag 和环境变量：`mysql`/`GOOQ_MYSQL_LINK`、`mariadb`/`GOOQ_MARIADB_LINK`、`tidb`/`GOOQ_TIDB_LINK`、`oceanbase`/`GOOQ_OB_LINK`、`pgsql`/`GOOQ_PG_LINK`、`gaussdb`/`GOOQ_GAUSSDB_LINK`、`dm`/`GOOQ_DM_LINK`。

## License

MIT

gooq 的设计源于 GoFrame gdb 在发展中暴露出的不足，并结合了 [jOOQ](https://www.jooq.org/) 的理念；代码从 GoFrame 中 gdb 的TableFields和sql builder演变而来，现已独立发展。
