package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/example/db"
	"github.com/kodingadventure/makereport/example/db/dbtest"
	"github.com/kodingadventure/makereport/example/handlers"
	"github.com/kodingadventure/makereport/example/seeds"
)

func pdfEngineAvailable() bool {
	info, err := makereport.CheckPDFEngine(context.Background(), "")
	return err == nil && info.Ready()
}

func setupTestApp(t *testing.T) *fiber.App {
	t.Helper()
	database := dbtest.Open(t)
	if err := db.RunMigrations(database, filepath.Join("db", "migrations")); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	if err := seeds.Run(database); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return setupApp(database)
}

func decode[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return v
}

// createTestInvoice posts a new invoice for company 1 (seeded "Acme Corp")
// and returns the decoded response.
func createTestInvoice(t *testing.T, app *fiber.App) handlers.Invoice {
	t.Helper()
	payload := handlers.CreateInvoiceRequest{
		CompanyID: 1,
		Date:      "2025-09-01",
		DueDate:   "2025-09-30",
		Notes:     "Print flow test invoice",
		Lines: []handlers.CreateInvoiceLineRequest{
			{Description: "Consulting", Quantity: 2, UnitPrice: 750000},
		},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/invoices", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create invoice status: want 201, got %d", resp.StatusCode)
	}
	return decode[handlers.Invoice](t, resp)
}

// getInvoiceTemplateBySlug fetches the full stored template by its stable slug.
func getInvoiceTemplateBySlug(t *testing.T, app *fiber.App) makereport.Template {
	t.Helper()
	req := httptest.NewRequest("GET", "/designer/api/templates/by-slug/invoice-default", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("get template by slug: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get template by slug status: want 200, got %d", resp.StatusCode)
	}
	return decode[makereport.Template](t, resp)
}

// TestPrintFlow_CreateInvoicePreviewAndDownloadPDF drives the same flow the
// invoice detail page's Print modal performs: create an invoice, look up the
// invoice template by slug, render an HTML preview, then render a PDF.
func TestPrintFlow_CreateInvoicePreviewAndDownloadPDF(t *testing.T) {
	app := setupTestApp(t)

	invoice := createTestInvoice(t, app)
	template := getInvoiceTemplateBySlug(t, app)

	renderReq := makereport.RenderRequest{
		Config: template.Config,
		DataSource: &makereport.DataSourceConfig{
			Type:         "invoice-detail",
			StaticParams: map[string]any{"id": float64(invoice.ID)},
		},
	}
	renderBody, _ := json.Marshal(renderReq)

	req := httptest.NewRequest("POST", "/designer/api/render/preview", bytes.NewReader(renderBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("render preview: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("render preview status: want 200, got %d", resp.StatusCode)
	}
	preview := decode[makereport.PreviewResponse](t, resp)
	if !strings.Contains(preview.HTML, invoice.Number) {
		t.Errorf("preview HTML missing invoice number %q", invoice.Number)
	}
	if !strings.Contains(preview.HTML, "Acme Corp") {
		t.Error("preview HTML missing company name — nested company data not resolved")
	}

	if !pdfEngineAvailable() {
		t.Skip("no PDF engine available")
	}

	req = httptest.NewRequest("POST", "/designer/api/render/pdf", bytes.NewReader(renderBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("render pdf: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("render pdf status: want 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/pdf" {
		t.Errorf("content-type: want application/pdf, got %q", ct)
	}
	pdfBytes := make([]byte, 4)
	if _, err := resp.Body.Read(pdfBytes); err != nil {
		t.Fatalf("read pdf body: %v", err)
	}
	if string(pdfBytes) != "%PDF" {
		t.Errorf("pdf body: want to start with %%PDF, got %q", pdfBytes)
	}
}

// TestSetupApp_ListsExampleAndShowcaseTemplates checks that a fresh app holds
// the example templates plus the showcase ones, with the showcase data
// sources registered next to the example's own.
func TestSetupApp_ListsExampleAndShowcaseTemplates(t *testing.T) {
	app := setupTestApp(t)

	req := httptest.NewRequest("GET", "/designer/api/templates?limit=100", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("list templates: %v", err)
	}
	list := decode[struct {
		Data []makereport.Template `json:"data"`
	}](t, resp)

	names := map[string]bool{}
	for _, tpl := range list.Data {
		names[tpl.Name] = true
	}
	for _, want := range []string{"Invoice", "Payment Receipt", "Font Showcase", "Product Reviews (nested array test)"} {
		if !names[want] {
			t.Errorf("template %q missing from list", want)
		}
	}
	if len(list.Data) != 11 {
		t.Errorf("template count: want 11 (4 example + 7 showcase), got %d", len(list.Data))
	}

	req = httptest.NewRequest("GET", "/designer/api/data-sources", nil)
	resp, err = app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("list data sources: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("list data sources status: %d", resp.StatusCode)
	}
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	for _, want := range []string{"invoice-detail", "products", "users"} {
		if !strings.Contains(buf.String(), `"`+want+`"`) {
			t.Errorf("data source %q not listed: %s", want, buf.String())
		}
	}
}
