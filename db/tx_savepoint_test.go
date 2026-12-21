package db

import (
	"testing"

	"github.com/lanceadd/gooq/dialect/dm"
	"github.com/lanceadd/gooq/dialect/mysql"
	"github.com/lanceadd/gooq/dialect/sqlite"
)

func TestReleaseSavepointCapability(t *testing.T) {
	if supportsReleaseSavepoint(dm.Spec{}) {
		t.Fatal("dm must not release savepoints")
	}
	if !supportsReleaseSavepoint(mysql.Spec{}) || !supportsReleaseSavepoint(sqlite.Spec{}) {
		t.Fatal("dialects without ReleaseSavepoint fall back to releasing")
	}
}
