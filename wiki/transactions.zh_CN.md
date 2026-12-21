[English](transactions.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 事务

`Transaction` 把事务放进 ctx，回调里的查询会自动加入：

```go
database, err := db.Instance()
err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
    _, err = dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).Exec(ctx)
    return err
})
```

事务从 ctx 读取，只加入开启它的连接池。别的已注册组、另一次 `Open`、以及 `Schema` 另开的池都不使用该事务，也不因此失败。共用池的 `Master`、`Slave`、`WithRoute` 和会话语句为空的 `Schema` 仍加入。

多个请求可以共用同一个 DB，事务在各自的 ctx 里。不要把带事务的 ctx 或 `Tx` 交给另一个请求，也不要让同一个 `Tx` 并发执行。`dsl Tx(tx)` 让这一条语句走传入的连接；不调用时仍从 ctx 加入。
