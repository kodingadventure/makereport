package goweasy

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTemplatesTestApp() (*Goweasy, *testApp) {
	gw := New()
	app := newTestApp(gw)
	return gw, app
}

func createTemplateJSON(
	t *testing.T, app *testApp, body map[string]interface{},
) (*http.Response, map[string]interface{}) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/templates", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	var decoded map[string]interface{}
	if resp.StatusCode < 300 {
		if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
	return resp, decoded
}

func TestCreateTemplate_EmptySlugAllowedForMultiple(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp1, _ := createTemplateJSON(t, app, map[string]interface{}{"name": "A"})
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first create: expected 201, got %d", resp1.StatusCode)
	}

	resp2, _ := createTemplateJSON(t, app, map[string]interface{}{"name": "B"})
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("second create with empty slug: expected 201, got %d", resp2.StatusCode)
	}
}

func TestCreateTemplate_DuplicateSlugRejected(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp1, _ := createTemplateJSON(t, app, map[string]interface{}{"name": "A", "slug": "invoice-default"})
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first create: expected 201, got %d", resp1.StatusCode)
	}

	resp2, _ := createTemplateJSON(t, app, map[string]interface{}{"name": "B", "slug": "invoice-default"})
	if resp2.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate slug create: expected 409, got %d", resp2.StatusCode)
	}
}

func TestUpdateTemplate_DuplicateSlugRejected(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp1, tpl1 := createTemplateJSON(t, app, map[string]interface{}{"name": "A", "slug": "slug-a"})
	if resp1.StatusCode != http.StatusCreated {
		t.Fatalf("first create: expected 201, got %d", resp1.StatusCode)
	}
	resp2, tpl2 := createTemplateJSON(t, app, map[string]interface{}{"name": "B", "slug": "slug-b"})
	if resp2.StatusCode != http.StatusCreated {
		t.Fatalf("second create: expected 201, got %d", resp2.StatusCode)
	}
	_ = tpl1

	updateBody, _ := json.Marshal(map[string]interface{}{"slug": "slug-a"})
	req := httptest.NewRequest(http.MethodPut, "/api/templates/"+tpl2["id"].(string), bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("update to duplicate slug: expected 409, got %d", resp.StatusCode)
	}
}

func TestUpdateTemplate_CanClearSlugToEmpty(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp, tpl := createTemplateJSON(t, app, map[string]interface{}{"name": "A", "slug": "slug-a"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}

	updateBody, _ := json.Marshal(map[string]interface{}{"slug": ""})
	req := httptest.NewRequest(http.MethodPut, "/api/templates/"+tpl["id"].(string), bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	respUpdate, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if respUpdate.StatusCode != http.StatusOK {
		t.Fatalf("clear slug: expected 200, got %d", respUpdate.StatusCode)
	}
	var updated map[string]interface{}
	if err := json.NewDecoder(respUpdate.Body).Decode(&updated); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if updated["slug"] != "" {
		t.Errorf("expected slug cleared to empty, got %q", updated["slug"])
	}
}

func TestGetTemplateBySlug_ResolvesAndRejectsEmptyAndMissing(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp, tpl := createTemplateJSON(t, app, map[string]interface{}{"name": "A", "slug": "invoice-default"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}

	getResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/templates/by-slug/invoice-default", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("get by slug: expected 200, got %d", getResp.StatusCode)
	}
	var found map[string]interface{}
	if err := json.NewDecoder(getResp.Body).Decode(&found); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if found["id"] != tpl["id"] {
		t.Errorf("expected id %v, got %v", tpl["id"], found["id"])
	}

	notFoundResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/templates/by-slug/does-not-exist", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	if notFoundResp.StatusCode != http.StatusNotFound {
		t.Errorf("get missing slug: expected 404, got %d", notFoundResp.StatusCode)
	}
}

func TestGetTemplateByEmptySlug_Rejected(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/templates/by-slug/", nil))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	// Either the route doesn't match (404) or it matches with empty slug (400)
	// — both are acceptable "not treated as a valid lookup" outcomes.
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusNotFound {
		t.Errorf("get by empty slug: expected 400 or 404, got %d", resp.StatusCode)
	}
}
