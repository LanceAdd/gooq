package dsl

import (
	"context"

	"github.com/lanceadd/gooq"
)

// countWrapped 为 true 时，计数和存在性判断都要把原查询套成子查询。
// 普通查询直接改选择列表会丢掉 DISTINCT、分组或集合操作的结果行。
func (b *SelectBuilder) countWrapped() bool {
	return b.distinct || len(b.groupBy) > 0 || b.groupExt != "" || len(b.setOps) > 0
}

func stripUnbounded(stmt *gooq.SelectStatement) gooq.SelectStatement {
	inner := *stmt
	inner.OrderBy = nil
	inner.Limit = 0
	inner.Offset = 0
	return inner
}

// countStatement 构造 COUNT(*)：清除分页与排序。
// 分组、集合操作或 DISTINCT 外包子查询 (SELECT COUNT(*) FROM (原查询) AS t)，
// 计数为分组、集合或去重后的结果行数。
func (b *SelectBuilder) countStatement() (*gooq.SelectStatement, error) {
	base, err := b.buildStatement()
	if err != nil {
		return nil, err
	}
	inner := stripUnbounded(base)
	if b.countWrapped() {
		return &gooq.SelectStatement{
			Fields: []gooq.Expression{gooq.Raw("COUNT(*)")},
			From:   gooq.TableRef{Query: &inner, Alias: "t"},
		}, nil
	}
	inner.Fields = []gooq.Expression{gooq.Raw("COUNT(*)")}
	return &inner, nil
}

// existsStatement 构造存在性语句，判断的行与 Count 相同。
func (b *SelectBuilder) existsStatement() (*gooq.SelectStatement, error) {
	base, err := b.buildStatement()
	if err != nil {
		return nil, err
	}
	inner := stripUnbounded(base)
	if b.countWrapped() {
		return &gooq.SelectStatement{
			Fields: []gooq.Expression{gooq.Raw("1")},
			From:   gooq.TableRef{Query: &inner, Alias: "t"},
		}, nil
	}
	inner.Fields = []gooq.Expression{gooq.Raw("1")}
	return &inner, nil
}

// existsSQL 渲染存在性探测。普通方言是 SELECT EXISTS (SELECT 1 ...)。
// 达梦是 SELECT COUNT(*) FROM (SELECT 1 ...) WHERE ROWNUM = 1。
func (b *SelectBuilder) existsSQL(spec gooq.DialectSpec) (string, []any, error) {
	if b.buildErr != nil {
		return "", nil, b.buildErr
	}
	rc := gooq.NewRenderContext(spec)
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	stmt, err := b.existsStatement()
	if err != nil {
		return "", nil, err
	}
	sqlText, err := spec.RenderExists(rc, *stmt)
	if err != nil {
		return "", nil, err
	}
	if err = rc.Err(); err != nil {
		return "", nil, err
	}
	return sqlText, rc.Args(), nil
}

// countValue 执行 COUNT(*) 查询（Count/RowsAndCount 共用）。
func (b *SelectBuilder) countValue(ctx context.Context, spec gooq.DialectSpec) (int64, error) {
	sqlStr, args, err := b.countSQL(spec)
	if err != nil {
		return 0, err
	}
	value, err := b.executor.GetValue(ctx, sqlStr, args...)
	if err != nil {
		return 0, err
	}
	return toInt64(value)
}

// countSQL 生成 COUNT(*) 查询 SQL（Count 缓存 key 与 countValue 共用）。
func (b *SelectBuilder) countSQL(spec gooq.DialectSpec) (string, []any, error) {
	if b.buildErr != nil {
		return "", nil, b.buildErr
	}
	rc := gooq.NewRenderContext(spec)
	if err := rc.Err(); err != nil {
		return "", nil, err
	}
	stmt, err := b.countStatement()
	if err != nil {
		return "", nil, err
	}
	return renderSelectStatement(rc, spec, stmt)
}

// Count 返回去掉分页和排序之后的结果行数。查询链上的 Page 或 Limit 在执行时去掉。
func (b *SelectBuilder) Count(ctx context.Context) (int64, error) {
	restore, err := b.bind(ctx)
	if err != nil {
		return 0, err
	}
	defer restore()
	spec := b.dialectSpec()
	sqlStr, args, err := b.countSQL(spec)
	if err != nil {
		return 0, err
	}
	var count int64
	if err := b.queryWithCache(ctx, sqlStr, args, &count, "count"); err != nil {
		return 0, err
	}
	return count, nil
}

// Exists 判断 Count 是否大于 0。分页和排序会去掉，选择列表换成 1。
// 有 DISTINCT、分组或集合操作时，套的子查询与 Count 相同。
func (b *SelectBuilder) Exists(ctx context.Context) (bool, error) {
	restore, err := b.bind(ctx)
	if err != nil {
		return false, err
	}
	defer restore()
	spec := b.dialectSpec()
	sqlStr, args, err := b.existsSQL(spec)
	if err != nil {
		return false, err
	}
	var ok bool
	if err := b.queryWithCache(ctx, sqlStr, args, &ok, "exists"); err != nil {
		return false, err
	}
	return ok, nil
}
