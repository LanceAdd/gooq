package dsl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/sqlite"
)

func TestRowExecutesSingleRowSQL(t *testing.T) {
	fe := &fakeExecutor{dialect: mysql.Spec{}}
	b := Select(testUser.Id).From(testUser).Offset(4)
	b.executor = fe
	record, err := b.Row(context.Background())
	if err != nil || record != nil {
		t.Fatalf("row=%v err=%v", record, err)
	}
	want, _, err := Select(testUser.Id).From(testUser).Offset(4).oneRowSQL(mysql.Spec{})
	if err != nil {
		t.Fatal(err)
	}
	if fe.lastSql != want {
		t.Fatalf("executed %s", fe.lastSql)
	}
	unchanged, _, err := b.ToSql(mysql.Spec{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(unchanged, "18446744073709551615") {
		t.Fatalf("builder changed: %s", unchanged)
	}

	fe.calls = nil
	wide := Select(testUser.Id).From(testUser).Page(2, 10)
	wide.executor = fe
	if _, err = wide.Row(context.Background()); err == nil || len(fe.calls) != 0 {
		t.Fatalf("err=%v calls=%v", err, fe.calls)
	}
}


func TestQueryShapeRejectsBeforeExecution(t *testing.T) {
	ctx := context.Background()
	var id int64
	if err := Select(testUser.Name).From(testUser).Page(2, 10).Value(ctx, &id); err == nil {
		t.Fatal("expected Value to reject a multi-row page")
	}
	if _, err := Select(testUser.Id).From(testUser).Page(2, 10).Row(ctx); err == nil {
		t.Fatal("expected Row to reject a multi-row page")
	}
}


func TestValueCacheKeyIncludesLimit(t *testing.T) {
	cached := Select(testUser.Name).From(testUser).Where(testUser.Id.Eq(1)).Cache(CacheOption{Duration: time.Minute})
	limited, args, err := cached.oneRowSQL(sqlite.Spec{})
	if err != nil {
		t.Fatal(err)
	}
	key, err := cached.cacheKey("value", limited, args)
	if err != nil {
		t.Fatal(err)
	}
	plain, plainArgs, err := cached.ToSql(sqlite.Spec{})
	if err != nil {
		t.Fatal(err)
	}
	plainKey, err := cached.cacheKey("value", plain, plainArgs)
	if err != nil {
		t.Fatal(err)
	}
	if key == plainKey {
		t.Fatal("value cache key ignored LIMIT 1")
	}
}
