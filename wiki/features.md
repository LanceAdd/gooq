[English](features.md) | [简体中文](features.zh_CN.md) · [Back to index](../README.md)

# Features

**Query building**
- Offline rendering: `ToSql(dialect)` produces SQL and arguments without a database connection; execution is a separate layer.
- Type-safe fields and conditions: `Field[T]` operators, `IN` / `BETWEEN` / `LIKE` / `IS NULL`, expression comparisons, chained `AND` / `OR` / `NOT`, and `EXISTS`.
- SELECT with joins (including LATERAL), self-joins, derived tables, correlated subqueries, CTEs and recursive CTEs, and `UNION` / `INTERSECT` / `EXCEPT`.
- Grouping and ordering: `ROLLUP` / `CUBE` / `GROUPING SETS`, `HAVING`, `DISTINCT`, ordering by expression, and `LIMIT` / `OFFSET` / `Page`.
- Row locks: `FOR UPDATE`, shared locks, `SKIP LOCKED`, and `NOWAIT` where the dialect supports them.
- Expressions: arithmetic, `CASE`, `CAST`, bound `Raw` fragments, and custom `Expression` nodes.
- Functions (`dialect/<db>`): string, math, date, aggregate, window, `FILTER`, `GROUP_CONCAT`, and date formatting. Each dialect package exports functions for its database, named after the database's own functions where one exists (e.g. `mysql.Count`, `mysql.DateFormat`, `pgsql.ToChar`, `pgsql.StringAgg`, `dm.ListAgg`, `sqlite.Strftime`); date arithmetic helpers without a native counterpart (`DateAdd`, `DateDiff`) render dialect-specific SQL.

**DML**
- INSERT: positional values, generated records, batch chunks, and `INSERT ... SELECT`.
- Upsert: `ON DUPLICATE KEY`, `ON CONFLICT`, `MERGE`, `DoNothing`, and `Excluded`.
- UPDATE: chained `Set`, map `Data`, generated records, expression values, and multi-table joins.
- DELETE: soft-delete rewrite, `Unscoped()` hard delete, and batch delete by key.
- `RETURNING` where supported; unsupported combinations fail before SQL is produced.

**Execution and database**
- Reads: `Rows`, `Structs`, `Row`, `Value`, `Column`, `Count`, `Exists`, and counted page reads.
- Connection groups, master/slave routing with weights, `DB(name)`, `Master()`, `Slave()`, and `Schema()`.
- Transactions: context propagation, nested savepoints, seven propagation modes, and explicit `Tx(tx)`.
- Debug SQL logging, dry run, prepared statements, and OpenTelemetry spans.
- Result mapping: ordered `Result`, column-keyed `Record`, typed cell helpers (`db.Get` / `db.Value` / `db.Assign`), `orm` tags, and `sql.Scanner` / `time.Time` cells.

**Built-in policies**
- Soft delete: predicates from `TableMeta`, join-aware placement, and automatic delete rewrite.
- Row-level multi-tenancy: automatic predicates, context or statement values, scoped `UnTenant()`, and write / conflict-target checks.
- Sharding: injected `ShardingRule`, table-level or query-level `ShardBy`, `Physical()`, scope isolation, failure on a missing shard value, and dynamic shard creation with `CreateTableLike`.
- Caching: single-query and counted-page caches, pluggable adapters and codec, and group-aware keys.
- Validation: construction-time errors, dialect capability checks, and unsupported features fail before execution.

**Dialects and tooling**
- Eight built-in dialects in `dialect/<db>` packages: MySQL, MariaDB, TiDB, OceanBase, PostgreSQL, GaussDB, Dameng, and SQLite, plus custom `DialectSpec` implementations with optional capability interfaces.
- Eight built-in drivers and custom `db.Driver` registration; each driver returns its dialect package's `Spec`, so blank-importing a driver supplies both the connection and the dialect.
- `gooq-gen`: typed tables and models, custom templates, sharding groups, tenant columns, `tables init/check/diff`, and dynamic shard ignore patterns.
