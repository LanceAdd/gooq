[English](features.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 功能

**查询构建**
- 离线渲染：`ToSql(dialect)` 不连库产出 SQL 和参数；执行是独立一层。
- 类型化字段与条件：`Field[T]` 运算符、`IN` / `BETWEEN` / `LIKE` / `IS NULL`、表达式比较、`AND` / `OR` / `NOT` 链、`EXISTS`。
- SELECT：JOIN（含 LATERAL）、自连接、派生表、相关子查询、CTE / 递归 CTE、`UNION` / `INTERSECT` / `EXCEPT`。
- 分组与排序：`ROLLUP` / `CUBE` / `GROUPING SETS`、`HAVING`、`DISTINCT`、按表达式排序、`LIMIT` / `OFFSET` / `Page`。
- 行锁：`FOR UPDATE`、共享锁、`SKIP LOCKED`、`NOWAIT`（方言支持时）。
- 表达式：算术、`CASE`、`CAST`、带参数的 `Raw`、自定义 `Expression` 节点。
- 函数（`dialect/<db>`）：字符串、数学、日期、聚合、窗口、`FILTER`、`GROUP_CONCAT`、日期格式化。每个方言包为本库导出函数，有原生同名函数的按本库函数命名（如 `mysql.Count`、`mysql.DateFormat`、`pgsql.ToChar`、`pgsql.StringAgg`、`dm.ListAgg`、`sqlite.Strftime`）；没有原生函数的日期加减 helper（`DateAdd`、`DateDiff`）按方言渲染 SQL。

**DML**
- INSERT：位置值、生成记录、分批提交、`INSERT ... SELECT`。
- Upsert：`ON DUPLICATE KEY`、`ON CONFLICT`、`MERGE`、`DoNothing`、`Excluded`。
- UPDATE：链式 `Set`、map `Data`、生成记录、表达式值、多表 JOIN。
- DELETE：软删改写、`Unscoped()` 硬删、按主键批量删除。
- 支持的方言可用 `RETURNING`；不支持的组合在产出 SQL 前报错。

**执行与数据库**
- 读取：`Rows`、`Structs`、`Row`、`Value`、`Column`、`Count`、`Exists`、带计数的分页读取。
- 配置组、主从路由与权重、`DB(name)`、`Master()`、`Slave()`、`Schema()`。
- 事务：ctx 传播、嵌套保存点、七种传播行为、显式 `Tx(tx)`。
- 调试 SQL 日志、dry run、预编译语句、OpenTelemetry span。
- 结果映射：有序 `Result`、按列名索引的 `Record`、类型化单元格（`db.Get` / `db.Value` / `db.Assign`）、`orm` 标签、`sql.Scanner` / `time.Time` 单元格。

**内置策略**
- 软删除：来自 `TableMeta` 的自动条件、JOIN 感知、删除自动改写。
- 行级多租户：自动条件、ctx 或语句级值、作用域内 `UnTenant()`、写入与冲突目标检查。
- 分片：注入 `ShardingRule`、表级或查询级 `ShardBy`、`Physical()`、作用域隔离、缺分片值报错、`CreateTableLike` 动态建分片。
- 缓存：单查询缓存和分页计数缓存、可插拔适配器与编码、按配置组区分 key。
- 校验：构建期错误、方言能力检查、不支持的功能在执行前失败。

**方言与工具**
- 内置 MySQL、MariaDB、TiDB、OceanBase、PostgreSQL、GaussDB、达梦、SQLite 八种方言，分别在各 `dialect/<db>` 包中；支持自定义 `DialectSpec` 和可选能力接口。
- 内置对应驱动且各自返回同方言包的 `Spec`，空导入驱动同时提供连接与方言；支持自定义 `db.Driver` 注册。
- `gooq-gen`：类型化 table/model、自定义模板、分片分组、租户列、`tables init/check/diff`、动态分片忽略规则。
