package gooq

// ShardingTableMeta 是渲染某张分片表时交给规则的表信息。
// LogicalName 是逻辑表名，例如 user。ShardNames 是生成时代码里记下的物理分表名，供规则自己使用。
// 库不要求 TableName 的返回值落在这份清单里。
type ShardingTableMeta struct {
	LogicalName string
	ShardNames  []string
}

// ShardingRule 按表信息和分片值算出物理表名。
// 返回值是单个未加引号的表名，例如 user_03。库负责加引号。
// schema 仍用 TableMeta 上原来的值，不要写进返回值。
// 同一个规则实例可以赋给多张分片表。实现必须无状态，不要把表名存进规则自己。
type ShardingRule interface {
	TableName(table ShardingTableMeta, value any) (string, error)
}
