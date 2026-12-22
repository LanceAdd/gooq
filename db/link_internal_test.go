package db

import "testing"

func TestParseLink(t *testing.T) {
	parsed, err := parseLink("mysql:root:pass@tcp(127.0.0.1:3306)/app?charset=utf8")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Type != "mysql" || parsed.User != "root" || parsed.Name != "app" || parsed.Port != "3306" {
		t.Fatalf("parsed mysql link: %+v", parsed)
	}
	parsed, err = parseLink("sqlite::@file(:memory:)")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Protocol != "file" || parsed.Name != ":memory:" {
		t.Fatalf("parsed sqlite link: %+v", parsed)
	}
	parsed, err = parseLink("pgsql:gooq:gooq@tcp([::1]:5432)/gooq")
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Host != "::1" || parsed.Port != "5432" || parsed.Name != "gooq" {
		t.Fatalf("parsed ipv6 link: %+v", parsed)
	}
}
