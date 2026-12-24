[English](quick-start.md) | [简体中文](quick-start.zh_CN.md) · [Back to index](../README.md)

# Quick Start

Requires Go 1.25 or newer. Add the module with:

```bash
go get github.com/lanceadd/gooq@latest
```

Driver packages (`github.com/lanceadd/gooq/drivers/<db>`) are separate modules: add the one you import with `go get github.com/lanceadd/gooq/drivers/<db>@latest`, or run `go mod tidy` after adding the import.

## 1. Generate table objects

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest
gooq-gen init                                       # optional: scaffold hack/gooq.yaml + templates
gooq-gen -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
```

Generates typed gooq table objects (`table/`) and `model/` for all tables in one shot, or for the groups listed in `hack/gooq.tables.yaml` when that file exists. Each logical table produces `table/user.table.gen.go` (type and helpers), `table/user.meta.gen.go` (`TableMeta`), `model/user.model.gen.go` (`UserModel`), and `model/user.record.gen.go` (`UserRecord`). A sharded table also gets `table/user.sharding.gen.go`; `table/gooq_sharding.gen.go` is written when any sharded group exists. `gooq-gen` can also read `hack/gooq.yaml` under the `gooq.gen` node instead of CLI options. See [gooq-gen](gooq-gen.md) for configuration, sharding groups, and tenant settings.

## 2. Hand-write a table object

This example is hand-written. Generated output splits the type and metadata into `table/user.table.gen.go` and `table/user.meta.gen.go`; see [gooq-gen](gooq-gen.md) for the generated layout.

```go
type UserTable struct {
    *gooq.TableBase
    Id        gooq.Field[int64]
    Name      gooq.Field[string]
    Age       gooq.Field[int]
    Status    gooq.Field[string]
    CreatedAt gooq.Field[time.Time]
    DeletedAt gooq.Field[time.Time] // flagged as soft-delete column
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

// Constructor pattern: fields bind to the instance via NewFieldAt,
// so As/Clone are one-line reconstructions.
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

var User = newUserTable() // package-level table object

func (t *UserTable) As(alias string) *UserTable    { return newUserTable(alias) } // JOINs / self-joins
func (t *UserTable) Clone() *UserTable             { return newUserTable() }
```

## 3. First query

```go
import (
    "github.com/lanceadd/gooq"               // core: Field/Table/Expression
    "github.com/lanceadd/gooq/dialect/mysql" // dialect: SQL rendering and functions
    "github.com/lanceadd/gooq/dsl"           // builders: Select/Insert/Update/Delete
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

`deleted_at IS NULL` appears automatically — the soft-delete condition comes from `TableMeta`, no manual filtering. `ToSql` takes the dialect implementation explicitly (`mysql.Spec{}`); passing none returns an error.

## 4. Execute

```go
import (
    "github.com/lanceadd/gooq/db"
    _ "github.com/lanceadd/gooq/drivers/mysql" // includes dialect/mysql; pgsql, sqlite: drivers/pgsql, drivers/sqlite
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
