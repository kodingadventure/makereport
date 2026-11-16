package goweasy

import (
	"context"
	"testing"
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
