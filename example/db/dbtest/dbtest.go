// Package dbtest provides shared test helpers for database tests.
package dbtest

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/kodingadventure/makereport/example/db"
)

// Open creates a temporary SQLite database for testing.
// The database is cleaned up automatically when the test finishes.
func Open(t *testing.T) *sql.DB {
	t.Helper()
	database, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}
