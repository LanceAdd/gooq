package gooq

// Dialect 是渲染方言的名字。内置方言由 dialect/<name> 包的 Spec 实现提供（如 mysql.Spec{}）。
type Dialect string

const (
	GroupRollup       = "ROLLUP"
	GroupCube         = "CUBE"
	GroupGroupingSets = "GROUPING SETS"
)

// RowLockWait 是行锁的等待策略。零值表示数据库默认的等待。
// 方言实现 RenderRowLockWait 才支持。没实现时 ToSql 失败，不把子句丢掉。
type RowLockWait string

const (
	// RowLockSkipLocked 跳过已被锁住的行。
	RowLockSkipLocked RowLockWait = "SKIP LOCKED"
	// RowLockNoWait 遇到锁立刻失败，不等待。
	RowLockNoWait RowLockWait = "NOWAIT"
)

// RowLockWaitSQL 返回等待策略的 SQL 关键字。
func RowLockWaitSQL(wait RowLockWait) string {
	switch wait {
	case RowLockSkipLocked, RowLockNoWait:
		return string(wait)
	default:
		return ""
	}
}

// UpsertClause 是 INSERT 冲突动作。方言决定把它渲染成 INSERT IGNORE、ON DUPLICATE KEY、ON CONFLICT 或 MERGE。
type UpsertClause struct {
	// DoNothing 为 true 时冲突不更新。
	DoNothing bool
	// ConflictCols 是冲突目标列。PostgreSQL 和 SQLite 会写进 ON CONFLICT。达梦 MERGE 的 ON 也使用它。
	ConflictCols []string
	// Updates 是冲突后要写入的列。MySQL 只使用列名。
	Updates map[string]any
}

// InsertStatement 是已经渲染好占位符的 INSERT。
// Table 含限定名和引号。Columns 是原始列名。Rows 的每一格是值的 SQL。
type InsertStatement struct {
	Table   string
	Columns []string
	Rows    [][]string
	Upsert  *UpsertClause
}

// InsertRenderer 在冲突动作无法接在 INSERT 后面时，由方言渲染整句。
// 达梦把 INSERT IGNORE 和冲突更新写成 MERGE。
type InsertRenderer interface {
	RenderInsert(rc *RenderContext, stmt InsertStatement) (string, error)
}

// TableLikeRenderer 由支持复制表结构的方言实现。没实现表示不支持 CREATE TABLE LIKE。
type TableLikeRenderer interface {
	RenderCreateTableLike(rc *RenderContext, template, target string) (string, error)
}

// JoinKind 是连接类型。
type JoinKind string

const (
	JoinLeft         JoinKind = "LEFT JOIN"
	JoinRight        JoinKind = "RIGHT JOIN"
	JoinInner        JoinKind = "INNER JOIN"
	JoinFull         JoinKind = "FULL JOIN"
	JoinLeftLateral  JoinKind = "LEFT JOIN LATERAL"
	JoinInnerLateral JoinKind = "INNER JOIN LATERAL"
	JoinCrossLateral JoinKind = "CROSS JOIN LATERAL"
)

// Keyword 返回连接的 SQL 关键字。
func (k JoinKind) Keyword() string {
	switch k {
	case JoinLeft, JoinRight, JoinInner, JoinFull, JoinLeftLateral, JoinInnerLateral, JoinCrossLateral:
		return string(k)
	default:
		return ""
	}
}

// IsOuter 表示是否为外连接。
func (k JoinKind) IsOuter() bool {
	switch k {
	case JoinLeft, JoinRight, JoinFull, JoinLeftLateral:
		return true
	default:
		return false
	}
}

// IsLateral 表示是否为 LATERAL 连接。
func (k JoinKind) IsLateral() bool {
	switch k {
	case JoinLeftLateral, JoinInnerLateral, JoinCrossLateral:
		return true
	default:
		return false
	}
}

// JoinRender 是已经渲染好的一个连接，供 DELETE 和 UPDATE 按方言组装。
type JoinRender struct {
	// Kind 是连接类型。
	Kind JoinKind
	// Table 是带别名的表或派生表。
	Table string
	// On 是连接条件，不含 ON 关键字。空字符串表示没有条件。
	On string
}

// DialectSpec 是一种数据库的语句形状契约。
// 内置方言在各自 dialect/<name> 包里，以 Spec 值（如 mysql.Spec{}）传给 ToSql 或驱动。
// 新方言实现本接口后直接传入，无需注册。日期、聚合等函数由各 dialect/<name> 包导出，不在本接口里。
type DialectSpec interface {
	// Name 返回方言名，与 Dialect 常量一致。
	Name() Dialect
	// Quote 按该方言的标识符引号包裹名字。
	Quote(ident string) string
	// Placeholder 返回第 n 个参数的占位符，n 从 1 开始。
	Placeholder(n int) string
	// CastType 返回 CAST 的目标类型名。
	CastType(localType LocalType) string
	// ShareLock 返回共享行锁子句。不支持时返回空字符串。
	ShareLock() string
	// Returning 返回 RETURNING 关键字。不支持时返回空字符串。
	Returning() string
	// RenderLimit 渲染分页。limit 为 0 且 offset 大于 0 时只表达偏移。
	// PostgreSQL 和 SQLite 写 OFFSET n。MySQL 写 LIMIT 18446744073709551615 OFFSET n。
	RenderLimit(rc *RenderContext, limit, offset int) string
	// InsertKeyword 返回 INSERT 或 INSERT IGNORE。
	InsertKeyword(doNothing bool) string
	// RenderUpsert 返回 INSERT 语句末尾的冲突子句。不需要额外子句时返回空字符串。
	// 冲突目标缺失且需要 DO UPDATE 时，PostgreSQL 和 SQLite 返回错误。
	RenderUpsert(rc *RenderContext, clause UpsertClause) (string, error)
	// RenderExcluded 渲染冲突更新里本次插入的列值。
	// MySQL 返回 VALUES(quoted)。PostgreSQL 和 SQLite 返回 EXCLUDED.quoted。
	// 列名引用不会失败，所以只返回字符串。
	RenderExcluded(rc *RenderContext, column string) string
	// RenderDelete 渲染硬删除。joins 为空时只删除目标表。
	// SQLite 在带连接时返回错误。
	RenderDelete(rc *RenderContext, target string, joins []JoinRender, where string) (string, error)
	// RenderExists 渲染存在性查询。subSQL 是已经渲染好的子查询。
	// 默认是 SELECT EXISTS (subSQL)。达梦改成 SELECT COUNT(*) FROM (subSQL) WHERE ROWNUM = 1。
	RenderExists(rc *RenderContext, subSQL string) string
	// RenderUpdate 渲染 UPDATE。where 只包含调用方自己的条件，不含连接条件。
	// 没有连接时写成 UPDATE target SET sets。
	// MySQL 有连接时把 JOIN 写在 SET 前面，并保留连接类型。
	// PostgreSQL、SQLite 和达梦在全部为内连接时使用 FROM，并把各连接的 ON 并入 WHERE，调用方条件放在最后。
	// PostgreSQL、GaussDB、SQLite 和达梦出现外连接时返回错误。
	// 带 JOIN 且 JOIN 写在 SET 前面时，方言要实现 UpdateJoinsBeforeSet。
	// 位置参数按 SQL 里问号的顺序绑定，调用方会把参数排成 JOIN、SET、WHERE。
	// 编号占位符不要实现这个方法，编号在 AddArg 时已经写进 SQL。
	RenderUpdate(rc *RenderContext, target, sets, where string, joins []JoinRender) (string, error)
	// SupportsGroup 检查 GROUP BY 扩展。不支持时返回错误。
	SupportsGroup(ext string) error
	// RollupWith 为 true 时，ROLLUP 渲染为 GROUP BY cols WITH ROLLUP。
	RollupWith() bool
	// OmitLock 为 true 时，渲染阶段丢弃行锁子句。
	OmitLock() bool
	// QuoteLiteral 按该方言转义字符串字面量，结果含两端引号。
	// MySQL 同时转义反斜杠和单引号，对应默认 sql_mode（反斜杠是转义符）。
	// NO_BACKSLASH_ESCAPES 打开时反斜杠是普通字符，这里仍会加倍，从而多写出一个反斜杠。
	// PostgreSQL 和 SQLite 只把单引号加倍。PostgreSQL 默认 standard_conforming_strings=on，反斜杠不再加倍。
	QuoteLiteral(s string) string
}

// UpdateJoinsBeforeSet 由把 JOIN 写在 SET 前面的方言实现。
// 调用方据此把位置参数排成 JOIN、SET、WHERE。编号占位符的方言不要实现。
type UpdateJoinsBeforeSet interface {
	UpdateJoinsBeforeSet() bool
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

// RenderRowLockWait 由支持 SKIP LOCKED / NOWAIT 的方言实现。
// 不放进 DialectSpec：没实现就表示不会这种子句。
type RenderRowLockWait interface {
	RenderRowLockWait(wait RowLockWait) (string, error)
}

// RejectLateralJoin 返回 true 表示方言不支持 LATERAL 连接。
type RejectLateralJoin interface {
	RejectLateralJoin() bool
}
