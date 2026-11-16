package datasources_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kodingadventure/goweasy"
	"github.com/kodingadventure/goweasy/example/datasources"
	"github.com/kodingadventure/goweasy/example/db"
	"github.com/kodingadventure/goweasy/example/db/dbtest"
)

func newSQLiteStorage(t *testing.T) *datasources.SQLiteStorage {
	t.Helper()
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("..", "db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	return datasources.NewSQLiteStorage(database)
}

func TestSQLiteStorage_CreateGetRoundTripsSlug(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	tpl := goweasy.NewTemplate("Invoice", "invoice-detail")
	tpl.Slug = "invoice-default"
	if err := store.Create(ctx, tpl); err != nil {
		t.Fatalf("create: %v", err)
	}

	got, err := store.Get(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Slug != "invoice-default" {
		t.Errorf("expected slug %q, got %q", "invoice-default", got.Slug)
	}
}

func TestSQLiteStorage_GetBySlug(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	withSlug := goweasy.NewTemplate("A", "")
	withSlug.Slug = "invoice-default"
	if err := store.Create(ctx, withSlug); err != nil {
		t.Fatalf("create: %v", err)
	}

	noSlug1 := goweasy.NewTemplate("B", "")
	noSlug2 := goweasy.NewTemplate("C", "")
	if err := store.Create(ctx, noSlug1); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := store.Create(ctx, noSlug2); err != nil {
		t.Fatalf("create: %v", err)
	}

	found, err := store.GetBySlug(ctx, "invoice-default")
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	if found.ID != withSlug.ID {
		t.Errorf("expected id %s, got %s", withSlug.ID, found.ID)
	}

	if _, err := store.GetBySlug(ctx, "does-not-exist"); err == nil {
		t.Error("expected error for unknown slug, got nil")
	}
}

func TestSQLiteStorage_UpdatePersistsSlug(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	tpl := goweasy.NewTemplate("A", "")
	if err := store.Create(ctx, tpl); err != nil {
		t.Fatalf("create: %v", err)
	}

	tpl.Slug = "new-slug"
	if err := store.Update(ctx, tpl); err != nil {
		t.Fatalf("update: %v", err)
	}

	found, err := store.GetBySlug(ctx, "new-slug")
	if err != nil {
		t.Fatalf("GetBySlug after update: %v", err)
	}
	if found.ID != tpl.ID {
		t.Errorf("expected id %s, got %s", tpl.ID, found.ID)
	}
}
