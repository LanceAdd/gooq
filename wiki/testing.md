[English](testing.md) | [简体中文](testing.zh_CN.md) · [Back to index](../README.md)

# Testing

```bash
go test ./... -count=1                  # root module: rendering, dsl, db, dialect
cd tests && go test ./... -count=1      # db/dsl tests that use the sqlite driver
cd cmd/gooq-gen && go test ./...        # gooq-gen end-to-end (sqlite)

# Live driver suites are behind build tags and read the link from an env var.
cd drivers/mysql && GOOQ_MYSQL_LINK="mysql:root:pass@tcp(127.0.0.1:3306)/test" go test -tags mysql ./...
cd drivers/pgsql && GOOQ_PG_LINK="pgsql:postgres:postgres@tcp(127.0.0.1:5432)/test" go test -tags pgsql ./...
```

Tags and env vars: `mysql`/`GOOQ_MYSQL_LINK`, `mariadb`/`GOOQ_MARIADB_LINK`, `tidb`/`GOOQ_TIDB_LINK`, `oceanbase`/`GOOQ_OB_LINK`, `pgsql`/`GOOQ_PG_LINK`, `gaussdb`/`GOOQ_GAUSSDB_LINK`, `dm`/`GOOQ_DM_LINK`.
