// Package gaussdb 提供 GaussDB（openGauss）方言的实现与函数。
package gaussdb

import (
	"fmt"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/pgsql"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "gaussdb"

// Spec 是 GaussDB（openGauss）的 SQL 渲染实现。
// 引号、占位符、行锁、删除、更新和函数嵌入 PostgreSQL。
// openGauss 没有 ON CONFLICT。冲突更新写成 ON DUPLICATE KEY UPDATE，本次插入值写成 VALUES(col)。
// 单条语句表达不了 DO NOTHING，DoNothing 返回错误。
type Spec struct {
	pgsql.Spec
}

func (Spec) Name() gooq.Dialect { return Dialect }

// UpsertConflictTarget 为 false：openGauss 写的是 ON DUPLICATE KEY UPDATE，不读冲突目标。
// 嵌入的 pgsql.Spec 返回 true，这里必须盖住。
func (Spec) UpsertConflictTarget() bool { return false }

// RenderUpsert 渲染 ON DUPLICATE KEY UPDATE。
// 冲突列不写进 SQL，由主键或唯一键决定。DoNothing 没有对应子句。
func (Spec) RenderUpsert(rc *gooq.RenderContext, clause gooq.UpsertClause) (string, error) {
	if clause.DoNothing {
		return "", fmt.Errorf("gooq: INSERT IGNORE is not supported by dialect %s", Dialect)
	}
	sets, err := sqlgen.RenderUpsertSets(rc, clause.Updates)
	if err != nil {
		return "", err
	}
	return " ON DUPLICATE KEY UPDATE " + sets, nil
}

// RenderExcluded 渲染本次插入的列值。openGauss 使用 VALUES(col)，不是 EXCLUDED.col。
func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}
