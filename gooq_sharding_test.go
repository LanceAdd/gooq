package gooq_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/mysql"
)

type testShardingRule struct {
	name    string
	err     error
	got     any
	logical string
	shards  []string
}

func (r *testShardingRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
	r.logical = table.LogicalName
	r.shards = table.ShardNames
	r.got = value
	return r.name, r.err
}

type countingShardingRule struct {
	calls *int
}

func (r countingShardingRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
	*r.calls++
	return fmt.Sprintf("user_%02d", value.(int64)%16), nil
}

func shardedTestTable(rule gooq.ShardingRule) *gooq.TableBase {
	return gooq.NewTableBase(&gooq.TableMeta{TableName: "user", Sharding: rule})
}

func TestResolveTableNameUnregistered(t *testing.T) {
	table := gooq.NewTableBase(&gooq.TableMeta{TableName: "user"})
	if got := gooq.ResolveTableName(gooq.NewRenderContext(mysql.Spec{}), table, "user"); got != "user" {
		t.Fatalf("got %q", got)
	}
}

func TestResolveTableName(t *testing.T) {
	rule := &testShardingRule{name: "user_03"}
	table := shardedTestTable(rule)
	table.Meta().ShardNames = []string{"user_03", "user_04"}
	rc := gooq.NewRenderContext(mysql.Spec{})
	rc.SetMainTable(table)
	if got := gooq.ResolveTableName(rc, table, "user"); got != "user" || rc.Err() == nil || !strings.Contains(rc.Err().Error(), "ShardBy is required") {
		t.Fatalf("missing value got %q err %v", got, rc.Err())
	}

	rc = gooq.NewRenderContext(mysql.Spec{})
	rc.SwapQueryShard(true, int64(19))
	rc.SetMainTable(table)
	if got := gooq.ResolveTableName(rc, table, "user"); got != "user_03" || rc.Err() != nil {
		t.Fatalf("resolve got %q err %v", got, rc.Err())
	}
	if rule.logical != "user" {
		t.Fatalf("logical %q", rule.logical)
	}
	if len(rule.shards) != 2 || rule.shards[0] != "user_03" || rule.shards[1] != "user_04" {
		t.Fatalf("shards %v", rule.shards)
	}

	boom := fmt.Errorf("rule boom")
	brokenRule := &testShardingRule{err: boom}
	broken := shardedTestTable(brokenRule)
	rc = gooq.NewRenderContext(mysql.Spec{})
	rc.SwapQueryShard(true, int64(1))
	rc.SetMainTable(broken)
	if got := gooq.ResolveTableName(rc, broken, "user"); got != "user" || rc.Err() != boom {
		t.Fatalf("rule error got %q err %v", got, rc.Err())
	}

	emptyRule := &testShardingRule{}
	empty := shardedTestTable(emptyRule)
	rc = gooq.NewRenderContext(mysql.Spec{})
	rc.SwapQueryShard(true, int64(1))
	rc.SetMainTable(empty)
	if got := gooq.ResolveTableName(rc, empty, "user"); got != "user" || rc.Err() == nil || !strings.Contains(rc.Err().Error(), "empty name") {
		t.Fatalf("empty name got %q err %v", got, rc.Err())
	}
}

func TestResolveTableNameOncePerObject(t *testing.T) {
	calls := 0
	table := shardedTestTable(countingShardingRule{calls: &calls})
	rc := gooq.NewRenderContext(mysql.Spec{})
	rc.SwapQueryShard(true, int64(19))
	rc.SetMainTable(table)
	for i := 0; i < 3; i++ {
		if got := gooq.ResolveTableName(rc, table, "user"); got != "user_03" {
			t.Fatalf("got %q", got)
		}
	}
	if calls != 1 {
		t.Fatalf("rule called %d times", calls)
	}

	missing := shardedTestTable(countingShardingRule{calls: &calls})
	rc = gooq.NewRenderContext(mysql.Spec{})
	rc.SetMainTable(missing)
	for i := 0; i < 2; i++ {
		if got := gooq.ResolveTableName(rc, missing, "user"); got != "user" {
			t.Fatalf("missing value got %q", got)
		}
	}
	if rc.Err() == nil || calls != 1 {
		t.Fatalf("err %v calls %d", rc.Err(), calls)
	}
}

func TestShardingRuleSharedAcrossTables(t *testing.T) {
	rule := sharedShardRule{}
	user := gooq.NewTableBase(&gooq.TableMeta{TableName: "user", Sharding: rule, ShardNames: []string{"user_00", "user_01"}})
	order := gooq.NewTableBase(&gooq.TableMeta{TableName: "order", Sharding: rule, ShardNames: []string{"order_00", "order_01"}})
	userRC := gooq.NewRenderContext(mysql.Spec{})
	userRC.SwapQueryShard(true, int64(1))
	userRC.SetMainTable(user)
	orderRC := gooq.NewRenderContext(mysql.Spec{})
	orderRC.SwapQueryShard(true, int64(1))
	orderRC.SetMainTable(order)
	if got := gooq.ResolveTableName(userRC, user, "user"); got != "user_01" || userRC.Err() != nil {
		t.Fatalf("user got %q err %v", got, userRC.Err())
	}
	if got := gooq.ResolveTableName(orderRC, order, "order"); got != "order_01" || orderRC.Err() != nil {
		t.Fatalf("order got %q err %v", got, orderRC.Err())
	}
}

type sharedShardRule struct{}

func (sharedShardRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
	return fmt.Sprintf("%s_%02d", table.LogicalName, value.(int64)%2), nil
}

func TestResolveTableNameNilShardIsSet(t *testing.T) {
	rule := &testShardingRule{name: "user_nil"}
	table := shardedTestTable(rule)
	table.SetShard(nil)
	rc := gooq.NewRenderContext(mysql.Spec{})
	if got := gooq.ResolveTableName(rc, table, "user"); got != "user_nil" || rc.Err() != nil {
		t.Fatalf("got %q err %v", got, rc.Err())
	}
	if rule.got != nil {
		t.Fatalf("rule got %v", rule.got)
	}
}

func TestResolveTableNameIgnoresQueryShardForOtherTable(t *testing.T) {
	main := shardedTestTable(&testShardingRule{name: "user_03"})
	other := shardedTestTable(&testShardingRule{name: "role_03"})
	rc := gooq.NewRenderContext(mysql.Spec{})
	rc.SwapQueryShard(true, int64(19))
	rc.SetMainTable(main)
	if got := gooq.ResolveTableName(rc, other, "role"); got != "role" || rc.Err() == nil || !strings.Contains(rc.Err().Error(), "call ShardBy or Physical") {
		t.Fatalf("got %q err %v", got, rc.Err())
	}
}
