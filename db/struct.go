package db

import (
	"database/sql"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unicode"
)

// Struct 把这行填进 *struct 或 **struct。
// 字段按 orm tag 或字段名匹配列名（忽略大小写和符号），匿名嵌入的 struct 展平。
// 每个列值经 ScanValue 写入字段，转换失败返回错误。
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
	rv := reflect.ValueOf(pointer)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("gooq: Struct destination must be a non-nil pointer")
	}
	target := rv.Elem()
	if target.Kind() == reflect.Pointer {
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		target = target.Elem()
	}
	if target.Kind() != reflect.Struct {
		return fmt.Errorf("gooq: Struct destination must point to a struct")
	}
	return fillStruct(r, target)
}

// Structs 把这些行填进 *[]T 或 *[]*T。
func (r Result) Structs(pointer any) error {
	rv := reflect.ValueOf(pointer)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("gooq: Structs destination must be a pointer to a slice")
	}
	if len(r) == 0 {
		return nil
	}
	slice := rv.Elem()
	elemType := slice.Type().Elem()
	isPointer := elemType.Kind() == reflect.Pointer
	baseType := elemType
	if isPointer {
		baseType = elemType.Elem()
	}
	if baseType.Kind() != reflect.Struct {
		return fmt.Errorf("gooq: Structs destination must be a pointer to a slice of structs")
	}
	out := reflect.MakeSlice(slice.Type(), len(r), len(r))
	for i, row := range r {
		elem := out.Index(i)
		if isPointer {
			elem.Set(reflect.New(baseType))
			elem = elem.Elem()
		}
		if err := fillStruct(row, elem); err != nil {
			return err
		}
	}
	slice.Set(out)
	return nil
}

type structField struct {
	column string
	index  []int
}

var structFieldCache sync.Map

func structFieldsOf(t reflect.Type) []structField {
	if cached, ok := structFieldCache.Load(t); ok {
		return cached.([]structField)
	}
	fields := collectStructFields(t, nil)
	structFieldCache.Store(t, fields)
	return fields
}

func collectStructFields(t reflect.Type, index []int) []structField {
	var fields []structField
	for i := range t.NumField() {
		field := t.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue
		}
		tag := strings.TrimSpace(field.Tag.Get("orm"))
		if tag == "-" {
			continue
		}
		path := append(slices.Clone(index), i)
		if field.Anonymous && !isCellType(field.Type) {
			base := field.Type
			for base.Kind() == reflect.Pointer {
				base = base.Elem()
			}
			if base.Kind() == reflect.Struct {
				fields = append(fields, collectStructFields(base, path)...)
				continue
			}
		}
		if field.PkgPath != "" {
			continue
		}
		column := tag
		if column == "" {
			column = field.Name
		}
		fields = append(fields, structField{column: column, index: path})
	}
	return fields
}

func isCellType(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return isCellStruct(t)
}

func fillStruct(record Record, rv reflect.Value) error {
	fields := structFieldsOf(rv.Type())
	var normalized map[string]any
	for _, field := range fields {
		value, ok := record[field.column]
		if !ok {
			if normalized == nil {
				normalized = make(map[string]any, len(record))
				for column, item := range record {
					normalized[normalizeColumn(column)] = item
				}
			}
			value, ok = normalized[normalizeColumn(field.column)]
		}
		if !ok {
			continue
		}
		target, ok := fieldByIndex(rv, field.index)
		if !ok || !target.CanAddr() {
			continue
		}
		if err := ScanValue(value, target.Addr().Interface()); err != nil {
			return fmt.Errorf("gooq: column %q: %w", field.column, err)
		}
	}
	return nil
}

func fieldByIndex(rv reflect.Value, index []int) (reflect.Value, bool) {
	for i, idx := range index {
		if i > 0 && rv.Kind() == reflect.Pointer {
			if rv.IsNil() {
				if !rv.CanSet() {
					return reflect.Value{}, false
				}
				rv.Set(reflect.New(rv.Type().Elem()))
			}
			rv = rv.Elem()
		}
		rv = rv.Field(idx)
	}
	return rv, true
}

func normalizeColumn(name string) string {
	var builder strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(unicode.ToLower(r))
		}
	}
	return builder.String()
}
