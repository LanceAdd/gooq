[English](dialects.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 方言

| 方言 | 占位符 | 引号 | 分页 |
| --- | --- | --- | --- |
| mysql、mariadb、tidb、oceanbase | `?` | `` ` `` | LIMIT |
| pgsql、gaussdb | `$n` | `"` | LIMIT |
| sqlite | `?` | `"` | LIMIT |
| dm | `?` | `"`（大写） | LIMIT |

每个数据库在 `dialect/` 下有独立包（如 `dialect/mysql`，包名 `mysql`）。把它的 `Spec` 值传给 `ToSql`（`ToSql(mysql.Spec{})`）或驱动，没有全局方言注册表。每个方言包导出 `Dialect` 名字常量、`Spec` 和本库函数，有原生同名函数的按本库函数命名。各方言包互相独立，不导入其他方言包。

## 自定义方言

- 自定义方言实现 `DialectSpec`，把实现值传给 `ToSql`（或从自定义 `db.Driver` 返回）。nil 或没有名字的方言实现报 `dialect is required`。
- `DialectSpec` 渲染结构化语句：`RenderSelect`、`RenderInsert`、`RenderUpdate`、`RenderDelete`、`RenderExists` 接收 `gooq` 包里的语句值（`SelectStatement`、`InsertStatement`、`UpdateStatement`、`DeleteStatement`、`UpsertClause`、`JoinClause`、`Assignment`、`Value`）。方言自己决定子句顺序、支持性校验和错误文案，并在渲染到哪个位置时就调 `rc.AddArg` 追加哪个参数。表达式是数据节点，通过 `rc.Render(expr)` 渲染；表引用是 `TableRef` 值，通过 `rc.RenderTable(ref)` 渲染（解析后的名字已带分片物理名、schema 和别名；派生表渲染成 `(子查询) AS 别名`）；嵌套 SELECT 是 `*SelectStatement` 值，通过 `rc.RenderQuery(stmt)` 渲染，不带外层括号。`Where` 和连接 `On` 的元素已经是成形操作数：方言只渲染非空项并用 `AND` 连接，不再额外加括号。`RenderContext` 只携带方言、参数和第一个渲染错误；租户作用域与分片物理名在 `dsl` 构建语句时算死。
- `RenderExcluded` 渲染冲突更新里的 `Excluded(...)`；`CastType`、`Quote`、`Placeholder`、`QuoteLiteral` 分别处理类型、标识符、占位符和字符串字面量。函数由各方言包作为普通函数导出，不在 `DialectSpec` 里：原生函数保留本库函数名（如 `DATE_FORMAT`、`TO_CHAR`、`STRFTIME`、`GROUP_CONCAT`、`STRING_AGG`、`LISTAGG`、`IFNULL`、`NVL`、`ROUND`），没有原生函数的日期加减 helper 按方言渲染 SQL。SQLite 的 upsert 使用 `ON CONFLICT`。
- 可选能力是 `gooq` 包里的接口，方言按需要实现：
  - `gooq.FoldIdent`：标识符比较不区分大小写；租户写校验会用到。
  - `gooq.UpsertConflictTarget`：upsert 使用显式冲突目标（`ON CONFLICT` 或 `MERGE`）。不实现或返回 false 就跳过租户冲突目标检查。
  - `gooq.ReleaseSavepoint`：数据库没有 `RELEASE SAVEPOINT` 时返回 false；嵌套事务提交会保留保存点，由外层事务释放。不实现按支持处理。
  - `gooq.TableLikeRenderer`：支持 `CreateTableLike`（`CREATE TABLE LIKE`）。
- 表别名、列别名和函数别名都走 `Quote`。`numeric` / `decimal` 生成 `string`。PostgreSQL 数组按元素类型生成切片。

## 驱动

- 打开连接需要空白导入对应驱动包（`drivers/mysql`、`drivers/mariadb`、`drivers/tidb`、`drivers/oceanbase`、`drivers/pgsql`、`drivers/gaussdb`、`drivers/dm`、`drivers/sqlite`）。驱动在 `init` 里调用 `db.Register` 并导入同方言包，所以空导入驱动会同时提供连接与方言；离线渲染只需要 `dialect/<db>` 包。`gooq-gen` 会导入这些驱动。
- 自定义驱动实现 `db.Driver` 并用 `db.Register` 注册。`ApplySession(dsn, cfg)` 把会话参数写进 DSN，无法写入时返回错误；打开连接会直接失败，不会用未修改的 DSN 继续。

## 方言说明

- MariaDB、TiDB 和 OceanBase 使用 MySQL 协议，语句形状与 MySQL 相同。MariaDB 从 `information_schema` 读列，因此 `longtext` 加上 `json_valid` 检查的 JSON 列会标成 `json`。`LockInShareMode` 在 TiDB 上默认报错；打开 `tidb_enable_noop_functions` 后语句能执行，但不会加共享锁。`LockForUpdate` 正常。
- GaussDB 指 openGauss。引号、占位符、行锁、`RETURNING`、删除和更新跟随 PostgreSQL。`DATE_ADD` 写成间隔乘法，不用 `make_interval`。冲突更新是 `ON DUPLICATE KEY UPDATE`，本次插入值写成 `VALUES(col)`。GaussDB 没有 `ON CONFLICT DO NOTHING`，`DoNothing` 返回错误。`database/sql` 的驱动名是 `opengauss`。
- 达梦（`dm`）：
  - 把标识符渲染成大写双引号，对上未加引号建表时折成大写的名字。
  - 冲突插入写成 `MERGE`，必须给出 `OnConflictKey`，冲突列还要出现在插入列里。`DoNothing` 只在未匹配时插入。
  - 没有 `RETURNING`，也没有 `RELEASE SAVEPOINT`；嵌套事务提交时保留保存点，由外层事务结束或同名保存点覆盖。
  - `Exists` 写成 `SELECT COUNT(*) FROM (子查询) WHERE ROWNUM = 1`。函数使用 `Nvl`、`ListAgg`、`ToChar`、`Sysdate`、`DateAdd(unit, count, date)`、`DateDiff(unit, start, end)`。
  - `time.Time` 绑成时间字符串，零值写成 `NULL`。配置里的 IANA 时区换成分钟偏移，超出 ±12 小时会失败。
  - 带连接的 `DELETE` 和带外连接的 `UPDATE` 返回错误。自增列不会标成 `AutoIncrement`。
  - `database/sql` 的驱动名是 `dm`。链接示例：`dm:SYSDBA:SYSDBA001@tcp(127.0.0.1:5236)/SYSDBA`。
- 带 schema 的表渲染 `schema.table.column` 三级限定（别名遮蔽 schema）；gooq-gen 仅对 PG 填充 schema（`current_schema()`）。
- PostgreSQL 16 起可用 `STRING_AGG(DISTINCT ...)`。JSON 聚合使用 `JsonAgg` / `JsonObjectAgg`（`JSON_AGG` / `JSON_OBJECT_AGG`）。
