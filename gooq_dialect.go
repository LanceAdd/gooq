package gooq

// Dialect 是渲染方言的名字。内置方言由 dialect/<name> 包的 Spec 实现提供（如 mysql.Spec{}）。
type Dialect string

// DialectSpec 是一种数据库的 SQL 渲染契约。
// 内置方言在各自 dialect/<name> 包里，以 Spec 值（如 mysql.Spec{}）传给 ToSql 或驱动。
// 新方言实现本接口后直接传入，无需注册。语句按结构化类型交给方言，由方言决定子句顺序并按渲染顺序追加参数。
// 日期、聚合等函数由各 dialect/<name> 包导出，不在本接口里。
type DialectSpec interface {
	// Name 返回方言名，与 Dialect 常量一致。
	Name() Dialect
	// Quote 按该方言的标识符引号包裹名字。
	Quote(ident string) string
	// Placeholder 返回第 n 个参数的占位符，n 从 1 开始。
	Placeholder(n int) string
	// CastType 返回 CAST 的目标类型名。
	CastType(localType LocalType) string
	// QuoteLiteral 按该方言转义字符串字面量，结果含两端引号。
	// MySQL 同时转义反斜杠和单引号，对应默认 sql_mode（反斜杠是转义符）。
	// NO_BACKSLASH_ESCAPES 打开时反斜杠是普通字符，这里仍会加倍，从而多写出一个反斜杠。
	// PostgreSQL 和 SQLite 只把单引号加倍。PostgreSQL 默认 standard_conforming_strings=on，反斜杠不再加倍。
	QuoteLiteral(s string) string
	// RenderExcluded 渲染冲突更新里本次插入的列值。
	// MySQL 和 GaussDB 返回 VALUES(quoted)。PostgreSQL 和 SQLite 返回 EXCLUDED.quoted。
	// 达梦返回 MERGE 源表别名 T2 的引用。列名引用不会失败，所以只返回字符串。
	RenderExcluded(rc *RenderContext, column string) string
	// RenderSelect 渲染 SELECT。子句顺序由方言决定，表达式按渲染顺序追加参数。
	RenderSelect(rc *RenderContext, stmt SelectStatement) (string, error)
	// RenderInsert 渲染 INSERT（值形式、INSERT ... SELECT 形式和冲突动作由方言决定形状）。
	RenderInsert(rc *RenderContext, stmt InsertStatement) (string, error)
	// RenderUpdate 渲染 UPDATE。joins 为空时只更新目标表。
	RenderUpdate(rc *RenderContext, stmt UpdateStatement) (string, error)
	// RenderDelete 渲染 DELETE。joins 为空时只删除目标表。
	RenderDelete(rc *RenderContext, stmt DeleteStatement) (string, error)
	// RenderExists 渲染存在性查询。标准形状是 SELECT EXISTS (...)，达梦改用 COUNT 与 ROWNUM。
	RenderExists(rc *RenderContext, stmt SelectStatement) (string, error)
}

// TableLikeRenderer 由支持复制表结构的方言实现。没实现表示不支持 CREATE TABLE LIKE。
type TableLikeRenderer interface {
	RenderCreateTableLike(rc *RenderContext, template, target string) (string, error)
}

// FoldIdent 由把大小写不同的标识符当成同一列的方言实现。
// 没实现时按精确字符串比较。
type FoldIdent interface {
	FoldIdent() bool
}

// UpsertConflictTarget 由 upsert 使用显式冲突目标（ON CONFLICT 或 MERGE）的方言实现。
// 不读冲突目标的方言不实现，或返回 false。
type UpsertConflictTarget interface {
	UpsertConflictTarget() bool
}

// ReleaseSavepoint 由声明是否支持 RELEASE SAVEPOINT 的方言实现。
// 没实现时按支持处理；返回 false 时嵌套事务提交保留保存点，由外层事务释放。
type ReleaseSavepoint interface {
	ReleaseSavepoint() bool
}
