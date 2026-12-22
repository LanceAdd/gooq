[English](README.md) | 简体中文

# gooq

`gooq` 是面向 [GoFrame](https://goframe.org) 的类型安全 SQL 查询 DSL，灵感来自 [jOOQ](https://www.jooq.org/)。

- **类型安全** — `Field[T]` 在编译期携带列类型，`User.Age.Gt(18)` 编译通过，`User.Age.Gt("x")` 直接报错。
- **离线渲染** — `ToSql(dialect)` 在任何环境产出 SQL + 参数，不连库；执行可用标准库或 `gooq/db`。
- **方言感知** — MySQL / MariaDB / TiDB / OceanBase / PostgreSQL / GaussDB / 达梦 / SQLite 各有独立 `dialect/<db>` 包实现 `DialectSpec`；把它导出的 `Spec` 值（如 `mysql.Spec{}`）传给 `ToSql` 或驱动即可。新方言实现 `DialectSpec` 后同样直接传入。连接驱动通过 `db.Register` 单独注册。
- **运行时零猜测** — 软删除自动条件、全列派生来自生成期静态化的 `TableMeta`。INSERT 和 UPDATE 只写被设置过的列。
- **分层子包** — `gooq`（核心：字段/表/表达式语言/渲染契约）、`gooq/db`（连接、事务、扫描）、`gooq/dsl`（查询与 DML 构建器）、`gooq/dialect/<db>`（每库一包：方言规格与函数）；生成代码只依赖 `gooq`。

下文 wiki 中所有示例的渲染输出均来自测试断言，可直接运行验证。

## 安装

需要 Go 1.25 或更高版本。

```bash
go get github.com/lanceadd/gooq@latest
```

驱动包（`github.com/lanceadd/gooq/drivers/<db>`）是独立模块：导入哪个驱动就用 `go get github.com/lanceadd/gooq/drivers/<db>@latest` 添加，或在写入 import 后执行 `go mod tidy`。

## 文档

- [功能](wiki/features.zh_CN.md) — 库能力概览。
- [快速开始](wiki/quick-start.zh_CN.md) — 生成或手写表对象、第一个查询、第一次执行。
- [查询](wiki/select.zh_CN.md) — 条件、JOIN、子查询、分组聚合、集合操作与 CTE、表达式与函数、行锁。
- [写操作](wiki/dml.zh_CN.md) — 插入、更新、删除、Upsert 与 RETURNING。
- [执行](wiki/execution.zh_CN.md) — 读取行、列、单元格、计数与存在性。
- [配置与连接](wiki/configuration.zh_CN.md) — 运行时配置文件、连接组、主从路由、切换 schema、调试日志格式。
- [事务](wiki/transactions.zh_CN.md) — ctx 传播、嵌套保存点、显式事务。
- [缓存](wiki/caching.zh_CN.md) — 缓存适配器与编码、单查询缓存、分页计数缓存。
- [方言](wiki/dialects.zh_CN.md) — 内置方言、自定义 `DialectSpec`、驱动、方言说明。
- [多租户](wiki/tenancy.zh_CN.md) — 租户配置、取值、作用域、租户表连接、写入、缓存、软删除。
- [分片](wiki/sharding.zh_CN.md) — 分片分组、规则与 `ShardBy`、物理表名、分片缓存、约定、创建分片表。
- [gooq-gen（代码生成工具）](wiki/gooq-gen.zh_CN.md) — 生成流程、配置、模板、产物布局。
- [测试](wiki/testing.zh_CN.md) — 包测试与按 build tag 门控的真实库套件。

## License

MIT

gooq 的设计源于 GoFrame gdb 在发展中暴露出的不足，并结合了 [jOOQ](https://www.jooq.org/) 的理念；代码从 GoFrame 中 gdb 的TableFields和sql builder演变而来，现已独立发展。
