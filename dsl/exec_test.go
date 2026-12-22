package dsl

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/db"
	"github.com/lanceadd/gooq/dialect/mysql"
)

type fakeExecutor struct {
	calls   []string
	queries []string
	allRows db.Result
	lastSql string
	dialect gooq.DialectSpec
}

type constResult int64

func (r constResult) LastInsertId() (int64, error) { return 0, nil }
func (r constResult) RowsAffected() (int64, error) { return int64(r), nil }

func (f *fakeExecutor) Dialect() gooq.DialectSpec {
	return f.dialect
}

func (f *fakeExecutor) GetAll(ctx context.Context, query string, args ...any) (db.Result, error) {
	f.calls = append(f.calls, "GetAll")
	f.lastSql = query
	return f.allRows, nil
}

func (f *fakeExecutor) GetOne(ctx context.Context, query string, args ...any) (db.Record, error) {
	f.calls = append(f.calls, "GetOne")
	f.lastSql = query
	return nil, nil
}

func (f *fakeExecutor) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	f.calls = append(f.calls, "Exec")
	f.queries = append(f.queries, query)
	return constResult(1), nil
}

func (f *fakeExecutor) GetValue(ctx context.Context, query string, args ...any) (any, error) {
	f.calls = append(f.calls, "GetValue")
	return nil, nil
}

type scanStructTarget struct {
	Id int64
}

func TestCellDestinationChecks(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		var row scanStructTarget
		t.AssertNE(db.CheckValue(&row), nil)
		var id int64
		t.AssertNil(db.CheckValue(&id))
		var ids []int64
		t.AssertNil(db.CheckColumn(&ids))
		var rows []scanStructTarget
		t.AssertNE(db.CheckColumn(&rows), nil)
	})
}

func TestExistsBuildErr(t *testing.T) {
	gtest.C(t, func(t *gtest.T) {
		fe := &fakeExecutor{dialect: mysql.Spec{}}
		b := Select(testUser.Status).From(testUser).
			GroupRollup(testUser.Status).
			GroupCube(testUser.Status)
		b.executor = fe
		_, err := b.Exists(context.Background())
		t.AssertNE(err, nil)
		t.Assert(strings.Contains(err.Error(), "GROUP BY extension is already set"), true)
		t.AssertEQ(len(fe.calls), 0)
	})
}
