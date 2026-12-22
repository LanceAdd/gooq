[English](testing.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 测试

```bash
go test ./... -count=1                  # 主模块：渲染、dsl、db、方言
cd tests && go test ./... -count=1      # 依赖 sqlite 驱动的 db/dsl 测试
cd cmd/gooq-gen && go test ./...        # gooq-gen 端到端（sqlite）

# 真实库套件按 build tag + 环境变量门控
cd drivers/mysql && GOOQ_MYSQL_LINK="mysql:root:pass@tcp(127.0.0.1:3306)/test" go test -tags mysql ./...
cd drivers/pgsql && GOOQ_PG_LINK="pgsql:postgres:postgres@tcp(127.0.0.1:5432)/test" go test -tags pgsql ./...
```

tag 和环境变量：`mysql`/`GOOQ_MYSQL_LINK`、`mariadb`/`GOOQ_MARIADB_LINK`、`tidb`/`GOOQ_TIDB_LINK`、`oceanbase`/`GOOQ_OB_LINK`、`pgsql`/`GOOQ_PG_LINK`、`gaussdb`/`GOOQ_GAUSSDB_LINK`、`dm`/`GOOQ_DM_LINK`。
