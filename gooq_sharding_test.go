package gooq_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lanceadd/gooq"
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

func TestResolveTableRefUnregistered(t *testing.T) {
	table := gooq.NewTableBase(&gooq.TableMeta{TableName: "user"})
	resolve := gooq.NewResolveContext(nil, false, nil)
	ref, err := resolve.TableRef(table, gooq.QueryScope{})
	if err != nil || ref.Name != "user" {
		t.Fatalf("got %q err %v", ref.Name, err)
	}
}

func TestResolveTableRef(t *testing.T) {
	rule := &testShardingRule{name: "user_03"}
	table := shardedTestTable(rule)
	table.Meta().ShardNames = []string{"user_03", "user_04"}
	resolve := gooq.NewResolveContext(table, false, nil)
	if _, err := resolve.TableRef(table, gooq.QueryScope{}); err == nil || !strings.Contains(err.Error(), "ShardBy is required") {
		t.Fatalf("missing value err %v", err)
	}

	resolve = gooq.NewResolveContext(table, true, int64(19))
	ref, err := resolve.TableRef(table, gooq.QueryScope{})
	if err != nil || ref.Name != "user_03" {
		t.Fatalf("resolve got %q err %v", ref.Name, err)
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
	resolve = gooq.NewResolveContext(broken, true, int64(1))
	if _, err := resolve.TableRef(broken, gooq.QueryScope{}); err != boom {
		t.Fatalf("rule error %v", err)
	}

	emptyRule := &testShardingRule{}
	empty := shardedTestTable(emptyRule)
	resolve = gooq.NewResolveContext(empty, true, int64(1))
	if _, err := resolve.TableRef(empty, gooq.QueryScope{}); err == nil || !strings.Contains(err.Error(), "empty name") {
		t.Fatalf("empty name err %v", err)
	}
}

func TestResolveTableRefOncePerObject(t *testing.T) {
	calls := 0
	table := shardedTestTable(countingShardingRule{calls: &calls})
	resolve := gooq.NewResolveContext(table, true, int64(19))
	for range 3 {
		ref, err := resolve.TableRef(table, gooq.QueryScope{})
		if err != nil || ref.Name != "user_03" {
			t.Fatalf("got %q err %v", ref.Name, err)
		}
	}
	if calls != 1 {
		t.Fatalf("rule called %d times", calls)
	}

	missing := shardedTestTable(countingShardingRule{calls: &calls})
	missingResolve := gooq.NewResolveContext(missing, false, nil)
	for range 2 {
		if _, err := missingResolve.TableRef(missing, gooq.QueryScope{}); err == nil || !strings.Contains(err.Error(), "ShardBy is required") {
			t.Fatalf("missing value err %v", err)
		}
	}
	if calls != 1 {
		t.Fatalf("rule called %d times", calls)
	}
}

func TestShardingRuleSharedAcrossTables(t *testing.T) {
	rule := sharedShardRule{}
	user := gooq.NewTableBase(&gooq.TableMeta{TableName: "user", Sharding: rule, ShardNames: []string{"user_00", "user_01"}})
	order := gooq.NewTableBase(&gooq.TableMeta{TableName: "order", Sharding: rule, ShardNames: []string{"order_00", "order_01"}})
	userResolve := gooq.NewResolveContext(user, true, int64(1))
	orderResolve := gooq.NewResolveContext(order, true, int64(1))
	if ref, err := userResolve.TableRef(user, gooq.QueryScope{}); err != nil || ref.Name != "user_01" {
		t.Fatalf("user got %q err %v", ref.Name, err)
	}
	if ref, err := orderResolve.TableRef(order, gooq.QueryScope{}); err != nil || ref.Name != "order_01" {
		t.Fatalf("order got %q err %v", ref.Name, err)
	}
}

type sharedShardRule struct{}

func (sharedShardRule) TableName(table gooq.ShardingTableMeta, value any) (string, error) {
	return fmt.Sprintf("%s_%02d", table.LogicalName, value.(int64)%2), nil
}

func TestResolveTableRefNilShardIsSet(t *testing.T) {
	rule := &testShardingRule{name: "user_nil"}
	table := shardedTestTable(rule)
	table.SetShard(nil)
	resolve := gooq.NewResolveContext(nil, false, nil)
	ref, err := resolve.TableRef(table, gooq.QueryScope{})
	if err != nil || ref.Name != "user_nil" {
		t.Fatalf("got %q err %v", ref.Name, err)
	}
	if rule.got != nil {
		t.Fatalf("rule got %v", rule.got)
	}
}

func TestResolveTableRefIgnoresQueryShardForOtherTable(t *testing.T) {
	main := shardedTestTable(&testShardingRule{name: "user_03"})
	other := shardedTestTable(&testShardingRule{name: "role_03"})
	resolve := gooq.NewResolveContext(main, true, int64(19))
	if _, err := resolve.TableRef(other, gooq.QueryScope{}); err == nil || !strings.Contains(err.Error(), "call ShardBy or Physical") {
		t.Fatalf("err %v", err)
	}
}
