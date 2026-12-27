package makereport

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newRenderBySlugTestApp() (*Engine, *testApp) {
	engine := New()
	app := newTestApp(engine)
	return engine, app
}

func createTemplateForSlugTest(t *testing.T, app *testApp, slug string) map[string]interface{} {
	t.Helper()
	body, _ := json.Marshal(map[string]interface{}{
		"name": "Test Template",
		"slug": slug,
		"config": map[string]interface{}{
			"rawHTML": "<p>Hello {{name}}</p>",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/templates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create template status: want 201, got %d", resp.StatusCode)
	}
	var decoded map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode template: %v", err)
	}
	return decoded
}

func TestRenderPreviewBySlug_Success(t *testing.T) {
	_, app := newRenderBySlugTestApp()
	createTemplateForSlugTest(t, app, "test-preview")

	body, _ := json.Marshal(map[string]interface{}{
		"data": map[string]interface{}{"name": "World"},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/render/preview-by-slug/test-preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("render preview by slug: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("render preview by slug status: want 200, got %d", resp.StatusCode)
	}
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	html, ok := result["html"].(string)
	if !ok {
		t.Fatal("response missing html field")
	}
	if !strings.Contains(html, "Hello World") {
		t.Errorf("preview HTML missing rendered output, got: %s", html)
	}
}

func TestRenderPreviewBySlug_WithData(t *testing.T) {
	_, app := newRenderBySlugTestApp()

	body, _ := json.Marshal(map[string]interface{}{
		"name": "Data Template",
		"slug": "test-data",
		"config": map[string]interface{}{
			"rawHTML": "<p>Item {{id}}: {{label}}</p>",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/templates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create template status: want 201, got %d", resp.StatusCode)
	}

	renderBody, _ := json.Marshal(map[string]interface{}{
		"data": map[string]interface{}{"id": 42, "label": "Acme Corp"},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/render/preview-by-slug/test-data", bytes.NewReader(renderBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatalf("render preview by slug: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("render preview by slug status: want 200, got %d", resp.StatusCode)
	}
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	html := result["html"].(string)
	if !strings.Contains(html, "Item 42: Acme Corp") {
		t.Errorf("preview HTML missing rendered data, got: %s", html)
	}
}

func TestRenderPreviewBySlug_NotFound(t *testing.T) {
	_, app := newRenderBySlugTestApp()

	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest(http.MethodPost, "/api/render/preview-by-slug/does-not-exist", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("render preview by slug: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("render preview by slug status: want 404, got %d", resp.StatusCode)
	}
}

func TestRenderPreviewBySlug_EmptySlug(t *testing.T) {
	_, app := newRenderBySlugTestApp()

	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest(http.MethodPost, "/api/render/preview-by-slug/", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("render preview by slug: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest &&
		resp.StatusCode != http.StatusNotFound &&
		resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("render preview by empty slug: want 400, 404, or 405, got %d", resp.StatusCode)
	}
}

func TestRenderPDFBySlug_NotFound(t *testing.T) {
	_, app := newRenderBySlugTestApp()

	body, _ := json.Marshal(map[string]interface{}{})
	req := httptest.NewRequest(http.MethodPost, "/api/render/pdf-by-slug/does-not-exist", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("render pdf by slug: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("render pdf by slug status: want 404, got %d", resp.StatusCode)
	}
}

func TestRenderPDFBySlug_InvalidBody(t *testing.T) {
	_, app := newRenderBySlugTestApp()
	createTemplateForSlugTest(t, app, "test-pdf-invalid")

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/render/pdf-by-slug/test-pdf-invalid",
		bytes.NewReader([]byte("not json")),
	)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("render pdf by slug: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("render pdf by slug status: want 400, got %d", resp.StatusCode)
	}
}

func TestRenderBySlug_StorageContract(t *testing.T) {
	for _, path := range []string{
		"/api/render/preview-by-slug/",
		"/api/render/pdf-by-slug/",
	} {
		t.Run(path, func(t *testing.T) {
			store, app := newFaultyApp()

			status, body := contractRequest(t, app, http.MethodPost, path+"missing", map[string]interface{}{})
			if status != http.StatusNotFound {
				t.Errorf("unknown slug: want 404, got %d", status)
			}
			if body["error"] != "template not found for slug: missing" {
				t.Errorf("unknown slug body = %v", body)
			}

			store.getBySlugErr = errors.New("db down")
			status, body = contractRequest(t, app, http.MethodPost, path+"any", map[string]interface{}{})
			if status != http.StatusInternalServerError {
				t.Errorf("storage failure: want 500, got %d", status)
			}
			wantCode(t, body, "internal-error")
		})
	}
}
