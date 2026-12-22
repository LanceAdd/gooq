package db

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestAssignCell(t *testing.T) {
	var when time.Time
	if err := Assign("not-a-time", &when); err == nil || !when.IsZero() {
		t.Fatalf("bad time err=%v value=%v", err, when)
	}
	parsed, err := assignTime("2026-10-10T08:30:00Z")
	if err != nil || parsed.UTC().Format(time.RFC3339) != "2026-10-10T08:30:00Z" {
		t.Fatalf("rfc3339 %s err=%v", parsed, err)
	}

	var ns sql.NullString
	if err = Assign("john", &ns); err != nil || !ns.Valid || ns.String != "john" {
		t.Fatalf("null string %+v err=%v", ns, err)
	}
	ns = sql.NullString{String: "keep", Valid: true}
	if err = Assign(nil, &ns); err != nil || ns.Valid {
		t.Fatalf("null string from NULL %+v err=%v", ns, err)
	}

	var nt sql.NullTime
	if err = Assign("2026-10-10 08:30:00", &nt); err != nil || !nt.Valid {
		t.Fatalf("null time %+v err=%v", nt, err)
	}
	if nt.Time.Format("2006-01-02 15:04:05") != "2026-10-10 08:30:00" {
		t.Fatalf("null time value %s", nt.Time)
	}

	var n int
	if err = Assign(int64(7), &n); err != nil || n != 7 {
		t.Fatalf("int %d err=%v", n, err)
	}
	var n2 int
	if err = Assign("not-a-number", &n2); err != nil || n2 != 0 {
		t.Fatalf("invalid int = %d, %v", n2, err)
	}
	var narrow int8
	if err = Assign(int64(128), &narrow); err != nil || narrow != -128 {
		t.Fatalf("overflow int8 = %d err=%v", narrow, err)
	}
	var textPtr *string
	if err = Assign(nil, &textPtr); err != nil || textPtr != nil {
		t.Fatalf("nil string pointer %v err=%v", textPtr, err)
	}

	var raw any
	if err = Assign(int64(1), &raw); err != nil || raw != int64(1) {
		t.Fatalf("any int64 %#v err=%v", raw, err)
	}
	if err = Assign(true, &raw); err != nil || raw != true {
		t.Fatalf("any bool %#v err=%v", raw, err)
	}
	if err = Assign([]byte("1"), &raw); err != nil || string(raw.([]byte)) != "1" {
		t.Fatalf("any bytes %#v err=%v", raw, err)
	}
	raw = int64(1)
	if err = Assign(nil, &raw); err != nil || raw != nil {
		t.Fatalf("any nil %#v err=%v", raw, err)
	}
	var stringer fmt.Stringer
	if err = Assign(int64(1), &stringer); err == nil || !strings.Contains(err.Error(), "cannot assign int64") {
		t.Fatalf("narrow interface err=%v", err)
	}

	var user struct{ Name string }
	if err = CheckValue(&user); err == nil {
		t.Fatal("Value accepted a row struct")
	}
	if err = CheckValue(&when); err != nil {
		t.Fatal(err)
	}
	var times []time.Time
	if err = CheckColumn(&times); err != nil {
		t.Fatal(err)
	}
	var users []struct{ Name string }
	if err = CheckColumn(&users); err == nil {
		t.Fatal("Column accepted a row slice")
	}
}

func assignTime(value string) (time.Time, error) {
	var out time.Time
	err := Assign(value, &out)
	return out, err
}
