package datasources_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/example/datasources"
	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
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

	tpl := makereport.NewTemplate("Invoice", "invoice-detail")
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

	withSlug := makereport.NewTemplate("A", "")
	withSlug.Slug = "invoice-default"
	if err := store.Create(ctx, withSlug); err != nil {
		t.Fatalf("create: %v", err)
	}

	noSlug1 := makereport.NewTemplate("B", "")
	noSlug2 := makereport.NewTemplate("C", "")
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

	tpl := makereport.NewTemplate("A", "")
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

func TestSQLiteStorage_UnknownIDAndSlugWrapErrNotFound(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	if _, err := store.Get(ctx, "missing"); !errors.Is(err, makereport.ErrNotFound) {
		t.Errorf("Get: want ErrNotFound, got %v", err)
	}
	if _, err := store.GetBySlug(ctx, "missing"); !errors.Is(err, makereport.ErrNotFound) {
		t.Errorf("GetBySlug: want ErrNotFound, got %v", err)
	}
	if err := store.Update(ctx, makereport.NewTemplate("X", "")); !errors.Is(err, makereport.ErrNotFound) {
		t.Errorf("Update: want ErrNotFound, got %v", err)
	}
}

func TestSQLiteStorage_DuplicateSlugWrapsErrSlugInUse(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	first := makereport.NewTemplate("A", "")
	first.Slug = "invoice"
	if err := store.Create(ctx, first); err != nil {
		t.Fatalf("create: %v", err)
	}

	dup := makereport.NewTemplate("B", "")
	dup.Slug = "invoice"
	err := store.Create(ctx, dup)
	t.Logf("duplicate create error: %v", err)
	if !errors.Is(err, makereport.ErrSlugInUse) {
		t.Errorf("Create duplicate: want ErrSlugInUse, got %v", err)
	}

	other := makereport.NewTemplate("C", "")
	other.Slug = "receipt"
	if err := store.Create(ctx, other); err != nil {
		t.Fatalf("create: %v", err)
	}
	other.Slug = "invoice"
	if err := store.Update(ctx, other); !errors.Is(err, makereport.ErrSlugInUse) {
		t.Errorf("Update duplicate: want ErrSlugInUse, got %v", err)
	}

	// Empty slugs are outside the unique index.
	for _, name := range []string{"D", "E"} {
		if err := store.Create(ctx, makereport.NewTemplate(name, "")); err != nil {
			t.Errorf("create %s with empty slug: %v", name, err)
		}
	}
}

func TestSQLiteStorage_RoundTripsStaticParams(t *testing.T) {
	ctx := context.Background()
	store := newSQLiteStorage(t)

	tpl := makereport.NewTemplate("Invoice", "invoice-detail")
	tpl.Slug = "invoice"
	tpl.DataSource.StaticParams = map[string]interface{}{"invoiceId": "7"}
	if err := store.Create(ctx, tpl); err != nil {
		t.Fatalf("create: %v", err)
	}
	assertStaticParams(t, store, tpl, map[string]interface{}{"invoiceId": "7"})

	tpl.DataSource.StaticParams = map[string]interface{}{"invoiceId": "8", "draft": true}
	if err := store.Update(ctx, tpl); err != nil {
		t.Fatalf("update: %v", err)
	}
	assertStaticParams(t, store, tpl, map[string]interface{}{"invoiceId": "8", "draft": true})

	tpl.DataSource.StaticParams = nil
	if err := store.Update(ctx, tpl); err != nil {
		t.Fatalf("update to nil: %v", err)
	}
	assertStaticParams(t, store, tpl, map[string]interface{}{})
}

// A database created before static_params existed must still load.
func TestSQLiteStorage_ReadsTemplateFromBeforeStaticParams(t *testing.T) {
	ctx := context.Background()
	database := dbtest.Open(t)
	migrations := filepath.Join("..", "db", "migrations")

	older := t.TempDir()
	for _, name := range []string{
		"001_init.sql", "002_report_templates.sql", "003_report_templates_slug.sql",
	} {
		content, err := os.ReadFile(filepath.Join(migrations, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(older, name), content, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	if err := db.RunMigrations(database, older); err != nil {
		t.Fatalf("RunMigrations (older): %v", err)
	}
	if _, err := database.ExecContext(ctx,
		`INSERT INTO report_templates (id, name, data_source) VALUES ('old', 'Old', 'invoice-detail')`,
	); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := db.RunMigrations(database, migrations); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}

	got, err := datasources.NewSQLiteStorage(database).Get(ctx, "old")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.DataSource.Type != "invoice-detail" || len(got.DataSource.StaticParams) != 0 {
		t.Errorf("unexpected data source: %+v", got.DataSource)
	}
}

// assertStaticParams checks every read path returns want for tpl.
func assertStaticParams(
	t *testing.T,
	store *datasources.SQLiteStorage,
	tpl *makereport.Template,
	want map[string]interface{},
) {
	t.Helper()
	ctx := context.Background()

	byID, err := store.Get(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	bySlug, err := store.GetBySlug(ctx, tpl.Slug)
	if err != nil {
		t.Fatalf("GetBySlug: %v", err)
	}
	listed, err := store.List(ctx, 0, 10)
	if err != nil || len(listed) != 1 {
		t.Fatalf("list: %v (%d templates)", err, len(listed))
	}
	for i, got := range []*makereport.Template{byID, bySlug, listed[0]} {
		if !reflect.DeepEqual(got.DataSource.StaticParams, want) {
			t.Errorf("read path %d: static params = %v, want %v", i, got.DataSource.StaticParams, want)
		}
	}
}
