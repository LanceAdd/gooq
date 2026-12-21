[English](configuration.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 配置与连接

`DB("orders")` 使用该配置组。不写 `DB` 时走默认组。`LoadConfig` 通过 gcfg 读取 `gooq.database`、`gooq.defaultGroup` 和 `gooq.logger`。运行时只读取名为 `gooq` 的配置文件，例如 `gooq.yaml`，不读取 `config.yaml`。

`database` 是配置组列表：`name` 是组名，`endpoints` 是这一组的主从节点。只有一组时可以不写 `name`，加载后记成 `default`。多于一组时每组都要写 `name`。`defaultGroup` 选择不写组名时使用的组，必须是本次文件里的组名；不写时是 `default`。

组内有从库时读走从库，写和 `BEGIN` 走主库。`Master()` / `Slave()` 强制指定。`SetDebug` 打印 SQL，`SetDryRun` 跳过执行，`Prepare` 预处理语句，`Schema` 切换 MySQL 库名或 PostgreSQL search_path。

`SetSQLFormat` 选择 debug 日志里的参数展示方式。`args` 是默认值：SQL 原样输出，下面按编号列参数。`inline` 把参数写回 SQL。inline 只用于阅读：不保证可以直接执行，参数值会写进日志，字符串字面量或原始 SQL 里的占位符不会被识别。需要可执行的 SQL 用 `ToSql`。配置文件里对应 `gooq.logger.sqlFormat`。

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
