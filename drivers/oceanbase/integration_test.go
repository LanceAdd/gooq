//go:build oceanbase

package oceanbase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/db"
	sqloceanbase "github.com/lanceadd/gooq/dialect/oceanbase"
)

func TestOceanBaseLive(t *testing.T) {
	link := os.Getenv("GOOQ_OB_LINK")
	if link == "" {
		t.Skip("GOOQ_OB_LINK is not set")
	}
	ctx := context.Background()
	database, err := db.Open(db.Config{Link: link, Charset: "utf8mb4"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := database.Close(); err != nil {
			t.Error(err)
		}
	})
	const table = "gooq_ob_it"
	_, _ = database.Exec(ctx, "DROP TABLE IF EXISTS "+table)
	t.Cleanup(func() {
		_, _ = database.Exec(context.Background(), "DROP TABLE IF EXISTS "+table)
	})
	if _, err = database.Exec(ctx, `
CREATE TABLE gooq_ob_it (
  id bigint PRIMARY KEY AUTO_INCREMENT,
  name varchar(32) NOT NULL,
  created_at datetime NULL
)`); err != nil {
		t.Fatal(err)
	}
	created := time.Date(2026, 3, 2, 3, 4, 5, 0, time.UTC)
	if _, err = database.Exec(ctx, "INSERT INTO gooq_ob_it (name, created_at) VALUES (?, ?)", "ada", created); err != nil {
		t.Fatal(err)
	}
	got, err := database.GetValue(ctx, "SELECT name FROM gooq_ob_it WHERE id = ?", 1)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ada" {
		t.Fatalf("name = %#v", got)
	}
	tables, err := database.Tables(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, name := range tables {
		if name == table {
			found = true
		}
	}
	if !found {
		t.Fatalf("tables = %v", tables)
	}
	columns, err := database.TableFields(ctx, table)
	if err != nil {
		t.Fatal(err)
	}
	if len(columns) != 3 || columns[0].Name != "id" || !columns[0].Primary || !columns[0].AutoIncrement {
		t.Fatalf("columns = %+v", columns)
	}
	if columns[1].LocalType != gooq.LocalTypeString || columns[2].LocalType != gooq.LocalTypeDatetime {
		t.Fatalf("types = %+v", columns)
	}
	if database.Dialect().Name() != sqloceanbase.Dialect {
		t.Fatalf("dialect = %s", database.Dialect().Name())
	}

	t.Run("transaction", func(t *testing.T) {
		table := fmt.Sprintf("gooq_ob_tx_%d_%d", os.Getpid(), time.Now().UnixNano())
		if _, err := database.Exec(ctx, "CREATE TABLE "+table+" (id BIGINT PRIMARY KEY, name VARCHAR(32) NOT NULL)"); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = database.Exec(context.Background(), "DROP TABLE IF EXISTS "+table)
		})

		if err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
			if _, err := tx.Exec(ctx, "INSERT INTO "+table+" (id, name) VALUES (?, ?)", 1, "rolled"); err != nil {
				return err
			}
			return errors.New("abort")
		}); err == nil {
			t.Fatal("expected transaction error")
		}
		var count int64
		if err = database.Value(ctx, &count, "SELECT COUNT(*) FROM "+table); err != nil || count != 0 {
			t.Fatalf("rolled back rows = %d, %v", count, err)
		}

		if err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
			if _, err := tx.Exec(ctx, "INSERT INTO "+table+" (id, name) VALUES (?, ?)", 2, "outer"); err != nil {
				return err
			}
			err := tx.Transaction(ctx, func(ctx context.Context, inner *db.Tx) error {
				if _, err := inner.Exec(ctx, "INSERT INTO "+table+" (id, name) VALUES (?, ?)", 3, "inner"); err != nil {
					return err
				}
				return errors.New("nested abort")
			})
			if err == nil {
				t.Fatal("expected nested error")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if err = database.Value(ctx, &count, "SELECT COUNT(*) FROM "+table); err != nil || count != 1 {
			t.Fatalf("rows after savepoint rollback = %d, %v", count, err)
		}

		if err = database.Transaction(ctx, func(ctx context.Context, tx *db.Tx) error {
			if database.TxFromContext(ctx) != tx {
				return errors.New("ctx lost its transaction")
			}
			_, err := tx.Exec(ctx, "INSERT INTO "+table+" (id, name) VALUES (?, ?)", 4, "commit")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err = database.Value(ctx, &count, "SELECT COUNT(*) FROM "+table); err != nil || count != 2 {
			t.Fatalf("committed rows = %d, %v", count, err)
		}
	})
}
