[English](quick-start.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 快速开始

需要 Go 1.25 或更高版本。先添加模块：

```bash
go get github.com/lanceadd/gooq@latest
```

驱动包（`github.com/lanceadd/gooq/drivers/<db>`）是独立模块：导入哪个驱动就用 `go get github.com/lanceadd/gooq/drivers/<db>@latest` 添加，或在写入 import 后执行 `go mod tidy`。

## 1. 生成表对象

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest
gooq-gen init                                       # 可选：初始化 hack/gooq.yaml + 模板
gooq-gen -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
```

一次生成所有表的 gooq 类型化表对象（`table/`）和 `model/`；存在 `hack/gooq.tables.yaml` 时，只生成其中列出的分组。每张逻辑表生成 `table/user.table.gen.go`（类型和辅助方法）、`table/user.meta.gen.go`（`TableMeta`）、`model/user.model.gen.go`（`UserModel`）和 `model/user.record.gen.go`（`UserRecord`）。分片表还会生成 `table/user.sharding.gen.go` 和 `table/user.sharding.custom.go`（规则骨架，仅首次生成）。`gooq-gen` 也可不传命令行参数，改为从 `hack/gooq.yaml` 的 `gooq.gen` 节点读取配置。详细配置和分片分组见 [gooq-gen](gooq-gen.zh_CN.md) 章节。

## 2. 手写表对象

下面是手写示例。生成产物会把类型和元数据拆到 `table/user.table.gen.go` 和 `table/user.meta.gen.go`，完整布局见 [gooq-gen](gooq-gen.zh_CN.md)。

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

## 3. 第一个查询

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

## 4. 执行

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
