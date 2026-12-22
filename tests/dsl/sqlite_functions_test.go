package dsltest

import (
	"github.com/lanceadd/gooq/dsl"

	"context"
	"path/filepath"
	"testing"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/db"
	"github.com/lanceadd/gooq/dialect/sqlite"

	_ "github.com/lanceadd/gooq/drivers/sqlite"
)

func TestSQLiteFunctions(t *testing.T) {
	path := filepath.Join(t.TempDir(), "funcs.db")
	database, err := db.Open(db.Config{Link: "sqlite::@file(" + filepath.ToSlash(path) + ")"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	ctx := context.Background()
	if _, err = database.Exec(ctx, `CREATE TABLE item (id INTEGER PRIMARY KEY, name TEXT, score REAL, created_at TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err = database.Exec(ctx, `INSERT INTO item VALUES (1, 'a', 1.235, '2026-10-13 08:00:00'), (2, 'b', 2.5, '2026-10-14 08:00:00')`); err != nil {
		t.Fatal(err)
	}
	item := gooq.NewTableBase(&gooq.TableMeta{TableName: "item", Fields: []gooq.FieldMeta{
		{ColumnName: "id", LocalType: gooq.LocalTypeInt64, Primary: true},
		{ColumnName: "name", LocalType: gooq.LocalTypeString},
		{ColumnName: "score", LocalType: gooq.LocalTypeFloat64},
		{ColumnName: "created_at", LocalType: gooq.LocalTypeString},
	}})
	id := gooq.NewFieldAt[int64](item, "id")
	name := gooq.NewFieldAt[string](item, "name")
	score := gooq.NewFieldAt[float64](item, "score")
	createdAt := gooq.NewFieldAt[string](item, "created_at")

	order := []gooq.Expression{id.Asc()}
	exprs := map[string]gooq.Expression{
		"Count":            sqlite.Count(id),
		"CountDistinct":    sqlite.CountDistinct(name),
		"Sum":              sqlite.Sum(id),
		"Avg":              sqlite.Avg(id),
		"Min":              sqlite.Min(id),
		"Max":              sqlite.Max(id),
		"JsonGroupArray":   sqlite.JsonGroupArray(name),
		"JsonGroupObject":  sqlite.JsonGroupObject(name, id),
		"Concat":           sqlite.Concat(name, gooq.Str("-")),
		"Substring":        sqlite.Substring(name, 1, 1),
		"Upper":            sqlite.Upper(name),
		"Lower":            sqlite.Lower(name),
		"Trim":             sqlite.Trim(name),
		"Replace":          sqlite.Replace(name, "a", "b"),
		"Length":           sqlite.Length(name),
		"Abs":              sqlite.Abs(score),
		"Ceil":             sqlite.Ceil(score),
		"Floor":            sqlite.Floor(score),
		"Mod":              sqlite.Mod(id, 2),
		"Coalesce":         sqlite.Coalesce(name, gooq.Str("x")),
		"Round":            sqlite.Round(score, 2),
		"CurrentTimestamp": sqlite.CurrentTimestamp(),
		"CurDate":          sqlite.CurDate(),
		"DateAdd":          sqlite.DateAdd(createdAt, 1, "DAY"),
		"DateDiff":         sqlite.DateDiff(createdAt, createdAt),
		"Strftime":         sqlite.Strftime("%Y-%m-%d", createdAt),
		"GroupConcat":      sqlite.GroupConcat(sqlite.GroupConcatOptions{Field: name, Separator: "|"}),
		"Rank":             sqlite.Rank().Over(nil, order),
		"RowNumber":        sqlite.RowNumber().Over(nil, order),
		"DenseRank":        sqlite.DenseRank().Over(nil, order),
		"Ntile":            sqlite.Ntile(2).Over(nil, order),
		"Lag":              sqlite.Lag(name, 1, gooq.Str("")).Over(nil, order),
		"Lead":             sqlite.Lead(name, 1, gooq.Str("")).Over(nil, order),
		"CumeDist":         sqlite.CumeDist().Over(nil, order),
		"PercentRank":      sqlite.PercentRank().Over(nil, order),
	}
	for fn, expr := range exprs {
		sqlText, args, err := dsl.Select(expr).From(item).ToSql(sqlite.Spec{})
		if err != nil {
			t.Errorf("%s render: %v", fn, err)
			continue
		}
		if _, err = database.GetValue(ctx, sqlText, args...); err != nil {
			t.Errorf("%s exec: %s: %v", fn, sqlText, err)
		}
	}
}
