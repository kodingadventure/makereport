package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
	"github.com/kodingadventure/makereport/example/handlers"
	"github.com/kodingadventure/makereport/example/seeds"
)

func setupApp(t *testing.T) *fiber.App {
	t.Helper()
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("..", "db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if err := seeds.Run(database); err != nil {
		t.Fatalf("Seed: %v", err)
	}

	app := fiber.New()
	store := handlers.NewStore(database)
	handlers.RegisterRoutes(app, store)
	return app
}

func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return v
}

func TestHandler_ListInvoices(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/invoices", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	type listResponse struct {
		Total int                `json:"total"`
		Items []handlers.Invoice `json:"items"`
	}
	body := decode[listResponse](t, resp)
	if body.Total != 6 {
		t.Errorf("total: want 6, got %d", body.Total)
	}
	if len(body.Items) != 6 {
		t.Errorf("items: want 6, got %d", len(body.Items))
	}
}

func TestHandler_ListInvoices_Pagination(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/invoices?skip=0&limit=2", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}

	type listResponse struct {
		Total int                `json:"total"`
		Items []handlers.Invoice `json:"items"`
	}
	body := decode[listResponse](t, resp)
	if len(body.Items) != 2 {
		t.Errorf("items: want 2, got %d", len(body.Items))
	}
}

func TestHandler_CreateInvoice(t *testing.T) {
	app := setupApp(t)

	payload := handlers.CreateInvoiceRequest{
		CompanyID: 1,
		Date:      "2025-09-01",
		DueDate:   "2025-09-30",
		Notes:     "New test invoice",
		Lines: []handlers.CreateInvoiceLineRequest{
			{Description: "Service A", Quantity: 1, UnitPrice: 500000},
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/api/invoices", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 201 {
		t.Errorf("status: want 201, got %d", resp.StatusCode)
	}

	inv := decode[handlers.Invoice](t, resp)
	if inv.ID == 0 {
		t.Error("expected non-zero ID")
	}
	if inv.Number == "" {
		t.Error("expected auto-generated invoice number")
	}
}

func TestHandler_CreateInvoice_BadRequest(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("POST", "/api/invoices", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 400 {
		t.Errorf("status: want 400, got %d", resp.StatusCode)
	}
}

func TestHandler_GetInvoice(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/invoices/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	inv := decode[handlers.Invoice](t, resp)
	if inv.Number != "INV-2025-001" {
		t.Errorf("number: want INV-2025-001, got %s", inv.Number)
	}
	if len(inv.Lines) == 0 {
		t.Error("expected non-empty lines")
	}
	if len(inv.Payments) == 0 {
		t.Error("expected non-empty payments")
	}
}

func TestHandler_GetInvoice_NotFound(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/invoices/9999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("status: want 404, got %d", resp.StatusCode)
	}
}

func TestHandler_UpdateInvoice(t *testing.T) {
	app := setupApp(t)

	payload := handlers.UpdateInvoiceRequest{
		CompanyID: 1,
		Number:    "INV-2025-001-UPD",
		Date:      "2025-01-15",
		DueDate:   "2025-02-28",
		Status:    "sent",
		Notes:     "Updated",
		Lines: []handlers.CreateInvoiceLineRequest{
			{Description: "Updated item", Quantity: 2, UnitPrice: 100000},
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest("PUT", "/api/invoices/1", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	inv := decode[handlers.Invoice](t, resp)
	if inv.Number != "INV-2025-001-UPD" {
		t.Errorf("number: want INV-2025-001-UPD, got %s", inv.Number)
	}
}

func TestHandler_DeleteInvoice(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("DELETE", "/api/invoices/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 204 {
		t.Errorf("status: want 204, got %d", resp.StatusCode)
	}

	req = httptest.NewRequest("GET", "/api/invoices/1", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("after delete: want 404, got %d", resp.StatusCode)
	}
}

func TestHandler_DeleteInvoice_NotFound(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("DELETE", "/api/invoices/9999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("status: want 404, got %d", resp.StatusCode)
	}
}

func TestHandler_ListCompanies(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/companies", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	companies := decode[[]handlers.Company](t, resp)
	if len(companies) != 3 {
		t.Errorf("want 3 companies, got %d", len(companies))
	}
}

func TestHandler_GetCompany(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/companies/1", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	c := decode[handlers.CompanyDetail](t, resp)
	if c.Name != "Acme Corp" {
		t.Errorf("name: want Acme Corp, got %s", c.Name)
	}
	if c.InvoiceCount == 0 {
		t.Error("expected non-zero invoice_count")
	}
}

func TestHandler_GetCompany_NotFound(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/companies/9999", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 404 {
		t.Errorf("status: want 404, got %d", resp.StatusCode)
	}
}

func TestHandler_ListPayments(t *testing.T) {
	app := setupApp(t)

	req := httptest.NewRequest("GET", "/api/payments", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status: want 200, got %d", resp.StatusCode)
	}

	payments := decode[[]handlers.Payment](t, resp)
	if len(payments) != 4 {
		t.Errorf("want 4 payments, got %d", len(payments))
	}
}
