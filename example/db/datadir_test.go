package db_test

import (
	"testing"

	"github.com/kodingadventure/makereport/example/db"
)

func TestDataDir(t *testing.T) {
	t.Setenv("EXAMPLE_DATA_DIR", "")
	if got := db.DataDir("/default"); got != "/default" {
		t.Errorf("without env: got %q, want /default", got)
	}

	dir := t.TempDir()
	t.Setenv("EXAMPLE_DATA_DIR", dir)
	if got := db.DataDir("/default"); got != dir {
		t.Errorf("with env: got %q, want %q", got, dir)
	}
}
