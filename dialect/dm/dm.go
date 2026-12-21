// Package dm 提供达梦方言的实现与函数。
package dm

import (
	"fmt"
	"strings"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/internal/sqlgen"
)

const Dialect gooq.Dialect = "dm"

// Spec 是达梦的 SQL 渲染实现。
// 未加引号的对象名在达梦里折成大写。这里一律写成大写双引号，从而对上这种存储形式。
// 显式用小写引号建出来的对象对不上。
// 冲突插入写成 MERGE，必须给出冲突列。达梦没有 RETURNING。
type Spec struct{}

var castTypes = map[gooq.LocalType]string{
	gooq.LocalTypeString:   "VARCHAR",
	gooq.LocalTypeInt:      "INT",
	gooq.LocalTypeInt32:    "INT",
	gooq.LocalTypeInt64:    "BIGINT",
	gooq.LocalTypeBigInt:   "BIGINT",
	gooq.LocalTypeUint:     "BIGINT",
	gooq.LocalTypeUint32:   "BIGINT",
	gooq.LocalTypeUint64:   "DECIMAL(20)",
	gooq.LocalTypeFloat32:  "REAL",
	gooq.LocalTypeFloat64:  "DOUBLE",
	gooq.LocalTypeBool:     "BIT",
	gooq.LocalTypeDate:     "DATE",
	gooq.LocalTypeDatetime: "TIMESTAMP",
	gooq.LocalTypeTime:     "TIME",
	gooq.LocalTypeJson:     "VARCHAR",
	gooq.LocalTypeJsonb:    "VARCHAR",
	gooq.LocalTypeBytes:    "VARBINARY",
	gooq.LocalTypeUUID:     "VARCHAR(36)",
}

func (Spec) Name() gooq.Dialect { return Dialect }

// Quote 用大写双引号包裹标识符。
func (Spec) Quote(ident string) string {
	return `"` + strings.ToUpper(strings.ReplaceAll(ident, `"`, `""`)) + `"`
}

// FoldIdent 为 true：Quote 会把标识符折成大写，大小写不同的写法是同一列。
func (Spec) FoldIdent() bool { return true }

func (Spec) Placeholder(int) string { return "?" }

func (Spec) CastType(localType gooq.LocalType) string {
	return sqlgen.CastType(castTypes, localType)
}

// ShareLock 返回 FOR SHARE。达梦原生语法只有 FOR UPDATE，共享锁可能被服务器拒绝。
func (Spec) ShareLock() string { return "FOR SHARE" }

func (Spec) RenderExists(_ *gooq.RenderContext, subSQL string) string {
	return "SELECT COUNT(*) FROM (" + subSQL + ") WHERE ROWNUM = 1"
}

func (Spec) Returning() string { return "" }

func (Spec) RenderLimit(rc *gooq.RenderContext, limit, offset int) string {
	if limit <= 0 && offset > 0 {
		return fmt.Sprintf(" OFFSET %d ROWS", offset)
	}
	return sqlgen.RenderLimitOffset(rc, limit, offset)
}

// 冲突动作由 MERGE 整句表达。
func (Spec) InsertKeyword(bool) string { return "INSERT" }

// RenderUpsert 不生成后缀。达梦的冲突动作用 RenderInsert 写成 MERGE。
func (Spec) RenderUpsert(*gooq.RenderContext, gooq.UpsertClause) (string, error) {
	return "", fmt.Errorf("gooq: dialect %s renders upsert as MERGE", Dialect)
}

// UpsertConflictTarget 为 true：MERGE 的 ON 使用调用方给出的冲突列。
func (Spec) UpsertConflictTarget() bool { return true }

// ReleaseSavepoint 为 false：达梦没有 RELEASE SAVEPOINT。
// 嵌套事务提交时保留保存点，由外层事务结束或同名保存点覆盖。
func (Spec) ReleaseSavepoint() bool { return false }

// RenderExcluded 渲染 MERGE 源表里的本次插入列。
func (Spec) RenderExcluded(rc *gooq.RenderContext, column string) string {
	return "T2." + rc.Quote(column)
}

func (Spec) RenderInsert(rc *gooq.RenderContext, stmt gooq.InsertStatement) (string, error) {
	if stmt.Upsert == nil {
		return "", fmt.Errorf("gooq: dialect %s MERGE is missing an upsert clause", Dialect)
	}
	if len(stmt.Upsert.ConflictCols) == 0 {
		return "", fmt.Errorf("gooq: dialect %s requires a conflict target for MERGE", Dialect)
	}
	if len(stmt.Columns) == 0 || len(stmt.Rows) == 0 {
		return "", fmt.Errorf("gooq: dialect %s MERGE insert is empty", Dialect)
	}
	quotedCols := make([]string, len(stmt.Columns))
	for i, column := range stmt.Columns {
		quotedCols[i] = rc.Quote(column)
	}
	selects := make([]string, len(stmt.Rows))
	for i, row := range stmt.Rows {
		parts := make([]string, len(stmt.Columns))
		for j := range stmt.Columns {
			if i == 0 {
				parts[j] = row[j] + " AS " + quotedCols[j]
				continue
			}
			parts[j] = row[j]
		}
		selects[i] = "SELECT " + strings.Join(parts, ", ") + " FROM DUAL"
	}
	ons := make([]string, len(stmt.Upsert.ConflictCols))
	for i, key := range stmt.Upsert.ConflictCols {
		column, ok := matchColumn(stmt.Columns, key)
		if !ok {
			return "", fmt.Errorf("gooq: MERGE conflict column %q is not in the insert list", key)
		}
		quoted := rc.Quote(column)
		ons[i] = "T1." + quoted + " = T2." + quoted
	}
	values := make([]string, len(quotedCols))
	for i, quoted := range quotedCols {
		values[i] = "T2." + quoted
	}
	sqlStr := fmt.Sprintf(
		"MERGE INTO %s T1 USING (%s) T2 ON (%s) WHEN NOT MATCHED THEN INSERT(%s) VALUES (%s)",
		stmt.Table,
		strings.Join(selects, " UNION ALL "),
		strings.Join(ons, " AND "),
		strings.Join(quotedCols, ", "),
		strings.Join(values, ", "),
	)
	if stmt.Upsert.DoNothing {
		return sqlStr, nil
	}
	if len(stmt.Upsert.Updates) == 0 {
		return "", fmt.Errorf("gooq: dialect %s MERGE update is empty", Dialect)
	}
	sets, err := renderUpdateSets(rc, stmt.Upsert.Updates)
	if err != nil {
		return "", err
	}
	return sqlStr + " WHEN MATCHED THEN UPDATE SET " + sets, nil
}

func renderUpdateSets(rc *gooq.RenderContext, updates map[string]any) (string, error) {
	cols := sqlgen.SortedMapKeys(updates)
	sets := make([]string, 0, len(cols))
	for _, col := range cols {
		quoted := rc.Quote(col)
		sets = append(sets, "T1."+quoted+" = "+sqlgen.RenderUpsertValue(rc, updates[col]))
	}
	return strings.Join(sets, ", "), nil
}

func matchColumn(columns []string, name string) (string, bool) {
	for _, column := range columns {
		if strings.EqualFold(column, name) {
			return column, true
		}
	}
	return "", false
}

func (Spec) RenderDelete(_ *gooq.RenderContext, target string, joins []gooq.JoinRender, where string) (string, error) {
	if len(joins) > 0 {
		return "", fmt.Errorf("gooq: DELETE with JOIN is not supported by dialect %s", Dialect)
	}
	return sqlgen.RenderDeleteFrom(target, where), nil
}

func (Spec) QuoteLiteral(s string) string { return sqlgen.QuoteLiteralStandard(s) }

func (Spec) RenderUpdate(_ *gooq.RenderContext, target, sets, where string, joins []gooq.JoinRender) (string, error) {
	if sqlgen.JoinsHaveOuter(joins) {
		return "", fmt.Errorf("gooq: UPDATE with an outer join is not supported by dialect %s", Dialect)
	}
	return sqlgen.RenderUpdateFrom(target, sets, where, joins), nil
}

func (Spec) JoinKeyword(keyword string) string { return keyword }

func (Spec) SupportsGroup(string) error { return nil }

func (Spec) RollupWith() bool { return false }

func (Spec) OmitLock() bool { return false }
