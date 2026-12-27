package handlers_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
	"github.com/kodingadventure/makereport/example/handlers"
	"github.com/kodingadventure/makereport/example/seeds"
)

func setupStore(t *testing.T) *handlers.Store {
	t.Helper()
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("..", "db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}
	return handlers.NewStore(database)
}

func TestStore_ListInvoices(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	invoices, total, err := store.ListInvoices(ctx, handlers.ListParams{Skip: 0, Limit: 10})
	if err != nil {
		t.Fatalf("ListInvoices: %v", err)
	}
	if total != 6 {
		t.Errorf("total invoices: want 6, got %d", total)
	}
	if len(invoices) != 6 {
		t.Errorf("returned invoices: want 6, got %d", len(invoices))
	}
	for _, inv := range invoices {
		if inv.CompanyName == "" {
			t.Errorf("invoice %d missing company_name", inv.ID)
		}
	}
}

func TestStore_ListInvoices_Pagination(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	invoices, total, err := store.ListInvoices(ctx, handlers.ListParams{Skip: 0, Limit: 2})
	if err != nil {
		t.Fatalf("ListInvoices: %v", err)
	}
	if total != 6 {
		t.Errorf("total: want 6, got %d", total)
	}
	if len(invoices) != 2 {
		t.Errorf("returned: want 2, got %d", len(invoices))
	}

	invoices2, _, err := store.ListInvoices(ctx, handlers.ListParams{Skip: 4, Limit: 2})
	if err != nil {
		t.Fatalf("ListInvoices page 2: %v", err)
	}
	if len(invoices2) != 2 {
		t.Errorf("page 2 returned: want 2, got %d", len(invoices2))
	}
	if invoices[0].ID == invoices2[0].ID {
		t.Error("page 1 and page 2 should not start with the same invoice")
	}
}

func TestStore_CreateInvoice(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	req := handlers.CreateInvoiceRequest{
		CompanyID: 1,
		Number:    "INV-TEST-001",
		Date:      "2025-08-01",
		DueDate:   "2025-08-31",
		Notes:     "Test invoice",
		Lines: []handlers.CreateInvoiceLineRequest{
			{Description: "Item A", Quantity: 2, UnitPrice: 100000},
			{Description: "Item B", Quantity: 1, UnitPrice: 50000},
		},
	}

	inv, err := store.CreateInvoice(ctx, req)
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if inv.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if inv.Number != "INV-TEST-001" {
		t.Errorf("number: want INV-TEST-001, got %s", inv.Number)
	}
	if inv.Subtotal != 250000 {
		t.Errorf("subtotal: want 250000, got %f", inv.Subtotal)
	}
	if len(inv.Lines) != 2 {
		t.Errorf("lines: want 2, got %d", len(inv.Lines))
	}
}

func TestStore_GetInvoice(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	inv, err := store.GetInvoice(ctx, 1)
	if err != nil {
		t.Fatalf("GetInvoice: %v", err)
	}
	if inv.Number != "INV-2025-001" {
		t.Errorf("number: want INV-2025-001, got %s", inv.Number)
	}
	if inv.CompanyName != "Acme Corp" {
		t.Errorf("company_name: want Acme Corp, got %s", inv.CompanyName)
	}
	if len(inv.Lines) == 0 {
		t.Error("expected non-empty lines")
	}
	if len(inv.Payments) == 0 {
		t.Error("expected non-empty payments")
	}
}

func TestStore_GetInvoice_NotFound(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	_, err := store.GetInvoice(ctx, 9999)
	if err != handlers.ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestStore_UpdateInvoice(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	req := handlers.UpdateInvoiceRequest{
		CompanyID: 1,
		Number:    "INV-2025-001-UPD",
		Date:      "2025-01-15",
		DueDate:   "2025-02-28",
		Status:    "sent",
		Notes:     "Updated notes",
		Lines: []handlers.CreateInvoiceLineRequest{
			{Description: "Updated item", Quantity: 3, UnitPrice: 150000},
		},
	}

	inv, err := store.UpdateInvoice(ctx, 1, req)
	if err != nil {
		t.Fatalf("UpdateInvoice: %v", err)
	}
	if inv.Number != "INV-2025-001-UPD" {
		t.Errorf("number: want INV-2025-001-UPD, got %s", inv.Number)
	}
	if inv.Status != "sent" {
		t.Errorf("status: want sent, got %s", inv.Status)
	}
	if len(inv.Lines) != 1 {
		t.Errorf("lines: want 1, got %d", len(inv.Lines))
	}
}

func TestStore_DeleteInvoice(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	err := store.DeleteInvoice(ctx, 1)
	if err != nil {
		t.Fatalf("DeleteInvoice: %v", err)
	}

	_, err = store.GetInvoice(ctx, 1)
	if err != handlers.ErrNotFound {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStore_ListCompanies(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	companies, err := store.ListCompanies(ctx)
	if err != nil {
		t.Fatalf("ListCompanies: %v", err)
	}
	if len(companies) != 3 {
		t.Errorf("want 3 companies, got %d", len(companies))
	}
}

func TestStore_GetCompany(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	company, err := store.GetCompany(ctx, 1)
	if err != nil {
		t.Fatalf("GetCompany: %v", err)
	}
	if company.Name != "Acme Corp" {
		t.Errorf("name: want Acme Corp, got %s", company.Name)
	}
	if company.InvoiceCount == 0 {
		t.Error("expected non-zero invoice_count")
	}
}

func TestStore_GetCompany_NotFound(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	_, err := store.GetCompany(ctx, 9999)
	if err != handlers.ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}

func TestStore_ListPayments(t *testing.T) {
	store := setupStore(t)
	ctx := context.Background()

	payments, err := store.ListPayments(ctx)
	if err != nil {
		t.Fatalf("ListPayments: %v", err)
	}
	if len(payments) != 4 {
		t.Errorf("want 4 payments, got %d", len(payments))
	}
	for _, p := range payments {
		if p.InvoiceNumber == "" {
			t.Errorf("payment %d missing invoice_number", p.ID)
		}
	}
}
