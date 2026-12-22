package dsl

import (
	"strings"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
)

// reorderDialect 把 UPDATE 的 WHERE 写在 SET 前面，用来验证方言控制子句顺序时参数顺序随之变化。
type reorderDialect struct{}

func (reorderDialect) Name() gooq.Dialect { return "reorder" }

func (reorderDialect) Quote(ident string) string { return "[" + ident + "]" }

func (reorderDialect) Placeholder(int) string { return "?" }

func (reorderDialect) CastType(gooq.LocalType) string { return "TEXT" }

func (reorderDialect) QuoteLiteral(s string) string { return "'" + s + "'" }

func (reorderDialect) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "VALUES(" + rc.Quote(column) + ")"
}

func (reorderDialect) RenderSelect(*gooq.RenderContext, gooq.SelectStatement) (string, error) {
	return "SELECT", nil
}

func (reorderDialect) RenderInsert(*gooq.RenderContext, gooq.InsertStatement) (string, error) {
	return "INSERT", nil
}

func (reorderDialect) RenderDelete(*gooq.RenderContext, gooq.DeleteStatement) (string, error) {
	return "DELETE", nil
}

func (reorderDialect) RenderExists(*gooq.RenderContext, gooq.SelectStatement) (string, error) {
	return "EXISTS", nil
}

func (reorderDialect) RenderUpdate(rc *gooq.RenderContext, stmt gooq.UpdateStatement) (string, error) {
	var (
		where []string
		sets  []string
	)
	for _, expr := range stmt.Where {
		if sql := rc.Render(expr); sql != "" {
			where = append(where, sql)
		}
	}
	for _, set := range stmt.Sets {
		sets = append(sets, rc.Quote(set.Column)+" = "+rc.AddArg(set.Value))
	}
	return "UPDATE " + rc.RenderTable(stmt.Table) + " WHERE " + strings.Join(where, " AND ") + " SET " + strings.Join(sets, ", "), nil
}

type contractRecord []gooq.Assignment

func (r contractRecord) Assignments() []gooq.Assignment { return r }

func TestDsl_DialectControlsClauseAndArgOrder(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		sql, args, err := Update(testUser).
			Set(testUser.Status, "vip").
			Where(testUser.Age.Gt(18)).
			ToSql(reorderDialect{})
		t.AssertNil(err)
		t.Assert(sql, "UPDATE [user] WHERE ([user].[age] > ?) SET [status] = ?")
		t.AssertEQ(args, []any{18, "vip"})
	})
}

type spyDialect struct {
	reorderDialect
	selectCalls *int
}

func (s spyDialect) RenderSelect(rc *gooq.RenderContext, stmt gooq.SelectStatement) (string, error) {
	*s.selectCalls++
	return s.reorderDialect.RenderSelect(rc, stmt)
}

func TestDsl_BuildErrorsSkipDialectRender(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		calls := 0
		spec := spyDialect{selectCalls: &calls}

		tenant, id, _ := tenantTable("user", gooq.LocalTypeInt64)
		sql, args, err := Select(id).From(tenant).ToSql(spec)
		t.AssertNE(err, nil)
		t.Assert(err.Error(), `gooq: tenant value is required for "user".tenant_id`)
		t.Assert(sql, "")
		t.Assert(args, nil)

		sharded := newShardUserTable(&gooq.TableMeta{
			TableName: "shard_user",
			Sharding:  shardUserRule{prefix: "shard_user_", shards: 16},
			Fields:    shardUserFields,
		}, "")
		sql, args, err = Select(sharded.Id).From(sharded).ToSql(spec)
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "ShardBy is required"), true)
		t.Assert(sql, "")
		t.Assert(args, nil)

		sql, args, err = Select(mysql.DateAdd(testUser.CreatedAt, 1, "WEEK")).From(testUser).ToSql(spec)
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "date unit"), true)
		t.Assert(sql, "")
		t.Assert(args, nil)

		t.Assert(calls, 0)
	})
}

func TestDsl_BatchRenderUsesDialect(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		rows := []gooq.ValueSource{
			contractRecord{
				{Column: "id", Value: int64(1)},
				{Column: "status", Value: "vip"},
			},
			contractRecord{
				{Column: "id", Value: int64(2)},
				{Column: "status", Value: "normal"},
			},
		}
		sqls, argss, err := Update(testUser).ValuesOf(rows...).renderBatchDML(reorderDialect{})
		t.AssertNil(err)
		t.Assert(len(sqls), 2)
		t.Assert(sqls[0], "UPDATE [user] WHERE [id] = ? SET [status] = ?")
		t.AssertEQ(argss[0], []any{int64(1), "vip"})
		t.AssertEQ(argss[1], []any{int64(2), "normal"})
	})
}
