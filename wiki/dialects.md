[English](dialects.md) | [简体中文](dialects.zh_CN.md) · [Back to index](../README.md)

# Dialects

| Dialect | Placeholder | Quote | Pagination |
| --- | --- | --- | --- |
| mysql, mariadb, tidb, oceanbase | `?` | `` ` `` | LIMIT |
| pgsql, gaussdb | `$n` | `"` | LIMIT |
| sqlite | `?` | `"` | LIMIT |
| dm | `?` | `"` (uppercase) | LIMIT |

Each database has its own package under `dialect/` (for example `dialect/mysql`, package `mysql`). Pass its `Spec` value to `ToSql` (`ToSql(mysql.Spec{})`) or to a driver; there is no global dialect registry. Every dialect package exports the `Dialect` name constant, its `Spec`, and its database's functions, named after the database's own functions where one exists. Dialect packages are independent and do not import each other.

## Custom dialects

- A custom dialect implements `DialectSpec` and passes the spec value to `ToSql` (or returns it from a custom `db.Driver`). A nil or unnamed spec fails with `dialect is required`.
- `DialectSpec` renders structured statements: `RenderSelect`, `RenderInsert`, `RenderUpdate`, `RenderDelete`, and `RenderExists` receive statement values from package `gooq` (`SelectStatement`, `InsertStatement`, `UpdateStatement`, `DeleteStatement`, `UpsertClause`, `JoinClause`, `Assignment`, `Value`). The dialect decides clause order, support checks, and error text, and appends arguments with `rc.AddArg` in the order it emits SQL. Expressions are data nodes rendered through `rc.Render(expr)`; table references are `TableRef` values rendered through `rc.RenderTable(ref)` (resolved names already carry the sharding physical name, schema, and alias; derived tables render `(subquery) AS alias`); nested selects are `*SelectStatement` values rendered through `rc.RenderQuery(stmt)` without outer parentheses. `Where` and join `On` items are already-formed operands: render non-empty items and join them with `AND` without adding parentheses. `RenderContext` carries only the dialect, arguments, and first render error; tenant scope and sharding physical names are resolved when `dsl` builds the statement.
- `RenderExcluded` renders `Excluded(...)` in conflict updates; `CastType`, `Quote`, `Placeholder`, and `QuoteLiteral` cover types, identifiers, placeholders, and string literals. Function SQL is exported by each dialect package as ordinary functions, not on `DialectSpec`: native functions keep the database's own names (for example `DATE_FORMAT`, `TO_CHAR`, `STRFTIME`, `GROUP_CONCAT`, `STRING_AGG`, `LISTAGG`, `IFNULL`, `NVL`, `ROUND`), and date arithmetic helpers without a native counterpart render dialect-specific SQL. SQLite upsert uses `ON CONFLICT`.
- Optional capabilities are interfaces in package `gooq`; implement the methods a dialect supports:
  - `gooq.FoldIdent`: identifiers compare case-insensitively; tenant write checks use it.
  - `gooq.UpsertConflictTarget`: upsert uses an explicit conflict target (`ON CONFLICT` or `MERGE`). Omitting it or returning false skips the tenant conflict-target check.
  - `gooq.ReleaseSavepoint`: return false when the database has no `RELEASE SAVEPOINT`; a nested commit then keeps the savepoint and the outer transaction releases it. Omitting the method treats it as supported.
  - `gooq.TableLikeRenderer`: supports `CreateTableLike` (`CREATE TABLE LIKE`).
- Table, column, and function aliases go through `Quote`. `numeric` / `decimal` generate `string`. PostgreSQL arrays generate a slice of the element type.

## Drivers

- Opening a connection requires a blank import of the matching driver package (`drivers/mysql`, `drivers/mariadb`, `drivers/tidb`, `drivers/oceanbase`, `drivers/pgsql`, `drivers/gaussdb`, `drivers/dm`, `drivers/sqlite`). The driver registers itself with `db.Register` and imports its dialect package, so the blank import supplies both the connection and the dialect. Offline rendering only needs the `dialect/<db>` package. `gooq-gen` imports these drivers.
- A custom driver implements `db.Driver` and registers with `db.Register`. `ApplySession(dsn, cfg)` adds session settings to the DSN and returns an error when it cannot; opening the connection then fails instead of using the unmodified DSN.

## Dialect notes

- MariaDB, TiDB, and OceanBase use the MySQL wire protocol and the MySQL statement shape. MariaDB reads columns from `information_schema`, so a JSON value stored as `longtext` with a `json_valid` check is reported as `json`. On TiDB, `LockInShareMode` returns an error by default. After `tidb_enable_noop_functions` is enabled the statement runs, but it does not take a shared lock. `LockForUpdate` works.
- GaussDB means openGauss. Quoting, placeholders, row locks, `RETURNING`, deletes, and updates follow PostgreSQL. `DATE_ADD` is interval multiplication, not `make_interval`. Upsert is `ON DUPLICATE KEY UPDATE`, and the inserted value is `VALUES(col)`. `DoNothing` returns an error because GaussDB has no `ON CONFLICT DO NOTHING`. The `database/sql` driver name is `opengauss`.
- Dameng (`dm`):
  - Quotes identifiers in uppercase so they match names stored from unquoted DDL.
  - Upsert is `MERGE` and needs `OnConflictKey`; the conflict column must be in the insert list. `DoNothing` inserts only when the row is not matched.
  - There is no `RETURNING` and no `RELEASE SAVEPOINT`; a nested transaction commit keeps the savepoint, and the outer transaction or a later savepoint with the same name releases it.
  - `Exists` renders `SELECT COUNT(*) FROM (subquery) WHERE ROWNUM = 1`. Functions use `Nvl`, `ListAgg`, `ToChar`, `Sysdate`, `DateAdd(unit, count, date)`, and `DateDiff(unit, start, end)`.
  - `time.Time` is bound as a timestamp string; the zero time becomes `NULL`. An IANA timezone in the config becomes a minute offset, and an offset outside ±12 hours fails.
  - `DELETE` with `JOIN` and `UPDATE` with an outer join return an error. Identity columns are not marked `AutoIncrement`.
  - The `database/sql` driver name is `dm`. Link example: `dm:SYSDBA:SYSDBA001@tcp(127.0.0.1:5236)/SYSDBA`.
- Schema-qualified tables render `schema.table.column` (alias shadows schema); gooq-gen fills schema for PG only (`current_schema()`).
- PostgreSQL 16 can run `STRING_AGG(DISTINCT ...)`. JSON aggregation uses `JsonAgg` / `JsonObjectAgg` (`JSON_AGG` / `JSON_OBJECT_AGG`).
