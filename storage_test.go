package makereport

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryStorage_GetBySlug(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStorage()

	withSlug := NewTemplate("A", "")
	withSlug.Slug = "invoice-default"
	if err := store.Create(ctx, withSlug); err != nil {
		t.Fatalf("create: %v", err)
	}

	noSlug1 := NewTemplate("B", "")
	noSlug2 := NewTemplate("C", "")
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

func TestMemoryStorage_UnknownIDAndSlugWrapErrNotFound(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStorage()

	if _, err := store.Get(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: want ErrNotFound, got %v", err)
	}
	if _, err := store.GetBySlug(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetBySlug: want ErrNotFound, got %v", err)
	}
	if err := store.Update(ctx, NewTemplate("X", "")); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update: want ErrNotFound, got %v", err)
	}
	if err := store.Delete(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete: want ErrNotFound, got %v", err)
	}
}

func TestMemoryStorage_UpdateKeepsCallerUpdatedAt(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStorage()

	tpl := NewTemplate("A", "")
	if err := store.Create(ctx, tpl); err != nil {
		t.Fatalf("create: %v", err)
	}

	stamp := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	changed := *tpl
	changed.Name = "B"
	changed.UpdatedAt = stamp
	if err := store.Update(ctx, &changed); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := store.Get(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.UpdatedAt.Equal(stamp) {
		t.Errorf("UpdatedAt = %v, want the caller's %v", got.UpdatedAt, stamp)
	}
}

func TestMemoryStorage_DuplicateSlugWrapsErrSlugInUse(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStorage()

	first := NewTemplate("A", "")
	first.Slug = "invoice"
	if err := store.Create(ctx, first); err != nil {
		t.Fatalf("create: %v", err)
	}

	dup := NewTemplate("B", "")
	dup.Slug = "invoice"
	if err := store.Create(ctx, dup); !errors.Is(err, ErrSlugInUse) {
		t.Errorf("Create duplicate: want ErrSlugInUse, got %v", err)
	}

	other := NewTemplate("C", "")
	other.Slug = "receipt"
	if err := store.Create(ctx, other); err != nil {
		t.Fatalf("create: %v", err)
	}
	moved := *other
	moved.Slug = "invoice"
	if err := store.Update(ctx, &moved); !errors.Is(err, ErrSlugInUse) {
		t.Errorf("Update duplicate: want ErrSlugInUse, got %v", err)
	}

	same := *first
	same.Name = "A2"
	if err := store.Update(ctx, &same); err != nil {
		t.Errorf("Update keeping own slug: %v", err)
	}
}

func TestMemoryStorage_EmptySlugsDoNotConflict(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStorage()

	for _, name := range []string{"A", "B"} {
		if err := store.Create(ctx, NewTemplate(name, "")); err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
	}
}

// faultyStorage is a MemoryStorage whose lookups and writes fail on demand.
type faultyStorage struct {
	*MemoryStorage
	getErr, getBySlugErr, createErr, updateErr error
}

func (f *faultyStorage) Get(ctx context.Context, id string) (*Template, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.MemoryStorage.Get(ctx, id)
}

func (f *faultyStorage) GetBySlug(ctx context.Context, slug string) (*Template, error) {
	if f.getBySlugErr != nil {
		return nil, f.getBySlugErr
	}
	return f.MemoryStorage.GetBySlug(ctx, slug)
}

func (f *faultyStorage) Create(ctx context.Context, t *Template) error {
	if f.createErr != nil {
		return f.createErr
	}
	return f.MemoryStorage.Create(ctx, t)
}

func (f *faultyStorage) Update(ctx context.Context, t *Template) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	return f.MemoryStorage.Update(ctx, t)
}

func newFaultyApp() (*faultyStorage, *testApp) {
	store := &faultyStorage{MemoryStorage: NewMemoryStorage()}
	engine := New()
	engine.SetStorage(store)
	return store, newTestApp(engine)
}
