// Package tidb 提供 TiDB 方言的实现与函数。
package tidb

import (
	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "tidb"

// Spec 是 TiDB 的 SQL 渲染实现。
// TiDB 使用 MySQL 协议，当前语句形状与 MySQL 相同。
type Spec struct {
	mysql.Spec
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) SupportsGroup(ext string) error {
	return sqlgen.RejectMySQLGroups(Dialect, ext)
}
