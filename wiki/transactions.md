[English](transactions.md) | [简体中文](transactions.zh_CN.md) · [Back to index](../README.md)

# Transactions

`Transaction` puts the tx into ctx. Queries inside the callback join it:

```go
database, err := db.Instance()
err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
    _, err = dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).Exec(ctx)
    return err
})
```

A transaction is taken from ctx and joins only the pool that started it. Another registered group, another `Open`, and a `Schema` that opened its own pool do not use that transaction and do not fail because it is present. `Master`, `Slave`, `WithRoute`, and a `Schema` that keeps the shared pool still join.

Concurrent requests may share one DB; each transaction lives in its own ctx. Do not hand a transactional ctx or `Tx` to another request, and do not run one `Tx` concurrently. `dsl Tx(tx)` runs that statement on the given connection; otherwise it still joins from ctx.
