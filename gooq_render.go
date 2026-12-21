package gooq

import (
	"fmt"
	"slices"
)

// Expression 是表达式节点。渲染只返回 SQL，参数经 RenderContext.AddArg 累积。
type Expression interface {
	Render(rc *RenderContext) string
}

// Subquery 表示可作为子查询使用的表达式（典型为 SELECT 构建器）。
type Subquery interface {
	Expression
}

// RenderContext 是一次渲染过程的方言与参数状态。
type RenderContext struct {
	dialect        Dialect
	spec           DialectSpec
	args           []any
	argIndex       int
	err            error
	queryHasShard  bool
	queryShard     any
	mainTable      *TableBase
	shardNames     map[*TableBase]string
	tenantHas      bool
	tenantDisabled bool
	tenantIDs      []any
}

// TenantState 是一层租户状态：无值、有值，或整棵子树禁用。
type TenantState struct {
	has      bool
	disabled bool
	ids      []any
}

// QueryShardState 是一次查询的分片渲染状态，供子查询进出时保存和恢复。
type QueryShardState struct {
	has   bool
	value any
	main  *TableBase
	names map[*TableBase]string
}

func NewRenderContext(spec DialectSpec) *RenderContext {
	if spec == nil || spec.Name() == "" {
		rc := &RenderContext{}
		rc.Fail(fmt.Errorf("gooq: dialect is required"))
		return rc
	}
	return &RenderContext{dialect: spec.Name(), spec: spec}
}

func (rc *RenderContext) Dialect() Dialect {
	return rc.dialect
}

func (rc *RenderContext) Spec() DialectSpec {
	return rc.spec
}

func (rc *RenderContext) Args() []any {
	return rc.args
}

// SetArgs 替换已经累积的参数，不改下一个占位符编号。
// 位置参数要排成和 SQL 里问号相同的顺序。RETURNING 继续往后追加。
func (rc *RenderContext) SetArgs(args []any) {
	rc.args = args
}

// Err 返回渲染期间记录的第一个错误。
func (rc *RenderContext) Err() error {
	return rc.err
}

// Fail 记录渲染错误。已有错误时保留第一个。
func (rc *RenderContext) Fail(err error) {
	if rc.err == nil && err != nil {
		rc.err = err
	}
}

// Quote 按方言引号包裹标识符。
func (rc *RenderContext) Quote(ident string) string {
	if rc.spec != nil {
		return rc.spec.Quote(ident)
	}
	return `"` + ident + `"`
}

func (rc *RenderContext) AddArg(v any) string {
	rc.args = append(rc.args, v)
	rc.argIndex++
	return rc.placeholder(rc.argIndex)
}

func (rc *RenderContext) placeholder(n int) string {
	if rc.spec != nil {
		return rc.spec.Placeholder(n)
	}
	return "?"
}

// ShareLockKeyword 返回共享行锁子句。方言返回空串时回退为 FOR SHARE。
func (rc *RenderContext) ShareLockKeyword() string {
	if rc.spec != nil && rc.spec.ShareLock() != "" {
		return rc.spec.ShareLock()
	}
	return "FOR SHARE"
}

func (rc *RenderContext) Render(e Expression) string {
	if e == nil {
		return ""
	}
	return e.Render(rc)
}

// RenderValue 渲染 SET/SELECT 位值：表达式渲染为 SQL 片段，普通值绑定为参数。
func (rc *RenderContext) RenderValue(v any) string {
	if e, ok := v.(Expression); ok && e != nil {
		return e.Render(rc)
	}
	return rc.AddArg(v)
}

// SwapQueryShard 换成这条查询自己的分片值，并换一块空的表名缓存。
// 没调用 ShardBy 时 has 为 false，不沿用外层的值。
func (rc *RenderContext) SwapQueryShard(has bool, value any) QueryShardState {
	prev := QueryShardState{has: rc.queryHasShard, value: rc.queryShard, main: rc.mainTable, names: rc.shardNames}
	rc.queryHasShard = has
	rc.queryShard = value
	rc.mainTable = nil
	rc.shardNames = nil
	return prev
}

func (rc *RenderContext) RestoreQueryShard(prev QueryShardState) {
	rc.queryHasShard = prev.has
	rc.queryShard = prev.value
	rc.mainTable = prev.main
	rc.shardNames = prev.names
}

// SetMainTable 指定当前查询的主表。查询上的 ShardBy 只作用于这张表。
func (rc *RenderContext) SetMainTable(base *TableBase) {
	rc.mainTable = base
}

// SetTenant 放入这次渲染一开始就有的租户值。分片切换不清这个值。
// 只记“有值”，不重新打开被 UnTenant 关掉的范围。
func (rc *RenderContext) SetTenant(ids []any) {
	rc.tenantHas = true
	rc.tenantIDs = slices.Clone(ids)
}

// PushTenant 用这一层的显式租户值盖住外层，并重新打开租户过滤。
func (rc *RenderContext) PushTenant(ids []any) TenantState {
	prev := rc.snapshotTenant()
	rc.tenantHas = true
	rc.tenantDisabled = false
	rc.tenantIDs = slices.Clone(ids)
	return prev
}

// PushTenantDisabled 关掉这一层以及里面还没自己打开的查询的租户过滤。
func (rc *RenderContext) PushTenantDisabled() TenantState {
	prev := rc.snapshotTenant()
	rc.tenantDisabled = true
	return prev
}

func (rc *RenderContext) snapshotTenant() TenantState {
	return TenantState{has: rc.tenantHas, disabled: rc.tenantDisabled, ids: rc.tenantIDs}
}

// PopTenant 恢复压栈之前的租户状态。
func (rc *RenderContext) PopTenant(prev TenantState) {
	rc.tenantHas = prev.has
	rc.tenantDisabled = prev.disabled
	rc.tenantIDs = prev.ids
}

// TenantDisabled 表示这一层的租户过滤已关闭。
func (rc *RenderContext) TenantDisabled() bool {
	return rc.tenantDisabled
}

// TenantIDs 返回这次渲染上下文里的租户值。禁用时不交出外层留下的值。
func (rc *RenderContext) TenantIDs() ([]any, bool) {
	if rc.tenantDisabled || !rc.tenantHas {
		return nil, false
	}
	return rc.tenantIDs, true
}
