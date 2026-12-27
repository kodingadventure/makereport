package showcase_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/example/showcase"
	"github.com/kodingadventure/makereport/fiberadapter"
)

const showcaseTemplateCount = 7

func listAll(t *testing.T, store makereport.Storage) []*makereport.Template {
	t.Helper()
	all, err := store.List(context.Background(), 0, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	return all
}

func TestSeed_IsIdempotent(t *testing.T) {
	store := makereport.NewMemoryStorage()

	showcase.Seed(store)
	if got := len(listAll(t, store)); got != showcaseTemplateCount {
		t.Fatalf("first Seed: want %d templates, got %d", showcaseTemplateCount, got)
	}

	showcase.Seed(store)
	if got := len(listAll(t, store)); got != showcaseTemplateCount {
		t.Fatalf("second Seed: want %d templates, got %d", showcaseTemplateCount, got)
	}
}

func TestSeed_SkipsTemplateAlreadyInStore(t *testing.T) {
	store := makereport.NewMemoryStorage()
	existing := makereport.NewTemplate("Font Showcase", "users")
	existing.Description = "pre-existing"
	if err := store.Create(context.Background(), existing); err != nil {
		t.Fatalf("Create: %v", err)
	}

	showcase.Seed(store)

	all := listAll(t, store)
	if len(all) != showcaseTemplateCount {
		t.Fatalf("want %d templates, got %d", showcaseTemplateCount, len(all))
	}
	count := 0
	for _, tpl := range all {
		if tpl.Name == "Font Showcase" {
			count++
			if tpl.Description != "pre-existing" {
				t.Errorf("existing template was overwritten: description %q", tpl.Description)
			}
		}
	}
	if count != 1 {
		t.Errorf("Font Showcase: want 1 copy, got %d", count)
	}
}

func TestSeed_TopsUpStoreWithOtherTemplates(t *testing.T) {
	store := makereport.NewMemoryStorage()
	if err := store.Create(context.Background(), makereport.NewTemplate("Invoice", "invoice-detail")); err != nil {
		t.Fatalf("Create: %v", err)
	}

	showcase.Seed(store)

	if got := len(listAll(t, store)); got != showcaseTemplateCount+1 {
		t.Fatalf("want %d templates, got %d", showcaseTemplateCount+1, got)
	}
}

// newShowcaseApp builds an app with the showcase data sources and templates.
// Fonts are not scanned: embedding them makes each preview slow, and the
// assertions only look at text. The logo image is scanned because a template
// uses it.
func newShowcaseApp(t *testing.T) (*fiber.App, makereport.Storage) {
	t.Helper()
	engine := makereport.New()
	showcase.Register(engine)

	store := makereport.NewMemoryStorage()
	engine.SetStorage(store)
	showcase.Seed(store)

	assets, err := makereport.NewLocalAssetStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalAssetStorage: %v", err)
	}
	engine.SetAssetStorage(assets)
	assets.SetImageDirectory(filepath.Join("..", "images"))
	if err := assets.RescanImages(context.Background()); err != nil {
		t.Fatalf("RescanImages: %v", err)
	}

	app := fiber.New()
	fiberadapter.RegisterRoutes(app, engine)
	return app, store
}

func previewTemplate(t *testing.T, app *fiber.App, tpl *makereport.Template) makereport.PreviewResponse {
	t.Helper()
	body, _ := json.Marshal(makereport.RenderRequest{
		Config:     tpl.Config,
		DataSource: &makereport.DataSourceConfig{Type: tpl.DataSource.Type},
	})
	req := httptest.NewRequest("POST", "/api/render/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 10 * time.Second, FailOnTimeout: true})
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	var preview makereport.PreviewResponse
	if err := json.NewDecoder(resp.Body).Decode(&preview); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK || preview.Error != "" {
		t.Fatalf("preview status %d, error %q", resp.StatusCode, preview.Error)
	}
	return preview
}

// TestTemplates_RenderWithRegisteredDataSources renders every seeded template
// through the preview endpoint against the data sources Register adds.
func TestTemplates_RenderWithRegisteredDataSources(t *testing.T) {
	app, store := newShowcaseApp(t)

	wantText := map[string]string{
		"Continuation Notice Demo":            "Invoice Line Items",
		"Conditional CSS Formatting":          "ORD-002",
		"Font Showcase":                       "Jane Smith",
		"Company Profile (nested data)":       "Engineering",
		"Employee Profiles":                   "Backend Developer",
		"Invoice with Letterhead":             "INV-2024-0042",
		"Product Reviews (nested array test)": "Trail Running Backpack",
	}

	all := listAll(t, store)
	if len(all) != len(wantText) {
		t.Fatalf("seeded %d templates, test covers %d", len(all), len(wantText))
	}
	for _, tpl := range all {
		want, ok := wantText[tpl.Name]
		if !ok {
			t.Errorf("no expectation for template %q", tpl.Name)
			continue
		}
		t.Run(tpl.Name, func(t *testing.T) {
			preview := previewTemplate(t, app, tpl)
			if !strings.Contains(preview.HTML, want) {
				t.Errorf("preview HTML missing %q", want)
			}
			if len(preview.UnresolvedFields) > 0 {
				t.Errorf("unresolved fields: %v", preview.UnresolvedFields)
			}
		})
	}
}
