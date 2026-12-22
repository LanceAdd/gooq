package dsltest

import (
	"fmt"

	"github.com/lanceadd/gooq"
)

type shardUserTable struct {
	*gooq.TableBase
	Id   gooq.Field[int64]
	Name gooq.Field[string]
}

var shardUserFields = []gooq.FieldMeta{
	{ColumnName: "id", LocalType: gooq.LocalTypeInt64},
	{ColumnName: "name", LocalType: gooq.LocalTypeString},
}

func newShardUserTable(meta *gooq.TableMeta, alias string) *shardUserTable {
	t := &shardUserTable{TableBase: gooq.NewTableBase(meta)}
	if alias != "" {
		t.TableBase = t.TableBase.As(alias)
	}
	t.Id = gooq.NewFieldAt[int64](t.TableBase, "id")
	t.Name = gooq.NewFieldAt[string](t.TableBase, "name")
	return t
}

type shardUserRule struct {
	prefix string
	shards int64
}

func (r shardUserRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
	id, ok := value.(int64)
	if !ok {
		return "", fmt.Errorf("shard key must be int64, got %T", value)
	}
	return fmt.Sprintf("%s%02d", r.prefix, id%r.shards), nil
}

func (t *shardUserTable) Physical(name string) *shardUserTable {
	if name == "" {
		panic("gooq: Physical requires a non-empty table name")
	}
	meta := *t.Meta()
	meta.TableName = name
	meta.Sharding = nil
	return newShardUserTable(&meta, t.AliasName())
}

func (t *shardUserTable) ShardBy(value any) *shardUserTable {
	next := newShardUserTable(t.Meta(), t.AliasName())
	next.TableBase.SetShard(value)
	return next
}
