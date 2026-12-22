package db

import (
	"database/sql"
	"fmt"
	"reflect"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/util/gconv"

	"github.com/lanceadd/gooq"
)

// Record 是一行结果，按列名索引。
type Record map[string]any

// Result 是保持顺序的行列表。
type Result []Record

// Get 从一行里读一个带类型的列。
// 缺列、NULL 和转换失败都返回零值，包括 Value 会返回的错误。
func Get[T any](record Record, field gooq.Field[T]) T {
	value, err := Value(record, field)
	if err != nil {
		var zero T
		return zero
	}
	return value
}

// Value 从一行里读一个带类型的列。
// 缺列和 NULL 返回零值。转换失败是否返回错误与 Assign 相同。
// gconv 覆盖的类型失败时返回零值和 nil，例如整数列读到 "not-a-number" 得到 0, nil。
func Value[T any](record Record, field gooq.Field[T]) (T, error) {
	var zero T
	if record == nil {
		return zero, nil
	}
	value, ok := record[field.ColumnName()]
	if !ok {
		return zero, nil
	}
	var out T
	if err := Assign(&out, value); err != nil {
		return zero, err
	}
	return out, nil
}

// ColumnOf 按结果顺序读出每一行的同一列。转换规则与 Value 相同。
func ColumnOf[T any](result Result, field gooq.Field[T]) ([]T, error) {
	out := make([]T, 0, len(result))
	for _, row := range result {
		value, err := Value(row, field)
		if err != nil {
			return nil, err
		}
		out = append(out, value)
	}
	return out, nil
}

// Cell 返回某一列的动态视图。
// nil 记录、缺列和 NULL 都是 IsNil。
// Int64、Time 这类具名转换会吞掉解析错误，返回零值。
func Cell(record Record, column string) *gvar.Var {
	if record == nil {
		return gvar.New(nil)
	}
	value, ok := record[column]
	if !ok {
		return gvar.New(nil)
	}
	return gvar.New(value)
}

// Struct 把这行填进 *struct 或 **struct。
// 空行且目标结构体已存在时返回 sql.ErrNoRows；
// 目标是 nil 的 **struct 时保持不变。
func (r Record) Struct(pointer any) error {
	if len(r) == 0 {
		rv := reflect.ValueOf(pointer)
		if rv.Kind() == reflect.Pointer && !rv.IsNil() && rv.Elem().Kind() == reflect.Pointer && rv.Elem().IsNil() {
			return nil
		}
		return sql.ErrNoRows
	}
	return gconv.StructTag(map[string]any(r), pointer, "orm")
}

// Structs 把这些行填进 *[]T 或 *[]*T。
func (r Result) Structs(pointer any) error {
	rv := reflect.ValueOf(pointer)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("gooq: Structs destination must be a pointer to a slice")
	}
	return gconv.StructsTag([]Record(r), pointer, "orm")
}
