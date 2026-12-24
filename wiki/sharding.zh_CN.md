[English](sharding.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 分片

## 分组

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

组里的第一张表提供生成用的 schema，组内所有表都必须和它一致。`name` 是逻辑表名，所以这个示例会生成 `table/order.table.gen.go`、`table/order.meta.gen.go`、`table/order.sharding.gen.go` 和 `table/gooq_sharding.gen.go`。`gooq-gen tables init` 只填 `single`，`groups` 保持 `[]`，分组由调用方自己编辑。

## 规则与 ShardBy

一组生成一个逻辑表、`RegisterXxxSharding`，以及包级的 `RegisterSharding`。同一种分片方式调用一次 `RegisterSharding`，它把这个规则赋给所有分片逻辑表。某张表算法不同时，再用 `RegisterXxxSharding` 盖掉。nil 会 panic，再次注册覆盖。规则挂在 `TableMeta.Sharding` 上。

```go
// 生成物 table/user.sharding.gen.go —— 仅分片表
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

## 物理表与生成

- `Physical("user_05")` 清空规则并使用这个表名。空名字 panic。
- 生成时按组里第一张表比对列名、顺序、`LocalType`、可空、主键、自增和唯一。组里只有一张表时跳过。字符串长度、默认值、注释不比对。

## 分片缓存

- 分片查询可以用 `Cache` 和 `PageCache`。没写 `Name` 时，键在 SQL 渲染之后计算，包含物理表名、参数、结果形状和数据库组，不同片不会撞，适合多读、靠过期刷新的数据。写了 `Name` 时键就是这个字符串，SQL 和参数不再参与。包住查询的函数要用输入把名字区分开，例如 `user-name:19`，不必写成 `user_03`。固定的 `Name: "user-name"` 会让不同输入共用一条缓存。写入不会自动删缓存；用显式名字时，由应用删掉同一个名字。

## 约定

- 约定由调用方自己遵守，库不拦截。库里不保留逻辑占位表；片键进 `WHERE`；不用自增主键（用业务键或嵌分片位的雪花 id）。分片场景不要做跨分片事务、跨库 join、自动归并或广播；用了这些，语句仍然能执行。跨分片读是应用层显式循环（逐片 `Physical`）。多行写入先按片分组，一次 `ShardBy` 只写一张物理表；不同片的行放进同一次写入，也会进这一张表，不会报错。`Batch` 只把这张表上的行分批提交。

## 创建分片表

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
