// 本文件为单元测试提供手写测试表对象（与 gooq-gen 生成代码同构，不依赖数据库）。
package gooq_test

import (
	"time"

	"github.com/lanceadd/gooq"
)

type testUserTable struct {
	*gooq.TableBase
	Id        gooq.Field[int64]
	Name      gooq.Field[string]
	Age       gooq.Field[int]
	Status    gooq.Field[string]
	CreatedAt gooq.Field[time.Time]
	DeletedAt gooq.Field[time.Time]
}

var testUserMeta = &gooq.TableMeta{
	TableName: "user",
	Fields: []gooq.FieldMeta{
		{ColumnName: "id", LocalType: gooq.LocalTypeInt64, Primary: true, AutoIncrement: true},
		{ColumnName: "name", LocalType: gooq.LocalTypeString},
		{ColumnName: "age", LocalType: gooq.LocalTypeInt},
		{ColumnName: "status", LocalType: gooq.LocalTypeString},
		{ColumnName: "created_at", LocalType: gooq.LocalTypeDatetime},
		{ColumnName: "deleted_at", LocalType: gooq.LocalTypeDatetime, SoftDelete: true},
	},
}

func newTestUserTable(alias string) *testUserTable {
	t := &testUserTable{TableBase: gooq.NewTableBase(testUserMeta)}
	if alias != "" {
		t.TableBase = t.TableBase.As(alias)
	}
	t.Id = gooq.NewFieldAt[int64](t.TableBase, "id")
	t.Name = gooq.NewFieldAt[string](t.TableBase, "name")
	t.Age = gooq.NewFieldAt[int](t.TableBase, "age")
	t.Status = gooq.NewFieldAt[string](t.TableBase, "status")
	t.CreatedAt = gooq.NewFieldAt[time.Time](t.TableBase, "created_at")
	t.DeletedAt = gooq.NewFieldAt[time.Time](t.TableBase, "deleted_at")
	return t
}

var testUser = newTestUserTable("")

func (t *testUserTable) As(alias string) *testUserTable {
	return newTestUserTable(alias)
}

func (t *testUserTable) Clone() *testUserTable {
	return newTestUserTable("")
}
