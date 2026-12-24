[English](gooq-gen.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# gooq-gen（代码生成工具）

```bash
go install github.com/lanceadd/gooq/cmd/gooq-gen@latest             # 安装已发布版本
# 或在仓库目录内运行：
cd cmd/gooq-gen && go run . init                                    # 初始化 hack/gooq.yaml + hack/template/{table,meta,sharding,register,model,record}.tmpl
cd cmd/gooq-gen && go run . -l "mysql:root:pass@tcp(127.0.0.1:3306)/db" -p internal
cd cmd/gooq-gen && go run . -l "sqlite::@file(./test.db)"            # SQLite 示例
```

`gooq-gen` 从当前目录向上查找 `hack` 目录，找到后使用 `hack/gooq.yaml`。命令行参数优先于文件配置。完整的命令、参数、模板和产物示例见 [cmd/gooq-gen/README.zh_CN.MD](../cmd/gooq-gen/README.zh_CN.MD)。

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

## 使用流程

1. 执行一次 `gooq-gen init`，生成 `hack/gooq.yaml` 和模板。
2. 在 `hack/gooq.yaml` 里填 `gooq.gen.link`（需要时再填 `path`），或每次运行用 `-l` / `-p` 传入；命令行参数优先。
3. 有分表时，先执行一次 `gooq-gen tables init`，再编辑 `hack/gooq.tables.yaml` 的 `groups`。文件格式、校验和 ignore 规则见 [分片](sharding.zh_CN.md)。
4. schema 变更后，先跑 `gooq-gen tables diff` 查看新增/删除的表，更新 `hack/gooq.tables.yaml`，再跑 `gooq-gen tables check`。
5. 执行 `gooq-gen`（或 `gooq-gen -l ... -p ...`）重新生成 `table/` 和 `model/`。
6. 定制模板写在 `hack/template/`，不要手改生成文件；模板不会被覆盖。

重新生成会覆盖当前表的生成文件。库里或 `hack/gooq.tables.yaml` 里已删除的表，旧文件不会自动删除，需要手工清理。没有分片组时 `table/gooq_sharding.gen.go` 会自动删除。使用租户时，先生成配置再运行。

非分片表生成：

```text
table/<逻辑表>.table.gen.go    类型、字段、构造、As/Clone
table/<逻辑表>.meta.gen.go     TableMeta
model/<逻辑表>.model.gen.go    扫描模型
model/<逻辑表>.record.gen.go   写入记录
```

分片表额外生成 `table/<逻辑表>.sharding.gen.go`（`RegisterXxxSharding`、`Physical`、`ShardBy`）；存在分片组时才生成 `table/gooq_sharding.gen.go`。

- `init` 生成 `hack/gooq.yaml`，以及 `hack/template/table.tmpl`、`meta.tmpl`、`sharding.tmpl`、`register.tmpl`、`model.tmpl`、`record.tmpl`；已存在的文件不覆盖。
- `-d/--debug` 打开调试日志。
- `-p internal`（默认值）会生成 `internal/table/` 和 `internal/model/`；包名取目录名（`table`、`model`）。只有 `hack/gooq.tables.yaml` 配置了分片组时才生成 `table/gooq_sharding.gen.go`。
- 配置文件：从 `hack/gooq.yaml` 的 `gooq.gen` 读取 `link` 和 `path`；命令行参数优先。`gooq.gen.tenant` 由 CLI 读出后传给生成。见[多租户](tenancy.zh_CN.md)。`gooq.tables.check.ignore` 是通配符列表，跳过哪些表见 [分片](sharding.zh_CN.md)。
- 模板：`<hack>/template/table.tmpl`、`meta.tmpl`、`sharding.tmpl`、`register.tmpl`、`model.tmpl`、`record.tmpl` 优先于内置模板（删除其中一个即回退内置）；每次运行打印用到的模板来源（`builtin` 或本地文件路径）。模板渲染结构化的表与字段数据；`sharding.tmpl` 生成单表分片文件，`register.tmpl` 生成包级 `gooq_sharding.gen.go`，setter、`Assignments`、`ToModel`、`New<Record>From` 都由 `record.tmpl` 渲染。模板数据字段见 [cmd/gooq-gen/README.zh_CN.MD](../cmd/gooq-gen/README.zh_CN.MD)；字段名冲突、非法标识符和租户列校验仍在 `gooq-gen` 里，渲染前失败。
- `-l/--link` 数据库连接；`-p/--path` 输出目录（默认 `internal`）。
- 分片分组在 `hack/gooq.tables.yaml`，用 `gooq-gen tables init`、`tables check`、`tables diff` 维护；文件格式和 ignore 规则见 [分片](sharding.zh_CN.md)。
- `model/<逻辑表>.model.gen.go` 定义 `UserModel`，是带 `json`、`orm` 标签的普通结构体，给 `db.Result.Structs` 和 JSON 用。`model/<逻辑表>.record.gen.go` 定义 `UserRecord`，字段是 `gooq.Property[T]`。`model.NewUserRecord().SetName("john")` 标记要写入的列，交给 `ValuesOf`。可空列另外生成 `SetXxxNull`。`ToModel()` 把已设置的值抄进 `UserModel`。`NewUserRecordFrom` 把 `UserModel` 的每一列做成全量快照。
- 元数据推导：主键（`PRI`）、自增（`auto_increment`）、软删（列名折叠后为 `deletedat` 或 `deleteat`，例如 `deleted_at` / `delete_at`）、唯一（`UNI`）、`LocalType` 标记；字段命名（`id` → `Id`，与 `gf gen dao` 产物一致）；与即将生成的字段或方法同名时，生成失败并写出原列名和冲突声明。
- 内置连接驱动在 `drivers/mysql`、`drivers/mariadb`、`drivers/tidb`、`drivers/oceanbase`、`drivers/pgsql`、`drivers/gaussdb`、`drivers/dm`、`drivers/sqlite`。`gooq-gen` 会导入它们；库代码按需空白导入驱动（驱动自带同方言包）或 `dialect/<db>`。链接前缀分别是 `mysql`、`mariadb`、`tidb`、`oceanbase`、`pgsql`/`postgres`、`gaussdb`、`dm`、`sqlite`。
