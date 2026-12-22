English | [简体中文](README.zh_CN.md)

# gooq

`gooq` is a type-safe SQL query DSL for [GoFrame](https://goframe.org), inspired by [jOOQ](https://www.jooq.org/).

- **Type-safe** — `Field[T]` carries the column type at compile time: `User.Age.Gt(18)` compiles, `User.Age.Gt("x")` doesn't.
- **Offline rendering** — `ToSql(dialect)` produces SQL + args anywhere, without a database connection; execute with the standard library or `gooq/db`.
- **Dialect aware** — MySQL / MariaDB / TiDB / OceanBase / PostgreSQL / GaussDB / Dameng / SQLite each have a `dialect/<db>` package implementing `DialectSpec`; pass its `Spec` value (for example `mysql.Spec{}`) to `ToSql` or to the driver. A new dialect implements `DialectSpec` and is passed the same way. Connection drivers register separately through `db.Register`.
- **Zero runtime guessing** — soft-delete conditions and the full column list come from static `TableMeta` written at codegen time. INSERT and UPDATE write only columns that were set.
- **Layered packages** — `gooq` (core: fields, tables, expression language, render contract), `gooq/db` (connections, transactions, scanning), `gooq/dsl` (query and DML builders), `gooq/dialect/<db>` (one package per database: dialect spec and functions); generated table code only imports `gooq`.

All rendered output in the wiki comes from test assertions — copy-paste friendly.

## Install

Requires Go 1.25 or newer.

```bash
go get github.com/lanceadd/gooq@latest
```

Driver packages (`github.com/lanceadd/gooq/drivers/<db>`) are separate modules: add the one you import with `go get github.com/lanceadd/gooq/drivers/<db>@latest`, or run `go mod tidy` after adding the import.

## Documentation

- [Features](wiki/features.md) — what the library covers at a glance.
- [Quick Start](wiki/quick-start.md) — generate or hand-write table objects, first query, first execution.
- [Select](wiki/select.md) — conditions, JOINs, subqueries, grouping and aggregation, set operations and CTEs, expressions and functions, row locks.
- [DML](wiki/dml.md) — INSERT, UPDATE, DELETE, upsert and RETURNING.
- [Execution](wiki/execution.md) — reading rows, columns, cells, counts, and existence.
- [Configuration and connections](wiki/configuration.md) — runtime config file, groups, master/slave routing, schema switching, debug log format.
- [Transactions](wiki/transactions.md) — ctx propagation, nested savepoints, explicit transactions.
- [Caching](wiki/caching.md) — cache adapters and codec, single-query cache, counted-page cache.
- [Dialects](wiki/dialects.md) — built-in dialects, custom `DialectSpec`, drivers, dialect notes.
- [Multi-tenancy](wiki/tenancy.md) — tenant configuration, values, scope, tenant joins, writes, caching, soft delete.
- [Sharding](wiki/sharding.md) — sharding groups, rules and `ShardBy`, physical names, sharded caching, conventions, creating shard tables.
- [gooq-gen (codegen tool)](wiki/gooq-gen.md) — generation workflow, configuration, templates, generated layout.
- [Testing](wiki/testing.md) — package tests and live driver suites behind build tags.

## License

MIT

gooq's design grew out of the shortcomings found while developing GoFrame's gdb, combined with ideas from [jOOQ](https://www.jooq.org/). The code evolved from the TableFields and SQL builder in GoFrame's gdb and is now developed independently.
