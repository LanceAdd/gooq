package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/dialect/sqlite"
)

const fakeSQLDriverName = "gooq-fake-sql"

type fakeDriver struct{}

func (fakeDriver) Names() []string                     { return []string{"sqlite"} }
func (fakeDriver) Dialect() gooq.DialectSpec           { return sqlite.Spec{} }
func (fakeDriver) SQLDriver() string                   { return fakeSQLDriverName }
func (fakeDriver) Underlying() driver.Driver           { return fakeSQLDriver{} }
func (fakeDriver) DSN(link ParsedLink) (string, error) { return link.Name, nil }
func (fakeDriver) ApplySession(dsn string, cfg Config) (string, error) {
	return dsn, nil
}
func (fakeDriver) Tables(context.Context, Queryer) ([]string, error) { return nil, nil }
func (fakeDriver) Columns(context.Context, Queryer, string) ([]Column, error) {
	return nil, nil
}
func (fakeDriver) SchemaSQL(string) (string, error) { return "", nil }

type fakeSQLDriver struct{}

func (fakeSQLDriver) Open(string) (driver.Conn, error) { return fakeConn{}, nil }

type fakeConn struct{}

func (fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fake driver: prepare is not supported")
}
func (fakeConn) Close() error { return nil }
func (fakeConn) Begin() (driver.Tx, error) {
	return nil, errors.New("fake driver: begin is not supported")
}
func (fakeConn) Ping(context.Context) error { return nil }

func init() {
	sql.Register(fakeSQLDriverName, fakeSQLDriver{})
	if err := Register(fakeDriver{}); err != nil {
		panic(err)
	}
}
