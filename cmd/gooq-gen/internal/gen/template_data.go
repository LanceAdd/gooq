package gen

const (
	gooqImportPath = "github.com/lanceadd/gooq"
)

// TableData 是 table/ 包下模板的渲染数据（每张逻辑表一份）。
type TableData struct {
	Package    string
	GooqRef    string   // 引用 gooq 包的前缀："gooq."；输出包本身是 gooq 时为空
	GooqImport string   // gooq 包的 import path；输出包本身是 gooq 时为空
	Imports    []string // 字段类型需要的额外 import
	TableName  string
	GoName     string
	Schema     string
	Sharding   bool
	Shards     []string
	Fields     []TableField
}

// TableField 是 table/ 包下模板的单个字段数据。
type TableField struct {
	Column        string
	GoName        string
	GoType        string
	LocalType     string // 带包前缀的 LocalType 表达式
	Primary       bool
	AutoIncrement bool
	Unique        bool
	SoftDelete    bool
	Tenant        bool
}

// ModelData 是 model/ 包下模板的渲染数据（每张逻辑表一份）。
type ModelData struct {
	Package    string
	GooqImport string
	Imports    []string
	TableName  string
	ModelType  string
	RecordType string
	Fields     []ModelField
}

// ModelField 是 model/ 包下模板的单个字段数据。
type ModelField struct {
	Column    string
	GoName    string
	GoType    string // record 属性与 setter 参数的类型
	FieldType string // model 结构体字段类型；可空列为指针
	JSONName  string
	Tag       string
	Nullable  bool
}

// ShardingRegisterData 是包级 gooq_sharding.gen.go 的渲染数据。
type ShardingRegisterData struct {
	Package    string
	GooqRef    string
	GooqImport string
	Tables     []ShardingTable
}

// ShardingTable 是 gooq_sharding.gen.go 里需要注册分片规则的一张表。
type ShardingTable struct {
	Logical string
	GoName  string
}
