package dsltest

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/gogf/gf/v2/test/gtest"

	"github.com/lanceadd/gooq/db"
	_ "github.com/lanceadd/gooq/drivers/sqlite"
	"github.com/lanceadd/gooq/dsl"
)

func TestScanUsesDefaultInstance(t *testing.T) {
	path := filepath.Join(t.TempDir(), "default.db")
	gtest.C(t, func(t *gtest.T) {
		ctx := context.Background()
		err := db.SetConfig(db.DefaultGroupName, db.Config{Link: "sqlite::@file(" + path + ")"})
		t.AssertNil(err)
		defer func() {
			t.AssertNil(db.RemoveConfig(db.DefaultGroupName))
		}()

		database, err := db.Instance()
		t.AssertNil(err)
		_, err = database.Exec(ctx, `CREATE TABLE user (id INTEGER PRIMARY KEY, name TEXT)`)
		t.AssertNil(err)
		_, err = database.Exec(ctx, `INSERT INTO user(id, name) VALUES (1, 'john')`)
		t.AssertNil(err)

		var row struct {
			Id   int64
			Name string
		}
		record, err := dsl.Select(testUser.Id, testUser.Name).From(testUser).Where(testUser.Id.Eq(1)).Unscoped().Row(ctx)
		t.AssertNil(err)
		t.AssertNil(record.Struct(&row))
		t.AssertEQ(row.Id, int64(1))
		t.AssertEQ(row.Name, "john")

		err = dsl.Select(testUser.Name).From(testUser).DB("missing-group").Value(ctx, &row.Name)
		t.AssertNE(err, nil)

		err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO user(id, name) VALUES (2, 'tx')`)
			if err != nil {
				return err
			}
			var name string
			if err = dsl.Select(testUser.Name).From(testUser).Where(testUser.Id.Eq(2)).Unscoped().Value(ctx, &name); err != nil {
				return err
			}
			if name != "tx" {
				return errName(name)
			}
			return nil
		})
		t.AssertNil(err)
	})
}

type errName string

func (e errName) Error() string {
	return "unexpected name " + string(e)
}
