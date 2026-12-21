// Package mariadb 提供 MariaDB 方言的实现与函数。
package mariadb

import (
	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "mariadb"

// Spec 是 MariaDB 的 SQL 渲染实现。
// 语句形状嵌入 MySQL。MariaDB 10.5 虽然有 RETURNING，这里仍跟 GoFrame 一样不生成它。
type Spec struct {
	mysql.Spec
}

func (Spec) Name() gooq.Dialect { return Dialect }

func (Spec) SupportsGroup(ext string) error {
	return sqlgen.RejectMySQLGroups(Dialect, ext)
}
