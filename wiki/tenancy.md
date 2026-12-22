[English](tenancy.md) | [简体中文](tenancy.zh_CN.md) · [Back to index](../README.md)

# Multi-tenancy

## Configuration

A tenant column is part of `TableMeta`, like a primary key or a soft-delete column. `gooq-gen` marks it only when `hack/gooq.yaml` sets `gooq.gen.tenant.column`. A missing or null `tenant` node leaves generation unchanged. Otherwise the node must be a map with a non-empty `column`; unknown fields are rejected. `tables` overrides that column for one logical table. An empty string turns the mark off for that table.

```yaml
gooq:
  gen:
    tenant:
      column: tenant_id
      tables:
        shop_order: org_id
        dict: ""
```

Generation-time column matching ignores case and underscores. Runtime tenant-column checks follow the dialect: MySQL family, SQLite, and DM compare case-insensitively; PostgreSQL and GaussDB compare exactly. Allowed values are `string`, `uuid.UUID`, and the integer widths. `int` and `int64` are not the same type.

## Values

The value comes from `dsl.WithTenant(ctx, id)` or from `Tenant(id)` on that builder. `WithTenant` carries one value per request; `Tenant(ids...)` is per-statement and renders `tenant_col IN (...)`. Writes (`INSERT`, or setting the tenant column in `UPDATE`) require exactly one value, and a slice passed to `WithTenant` is a type error, not multi-tenancy. `ToSql` does not read the context. Execution records the context value on the builder; statement building uses it as the top-level tenant scope. A statement that touches a tenant table and has no value returns an error. It does not emit `IS NULL`.

## Scope

`Tenant(id)` applies to that builder and to queries rendered inside it. A nested builder may call `Tenant(other)` or `UnTenant()`. The later call wins: `UnTenant().Tenant(7)` adds the predicate, and `Tenant(7).UnTenant()` does not. `Tenant()` with no arguments only turns filtering back on. An earlier `Tenant(id)` stays in place; otherwise the value comes from the request context. `UnTenant()` turns tenant filtering off for every query that builder renders: the main table, joins, subqueries, CTEs, and `UNION` branches. A nested builder turns it back on for its own subtree by calling `Tenant(id)`.

## Tenant joins

`LEFT JOIN`, `LEFT JOIN LATERAL`, `INNER JOIN`, `INNER JOIN LATERAL`, and `CROSS JOIN LATERAL` keep their current shape. A `RIGHT JOIN` or `FULL JOIN` in a statement that touches any tenant table returns an error. Rewrite that join as `LEFT JOIN`, or call `UnTenant()`.

## Writes

- `INSERT` into a tenant table must set the tenant column to the single current tenant value. The column is not filled in automatically. `INSERT ... SELECT` must list named columns and include the tenant column. `Select().From(src)` and a `Raw` select item fail before SQL is produced. `UnTenant()` skips these checks.
- Do not set the tenant column in `UPDATE` or in an upsert assignment. If it is set, the value must equal the current tenant; another value, `NULL`, or an expression returns an error.
- For `INSERT ... SELECT`, only the column list is checked; selected values are not compared statically.
- `OnConflictKey` is not rewritten. On PostgreSQL, SQLite, and Dameng, a tenant table's `OnConflictKey` must include the tenant column for both `DoUpdate` and `DoNothing`. MySQL, MariaDB, TiDB, OceanBase, and GaussDB pick the unique key in the database, so every unique key on a tenant table must include the tenant column.
- `Unscoped()` only bypasses soft delete; `UnTenant()` only bypasses tenant filtering.

## Tenant caching

`CacheOption.Name` is the cache key as written. Put the tenant in that name. Without `Name`, the key hashes the SQL and arguments, so different tenants do not share an entry.

## Soft delete

Each user `WHERE` and `ON` predicate is parenthesized before a soft-delete or tenant predicate is appended with `AND`.

A sharded table keeps its tenant mark through `Physical()`; call `UnTenant()` for cross-tenant scans or migrations.
