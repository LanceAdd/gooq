[English](caching.md) | 简体中文 · [返回目录](../README.zh_CN.md)

# 缓存

```go
// 全局注入缓存适配器（如 gredis 实现）。
dsl.SetCacheAdapter(redisAdapter)
dsl.SetHashCacheAdapter(redisHashAdapter)
// 缓存值默认是 JSON。SetCacheCodec 换成别的实现，整个进程共用。
// Row 和 Rows 命中后的数字、时间类型由这个实现决定。JSON 下整数是 json.Number，时间是 RFC3339 字符串。
dsl.SetCacheCodec(codec)

// 单查询缓存：Value、Column、Row、Rows、Count、Exists 走缓存。
// Cache() 无参或零值 option 不开启；自定义 Name 固定 key（便于手动失效）。
// 参数 key 带类型名，int64(1) 与 "1" 不会共用一把 key。
// 自动生成的 key 含实际执行的配置组名。省略 DB() 时用当前默认组。自定义 Name 不加组名。
rows, err := dsl.Select(User.AllFields()).From(User).
    Cache(dsl.CacheOption{Duration: time.Minute}).
    Rows(ctx)

// 复合查询：count 先行、rows 后查，count=0 短路不查 rows。
rows, total, err := dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    Page(1, 10).RowsAndCount(ctx)

// PageCache 把带总数的分页缓存成一条 hash 记录（field 为 "count" 与 "rows"）。
// 用于 RowsAndCount、StructsAndCount、ColumnAndCount。
// 需要 SetHashCacheAdapter。key 由总数 SQL 和当前页 SQL 连同参数一起哈希，
// 选择列、条件、排序或页码不同都会得到不同的 key。
// RowsField/CountField 可覆盖 field 名；Force 开启后 count=0 也会缓存（默认跳过空结果）。
rows, total, err = dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    PageCache(dsl.CacheOption{Duration: time.Minute}).
    Page(1, 10).RowsAndCount(ctx)

// StructsAndCount 把当前页填进结构体切片并返回总数。
// 内部是 RowsAndCount 再 Result.Structs，并共用这份分页缓存。
var vips []User
total, err = dsl.SelectFrom(User).Where(User.Status.Eq("vip")).
    Order(User.Id.Desc()).
    PageCache(dsl.CacheOption{Duration: time.Minute}).
    Page(1, 10).StructsAndCount(ctx, &vips)
```
