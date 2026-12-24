[English](sharding.md) | [简体中文](sharding.zh_CN.md) · [Back to index](../README.md)

# Sharding

## Grouping

Shard groups live in `hack/gooq.tables.yaml`. `single` lists ordinary tables. `groups` lists sharded tables. Without that file, each physical table is generated as its own object. `gooq-gen tables init` writes the file with every table under `single`. `tables check` reports duplicate, missing, and extra names. `tables diff` reports tables added or removed in the database. Neither command rewrites the file. Tables matching `gooq.tables.check.ignore` are excluded from the missing report and from `diff` new tables; listed tables are still required to exist.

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

The first table in a group supplies the schema used for generation; every table in the group must match it. `name` is the logical table name, so the example generates `table/order.table.gen.go`, `table/order.meta.gen.go`, `table/order.sharding.gen.go`, and `table/gooq_sharding.gen.go`. `gooq-gen tables init` only fills `single` and leaves `groups: []` for you to edit.

## Rules and ShardBy

A group generates one logical table, `RegisterXxxSharding`, and a package-level `RegisterSharding`. One call to `RegisterSharding` assigns that rule to every sharded logical table. Use `RegisterXxxSharding` to replace the rule on a table that shards differently. A nil rule panics. Registering again overwrites. The rule is stored on `TableMeta.Sharding`.

```go
// generated table/user.sharding.gen.go — sharded tables only
func RegisterUserSharding(rule gooq.ShardingRule) {
    if rule == nil {
        panic("gooq: sharding rule is required")
    }
    UserMeta.Sharding = rule
}

// application package (blank-imported so its init runs first)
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

// ShardBy applies only to the main table (From / Insert / Update / Delete).
err := dsl.Select(table.User.Id, table.User.Name).From(table.User).
    ShardBy(uid).Value(ctx, &name)

// a joined sharded table carries its own value; a plain table does not
r := table.UserRole.ShardBy(uid)
err = dsl.Select(table.User.Name, r.Name).From(table.User).
    InnerJoin(r).On(r.UserId.EqExpr(table.User.Id)).
    ShardBy(uid).Value(ctx, &name)
```

- The first argument of `TableName` is `ShardingTableMeta`. `LogicalName` is the logical table name. `ShardNames` lists the physical shard tables that existed when the code was generated; it is informational, and the returned name is not checked against it. The return value is one unquoted table name, such as `user_03`. gooq quotes it. Leave schema on `TableMeta`; do not put it in the return value. A non-negative id can use `uid % shards` directly. Do not take the absolute value first: `-3` and `3` would land on the same shard. Do not use `len(ShardNames)` as the divisor. The list is only the tables that existed then.
- `ShardBy` on a query applies only to that query's main table. A subquery, CTE, or each branch of `UNION` sets its own value and does not inherit the outer one. Another sharded table in the query calls `ShardBy` and returns a new table; `As` and `Clone` keep that value. A sharded table with neither `ShardBy` nor `Physical` fails in `ToSql`.
- `role.ShardBy(uid)` does not change the original `role`. Use fields from the returned object in `ON` and the select list. `role.UserId` is still bound to the original table and does not carry this value.
- A correlated subquery that references an outer sharded table's column needs that table to carry a table-level `ShardBy` (`u := table.User.ShardBy(uid)`); use fields from the returned object inside the subquery too. A query-level `ShardBy` on the outer query alone fails at render time.
- Two sharded tables may carry different values. gooq does not check that they use the same rule. SQL still runs when the values do not belong together.

## Physical and generation

- `Physical("user_05")` clears the rule and uses that table name. An empty name panics.
- Generation compares column name, order, `LocalType`, nullability, primary key, auto-increment, and uniqueness against the first table in the group. A group with one table skips that check. String length, defaults, and comments are not compared.

## Sharded caching

- Sharded queries can use `Cache` and `PageCache`. Without `Name`, the key is computed after SQL is rendered and includes the physical table name, arguments, result shape, and database group. Different shards do not collide. This fits data that is read often and refreshed by expiry. With `Name`, the key is that string alone. SQL and arguments are not included. The function around the query must put its inputs in the name, for example `user-name:19`. The name does not need to be `user_03`. A fixed `Name: "user-name"` makes different inputs share one entry. Writes do not delete cache entries. With an explicit name, the application deletes that same name.

## Conventions

- These conventions are for the caller. gooq does not reject violations. Do not keep a logical placeholder table in the database. Put the shard key in `WHERE`. Do not use an AutoIncrement primary key; use a business key, or snowflake ids with embedded shard bits. While sharding, do not use cross-shard transactions, cross-database joins, or automatic merge or broadcast. Those statements still run. Cross-shard reads are explicit application loops, one `Physical` per shard. Group multi-row writes by shard first. One `ShardBy` writes one physical table. Rows from other shards in the same write go into that table and do not raise an error. `Batch` only splits rows of that same table.

## Creating shard tables

`db.DB.CreateTableLike` creates a new physical shard by cloning an existing one:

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

- MySQL family: `CREATE TABLE IF NOT EXISTS `employee_3` LIKE `employee_1``.
- PostgreSQL and GaussDB: `CREATE TABLE IF NOT EXISTS "employee_3" (LIKE "employee_1" INCLUDING ALL)`.
- Indexes, defaults, and constraints are copied. Rows are not.
- `IF NOT EXISTS` makes repeat calls safe. An existing target table is left untouched, and its structure is not compared with the template.
- SQLite and Dameng return a `does not support CREATE TABLE LIKE` error before any SQL is sent.

Pass unquoted names for both arguments; the dialect quotes them. Compute the target with the same `ShardingRule` the queries use. The method uses the `db.DB` instance's dialect and executes through `Exec`, so an open transaction in ctx is used.

Both tables must be in the same schema. The method does not read `TableMeta.Schema`; for non-default schemas, call it on a `Schema(name)` view. Grant DDL permissions to a dedicated connection or config group, not the everyday read/write pool. MySQL-family DDL commits implicitly, so it cannot be atomic with application writes. New shards clone the template's current schema; existing shards must be migrated separately. Queries never create tables; call this explicitly before the first read or write of a new shard. Concurrent creation on PostgreSQL can still return a catalog uniqueness error; retry it.
