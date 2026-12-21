[English](configuration.md) | [简体中文](configuration.zh_CN.md) · [Back to index](../README.md)

# Configuration and connections

`DB("orders")` selects that configuration group. Omitting `DB` uses the default group. `LoadConfig` reads `gooq.database`, `gooq.defaultGroup`, and `gooq.logger` through gcfg. Runtime reads only a file named `gooq`, such as `gooq.yaml`, and does not read `config.yaml`.

`database` is a list of groups: `name` is the group, `endpoints` are its master and slave nodes. A single group may omit `name` and is stored as `default`. Every group needs a name when there is more than one. `defaultGroup` selects the group used when the name is omitted; it must be one of the groups in this file; omitted, it is `default`.

Reads use a slave when the group has one; writes and `BEGIN` use a master. `Master()` and `Slave()` force the pool. `SetDebug` logs SQL, `SetDryRun` skips execution, `Prepare` prepares a statement, and `Schema` switches the MySQL database or PostgreSQL search_path.

`SetSQLFormat` chooses how debug logs render arguments. `args` is the default: the SQL is printed unchanged with a numbered argument list below it. `inline` writes the arguments back into the SQL. Inline output is for reading only: it is not guaranteed to run, values are written to the log, and placeholders inside string literals or raw SQL are not parsed. Use `ToSql` when you need executable SQL. The same choice is available under `gooq.logger.sqlFormat`.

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
