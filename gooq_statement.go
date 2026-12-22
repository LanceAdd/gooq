package gooq

// CTEClause 是 WITH 里的一个 CTE。
type CTEClause struct {
	Name  string
	Query *SelectStatement
}

// SetOp 是集合操作符。
type SetOp string

const (
	SetUnionAll  SetOp = "UNION ALL"
	SetUnion     SetOp = "UNION"
	SetIntersect SetOp = "INTERSECT"
	SetExcept    SetOp = "EXCEPT"
)

// SetOpClause 是一个集合操作分支。
type SetOpClause struct {
	Op    SetOp
	Query *SelectStatement
}

// GROUP BY 扩展名。
const (
	GroupRollup       = "ROLLUP"
	GroupCube         = "CUBE"
	GroupGroupingSets = "GROUPING SETS"
)

// RowLockWait 是行锁的等待策略。零值表示数据库默认的等待。
type RowLockWait string

const (
	// RowLockSkipLocked 跳过已被锁住的行。
	RowLockSkipLocked RowLockWait = "SKIP LOCKED"
	// RowLockNoWait 遇到锁立刻失败，不等待。
	RowLockNoWait RowLockWait = "NOWAIT"
)

// Keyword 返回等待策略的 SQL 关键字。
func (w RowLockWait) Keyword() string {
	switch w {
	case RowLockSkipLocked, RowLockNoWait:
		return string(w)
	default:
		return ""
	}
}

// LockMode 是 SELECT 行锁模式。
type LockMode string

const (
	LockNone        LockMode = ""
	LockForUpdate   LockMode = "FOR UPDATE"
	LockInShareMode LockMode = "LOCK IN SHARE MODE"
)

// LockClause 是 SELECT 结尾的行锁。
type LockClause struct {
	Mode LockMode
	Wait RowLockWait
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

// TableRef 是语句里的表引用。Name/Schema 不再含标识符引号。
// Query 非 nil 时表示派生表，忽略 Name/Schema。
type TableRef struct {
	Name   string
	Schema string
	Alias  string
	Query  *SelectStatement
}

// JoinClause 是一个连接子句。On 是已经成形的 AND 操作数。
type JoinClause struct {
	Kind  JoinKind
	Table TableRef
	On    []Expression
}

// Value 是 INSERT 单元格或冲突更新里的一个值。Null 为 true 时写 SQL NULL 字面量。
type Value struct {
	Value any
	Null  bool
}

// UpsertClause 是 INSERT 冲突动作。方言决定把它渲染成 INSERT IGNORE、ON DUPLICATE KEY、ON CONFLICT 或 MERGE。
type UpsertClause struct {
	// DoNothing 为 true 时冲突不更新。
	DoNothing bool
	// ConflictCols 是冲突目标列。PostgreSQL 和 SQLite 会写进 ON CONFLICT。达梦 MERGE 的 ON 也使用它。
	ConflictCols []string
	// Updates 是冲突后要写入的列，按列名排序。
	Updates []Assignment
}

// SelectStatement 是 SELECT 的结构化形状。
type SelectStatement struct {
	Recursive    bool
	CTEs         []CTEClause
	Distinct     bool
	Fields       []Expression // 空表示 *。
	From         TableRef
	Joins        []JoinClause
	Where        []Expression // AND 操作数，括号由元素自身决定。
	GroupBy      []Expression
	GroupExt     string
	GroupExtSets [][]Expression
	Having       []Expression
	SetOps       []SetOpClause
	OrderBy      []Expression
	Limit        int
	Offset       int
	Lock         LockClause
}

// InsertStatement 是 INSERT 的值形式或 INSERT ... SELECT 形式。
type InsertStatement struct {
	Table     TableRef
	Columns   []string
	Rows      [][]Value // 与 Columns 对齐；Query 非 nil 时为空。
	Query     *SelectStatement
	Upsert    *UpsertClause
	Returning []Expression
}

// UpdateStatement 是 UPDATE 语句。Joins 为空时是单表更新。
type UpdateStatement struct {
	Table     TableRef
	Joins     []JoinClause
	Sets      []Assignment
	Where     []Expression
	Returning []Expression
}

// DeleteStatement 是 DELETE 语句。Joins 为空时只删除目标表。
type DeleteStatement struct {
	Table     TableRef
	Joins     []JoinClause
	Where     []Expression
	Returning []Expression
}
