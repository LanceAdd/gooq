package db

import (
	"database/sql"
	"fmt"
	"reflect"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
)

var (
	timeType    = reflect.TypeFor[time.Time]()
	scannerType = reflect.TypeFor[sql.Scanner]()
)

// ScanValue 把一个驱动值写进非空指针。
// src 是驱动值，pointer 是目标。NULL 写零值，指针目标写成 nil。
// time.Time 解析失败返回错误。sql.Scanner（包括 sql.Null*）返回 Scan 的错误。
// 不能赋给接口的值返回错误。
// 其余类型走 gconv.Scan：非法文本得到零值，超出目标宽度的整数被截断，这两种都不返回错误。
// 行结构体不是单元格，用 Record.Struct。
func ScanValue(src any, pointer any) error {
	rv := reflect.ValueOf(pointer)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return fmt.Errorf("gooq: assign destination must be a non-nil pointer")
	}
	if !rv.Elem().CanSet() {
		return fmt.Errorf("gooq: destination cannot be set")
	}
	return assignValue(rv.Elem(), src)
}

// CheckValue 报告 dest 不能接收单个单元格的情况。
func CheckValue(dest any) error {
	base, ok := storedType(dest)
	if !ok {
		return fmt.Errorf("gooq: Value destination must be a non-nil pointer")
	}
	if base.Kind() == reflect.Slice || base.Kind() == reflect.Array || base.Kind() == reflect.Map {
		return fmt.Errorf("gooq: Value reads one column; use Column for a slice")
	}
	elem := base
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	if elem.Kind() == reflect.Struct && !isCellStruct(elem) {
		return fmt.Errorf("gooq: Value reads one column; use Record.Struct for a row struct")
	}
	return nil
}

// CheckColumn 报告 dest 不能接收一列单元格的情况。
func CheckColumn(dest any) error {
	base, ok := storedType(dest)
	if !ok || base.Kind() != reflect.Slice {
		return fmt.Errorf("gooq: Column destination must be a pointer to a slice")
	}
	elem := base.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	if elem.Kind() == reflect.Struct && !isCellStruct(elem) {
		return fmt.Errorf("gooq: Column reads one column; use Result.Structs for a row slice")
	}
	return nil
}

func storedType(dest any) (reflect.Type, bool) {
	rv := reflect.ValueOf(dest)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return nil, false
	}
	return rv.Elem().Type(), true
}

func isCellStruct(t reflect.Type) bool {
	if t == timeType {
		return true
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	return t.Implements(scannerType) || reflect.PointerTo(t).Implements(scannerType)
}

func assignValue(dst reflect.Value, src any) error {
	if dst.Kind() == reflect.Pointer {
		if src == nil {
			dst.SetZero()
			return nil
		}
		if dst.IsNil() {
			dst.Set(reflect.New(dst.Type().Elem()))
		}
		return assignValue(dst.Elem(), src)
	}
	if src == nil {
		if scanner, ok := scannerOf(dst); ok {
			return scanner.Scan(nil)
		}
		dst.SetZero()
		return nil
	}
	if dst.Type() == timeType {
		converted, err := toTime(src)
		if err != nil {
			return err
		}
		dst.Set(reflect.ValueOf(converted))
		return nil
	}
	if scanner, ok := scannerOf(dst); ok {
		return scanDriver(scanner, src)
	}
	if dst.Kind() == reflect.Interface {
		value := reflect.ValueOf(src)
		if !value.Type().AssignableTo(dst.Type()) {
			return fmt.Errorf("gooq: cannot assign %T to %s", src, dst.Type())
		}
		dst.Set(value)
		return nil
	}
	if !dst.CanAddr() {
		return fmt.Errorf("gooq: destination cannot be addressed")
	}
	return gconv.Scan(src, dst.Addr().Interface())
}

// scanDriver 把值交给 sql.Scanner。
// database/sql 允许字符串进 NullString，但 NullTime 只收 time.Time。
// 第一次 Scan 失败且值是日期时间字符串时，解析成 time.Time 再试一次。
func scanDriver(scanner sql.Scanner, src any) error {
	err := scanner.Scan(src)
	if err == nil {
		return nil
	}
	text, ok := driverText(src)
	if !ok || text == "" {
		return err
	}
	converted, convErr := timeFromString(text)
	if convErr != nil || converted.IsZero() {
		return err
	}
	if retryErr := scanner.Scan(converted); retryErr != nil {
		return err
	}
	return nil
}

func driverText(src any) (string, bool) {
	switch value := src.(type) {
	case string:
		return value, true
	case []byte:
		return string(value), true
	default:
		return "", false
	}
}

func scannerOf(dst reflect.Value) (sql.Scanner, bool) {
	if !dst.CanAddr() {
		return nil, false
	}
	if dst.Type().Implements(scannerType) {
		return reflect.TypeAssert[sql.Scanner](dst)
	}
	pointer := dst.Addr()
	if pointer.Type().Implements(scannerType) {
		return reflect.TypeAssert[sql.Scanner](pointer)
	}
	return nil, false
}
