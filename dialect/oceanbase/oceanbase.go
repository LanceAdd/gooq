// Package oceanbase 提供 OceanBase MySQL 模式方言的实现与函数。
package oceanbase

import (
	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "oceanbase"

// Spec 是 OceanBase MySQL 模式的 SQL 渲染实现。
// OceanBase 使用 MySQL 协议，当前语句形状与 MySQL 相同。单独注册是为了链接前缀和以后的差异有自己的位置。
type Spec struct {
	mysql.Spec
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) SupportsGroup(ext string) error {
	return sqlgen.RejectMySQLGroups(Dialect, ext)
}
