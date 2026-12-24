[English](gooq-gen.md) | [简体中文](gooq-gen.zh_CN.md) · [Back to index](../README.md)

# gooq-gen (codegen tool)

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest             # install the released binary
# or run from a checkout:
cd cmd/gooq-gen && go run . init                                    # scaffold hack/gooq.yaml + hack/template/{table,meta,sharding,register,model,record}.tmpl
cd cmd/gooq-gen && go run . -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
cd cmd/gooq-gen && go run . -l "sqlite::@file(./test.db)"            # SQLite example
```

`gooq-gen` searches for a `hack` directory from the current directory upward and uses `hack/gooq.yaml` when found. CLI flags take priority over the file. For the full command and flag reference, template details, and generated-file examples, see [cmd/gooq-gen/README.MD](../cmd/gooq-gen/README.MD).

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

## Workflow

1. Run `gooq-gen init` once to scaffold `hack/gooq.yaml` and the templates.
2. Fill `gooq.gen.link` (and `path` if needed) in `hack/gooq.yaml`, or pass `-l` / `-p` on each run; CLI flags take priority.
3. If the schema has sharded tables, run `gooq-gen tables init` once, then edit `groups` in `hack/gooq.tables.yaml`. See [Sharding](sharding.md) for the file format, checks, and ignore rules.
4. After a schema change, run `gooq-gen tables diff` to see added/removed tables, update `hack/gooq.tables.yaml`, then run `gooq-gen tables check`.
5. Run `gooq-gen` (or `gooq-gen -l ... -p ...`) to regenerate `table/` and `model/`.
6. Customize templates under `hack/template/` instead of editing generated files; templates are never overwritten.

Regeneration overwrites the generated files of current tables. Files for tables removed from the database or `hack/gooq.tables.yaml` are not deleted; remove them yourself. `table/gooq_sharding.gen.go` is removed automatically when no sharded groups remain. Write the tenant config before generating when it is used.

A non-sharded table generates:

```text
table/<logical>.table.gen.go    type, fields, constructor, As/Clone
table/<logical>.meta.gen.go     TableMeta
model/<logical>.model.gen.go    scan model
model/<logical>.record.gen.go   write record
```

A sharded table also gets `table/<logical>.sharding.gen.go` (`RegisterXxxSharding`, `Physical`, `ShardBy`). `table/gooq_sharding.gen.go` exists when at least one sharded group is generated.

- `init` creates `hack/gooq.yaml` and `hack/template/table.tmpl`, `meta.tmpl`, `sharding.tmpl`, `register.tmpl`, `model.tmpl`, `record.tmpl` for customization; existing files are never overwritten.
- `-d/--debug` turns on debug logging.
- `-p internal` (the default) writes `internal/table/` and `internal/model/`. The package name is the directory base (`table`, `model`). `table/gooq_sharding.gen.go` is generated only when `hack/gooq.tables.yaml` defines sharded groups.
- Config file: reads `hack/gooq.yaml` under `gooq.gen` for `link` and `path`; CLI options take priority. `gooq.gen.tenant` is read by the CLI and passed into generation. See [Multi-tenancy](tenancy.md). `gooq.tables.check.ignore` lists glob patterns; see [Sharding](sharding.md) for which tables it skips.
- Templates: `<hack>/template/table.tmpl`, `meta.tmpl`, `sharding.tmpl`, `register.tmpl`, `model.tmpl`, and `record.tmpl` take precedence over the embedded templates (delete one to fall back); each run prints every used template's source (`builtin` or the local file path). Templates render structured table and field data; `sharding.tmpl` renders the per-table sharding file, `register.tmpl` renders the package-level `gooq_sharding.gen.go`, and setters, `Assignments`, `ToModel`, and `New<Record>From` all come from `record.tmpl`. The template data fields are listed in [cmd/gooq-gen/README.MD](../cmd/gooq-gen/README.MD); name-conflict, invalid-identifier, and tenant-column checks stay in `gooq-gen` and fail before rendering.
- `-l/--link` database link; `-p/--path` output directory (default `internal`).
- Shard groups: `hack/gooq.tables.yaml`, maintained with `gooq-gen tables init`, `tables check`, and `tables diff`. See [Sharding](sharding.md) for the format and ignore rules.
- `model/<logical>.model.gen.go` defines `UserModel`, a plain struct tagged with `json` and `orm` for `db.Result.Structs` and JSON. `model/<logical>.record.gen.go` defines `UserRecord`, whose fields are `gooq.Property[T]`. `model.NewUserRecord().SetName("john")` marks columns for `ValuesOf`. Nullable columns also get `SetXxxNull`. `ToModel()` copies set values into `UserModel`. `NewUserRecordFrom` marks every column from a `UserModel`.
- Metadata derivation: primary key (`PRI`), auto-increment, soft delete (columns folding to `deletedat` or `deleteat`, such as `deleted_at` / `delete_at`), unique (`UNI`), `LocalType` markers; field naming (`id` → `Id`, matching `gf gen dao` output); a column whose name collides with a generated field or method fails generation and reports the column and the conflicting declaration.
- Built-in connection drivers live in `drivers/mysql`, `drivers/mariadb`, `drivers/tidb`, `drivers/oceanbase`, `drivers/pgsql`, `drivers/gaussdb`, `drivers/dm`, and `drivers/sqlite`. `gooq-gen` imports them. Library code blank-imports the driver it uses (a driver imports its dialect package) or just `dialect/<db>` for offline rendering. Link prefixes are `mysql`, `mariadb`, `tidb`, `oceanbase`, `pgsql`/`postgres`, `gaussdb`, `dm`, and `sqlite`.
