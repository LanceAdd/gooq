[English](execution.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 执行

```go
// 查询填进结构体切片。不写 DB 时走默认组。
var users []model.UserModel
rows, err := dsl.Select(User.AllFields()).From(User).
    Where(User.Age.Gt(18)).Order(User.Id.Desc()).Limit(10).
    Rows(ctx)
err = rows.Structs(&users)

var count int64
err = dsl.Select(mysql.Count(User.Id)).From(User).Value(ctx, &count)

// 单列。time.Time 和 sql.Null* 是单元格，用 Value 或 Column。
// 一行结构体用 Row 再 db.Record.Struct。
var created time.Time
err = dsl.Select(User.CreatedAt).From(User).Where(User.Id.Eq(1)).Value(ctx, &created)
var names []string
err = dsl.Select(User.Name).From(User).Column(ctx, &names)

// 写操作。
_, err = dsl.Insert(User).ValuesOf(model.NewUserRecord().SetName("john")).Exec(ctx)
_, err = dsl.Update(User).Set(User.Status, "vip").Where(User.Id.Eq(1)).Exec(ctx)

// Count 统计去掉分页和排序后的结果行数。DISTINCT、分组或集合操作套子查询再 COUNT(*)。
// Exists 判断这批行是否至少有一行：选择列表换成 1，同样去掉分页和排序。
// 达梦是 SELECT COUNT(*) FROM (SELECT 1 ...) WHERE ROWNUM = 1，其他方言是 SELECT EXISTS (SELECT 1 ...)。
// Value 和 Column 要求恰好一列，RETURNING 也一样。Row 和 Value 在没有 Limit 时补 LIMIT 1；Limit 大于 1 时返回错误。
total, err := dsl.SelectFrom(User).Where(User.Status.Eq("vip")).Count(ctx)
exists, err := dsl.Select(User.Id).From(User).Where(User.Account.Eq("x")).Exists(ctx)

// 行级类型化读取：类型 T 在编译期被消费。
row, err := dsl.Select(User.Id, User.Name, User.Age).From(User).
    Where(User.Name.Eq("john")).Row(ctx)
id := db.Get(row, User.Id)      // int64
name := db.Get(row, User.Name)  // string
```

执行时绑定 `DB(name)` 或默认配置组，并加入 ctx 里的事务。见 [配置与连接](configuration.zh_CN.md) 和 [事务](transactions.zh_CN.md)。
