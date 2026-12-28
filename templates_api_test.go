package makereport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTemplatesTestApp() (*Engine, *testApp) {
	engine := New()
	app := newTestApp(engine)
	return engine, app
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

func TestUpdateTemplate_RejectedUpdateChangesNothing(t *testing.T) {
	gw, app := newTemplatesTestApp()
	createTemplateJSON(t, app, map[string]interface{}{"name": "A", "slug": "slug-a"})
	_, tpl := createTemplateJSON(t, app, map[string]interface{}{"name": "B", "slug": "slug-b"})
	id := tpl["id"].(string)

	for want, body := range map[int]string{
		http.StatusConflict:   `{"name":"changed","slug":"slug-a"}`,
		http.StatusBadRequest: `{"name":"changed","slug":"slug-c","dataSource":{"type":"nope"}}`,
	} {
		req := httptest.NewRequest(http.MethodPut, "/api/templates/"+id, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if resp.StatusCode != want {
			t.Errorf("%s: want %d, got %d", body, want, resp.StatusCode)
		}
		stored, err := gw.storage.Get(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		if stored.Name != "B" || stored.Slug != "slug-b" {
			t.Errorf("%s: stored template changed to %q, %q", body, stored.Name, stored.Slug)
		}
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

func TestUpdateTemplate_DescriptionClearedOnlyWhenSent(t *testing.T) {
	_, app := newTemplatesTestApp()

	resp, tpl := createTemplateJSON(t, app, map[string]interface{}{"name": "A", "description": "first"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: expected 201, got %d", resp.StatusCode)
	}

	update := func(body map[string]interface{}) map[string]interface{} {
		t.Helper()
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPut, "/api/templates/"+tpl["id"].(string), bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		respUpdate, err := app.Test(req)
		if err != nil {
			t.Fatalf("request failed: %v", err)
		}
		if respUpdate.StatusCode != http.StatusOK {
			t.Fatalf("update: expected 200, got %d", respUpdate.StatusCode)
		}
		var updated map[string]interface{}
		if err := json.NewDecoder(respUpdate.Body).Decode(&updated); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		return updated
	}

	if got := update(map[string]interface{}{"name": "B"})["description"]; got != "first" {
		t.Errorf("omitted description: expected %q kept, got %q", "first", got)
	}
	if got := update(map[string]interface{}{"description": ""})["description"]; got != "" {
		t.Errorf("expected description cleared to empty, got %q", got)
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

// contractRequest sends method path with an optional JSON body and returns
// the status and the decoded JSON object (nil when the body is not one).
func contractRequest(
	t *testing.T, app *testApp, method, path string, body interface{},
) (int, map[string]interface{}) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(raw)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	var decoded map[string]interface{}
	_ = json.NewDecoder(resp.Body).Decode(&decoded)
	return resp.StatusCode, decoded
}

func wantCode(t *testing.T, got map[string]interface{}, code string) {
	t.Helper()
	if got["code"] != code {
		t.Errorf("code = %v, want %q (body %v)", got["code"], code, got)
	}
}

func TestGetTemplate_StorageContract(t *testing.T) {
	store, app := newFaultyApp()

	status, body := contractRequest(t, app, http.MethodGet, "/api/templates/missing", nil)
	if status != http.StatusNotFound {
		t.Errorf("unknown id: want 404, got %d", status)
	}
	wantCode(t, body, "template-not-found")

	store.getErr = errors.New("db down")
	status, body = contractRequest(t, app, http.MethodGet, "/api/templates/any", nil)
	if status != http.StatusInternalServerError {
		t.Errorf("storage failure: want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")
}

func TestGetTemplateBySlug_StorageContract(t *testing.T) {
	store, app := newFaultyApp()

	status, body := contractRequest(t, app, http.MethodGet, "/api/templates/by-slug/missing", nil)
	if status != http.StatusNotFound {
		t.Errorf("unknown slug: want 404, got %d", status)
	}
	wantCode(t, body, "template-not-found")

	store.getBySlugErr = errors.New("db down")
	status, body = contractRequest(t, app, http.MethodGet, "/api/templates/by-slug/any", nil)
	if status != http.StatusInternalServerError {
		t.Errorf("storage failure: want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")
}

func TestCreateTemplate_SlugCheckFailureIs500(t *testing.T) {
	store, app := newFaultyApp()
	store.getBySlugErr = errors.New("db down")

	status, body := contractRequest(t, app, http.MethodPost, "/api/templates",
		map[string]interface{}{"name": "A", "slug": "invoice"})
	if status != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")
	if list, _ := store.List(context.Background(), 0, 10); len(list) != 0 {
		t.Errorf("template was created despite the failed slug check")
	}
}

func TestUpdateTemplate_SlugCheckFailureIs500(t *testing.T) {
	store, app := newFaultyApp()
	_, created := createTemplateJSON(t, app, map[string]interface{}{"name": "A"})
	id := created["id"].(string)

	store.getBySlugErr = errors.New("db down")
	status, body := contractRequest(t, app, http.MethodPut, "/api/templates/"+id,
		map[string]interface{}{"slug": "invoice"})
	if status != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")
}

func TestCreateTemplate_StorageSlugInUseIs409(t *testing.T) {
	store, app := newFaultyApp()
	store.createErr = fmt.Errorf("insert: %w", ErrSlugInUse)

	status, body := contractRequest(t, app, http.MethodPost, "/api/templates",
		map[string]interface{}{"name": "A", "slug": "invoice"})
	if status != http.StatusConflict {
		t.Fatalf("want 409, got %d", status)
	}
	wantCode(t, body, "slug-in-use")
	params, _ := body["params"].(map[string]interface{})
	if params["slug"] != "invoice" {
		t.Errorf("params.slug = %v, want invoice", params["slug"])
	}
}

func TestUpdateTemplate_StorageSlugInUseIs409(t *testing.T) {
	store, app := newFaultyApp()
	_, created := createTemplateJSON(t, app, map[string]interface{}{"name": "A"})
	id := created["id"].(string)

	store.updateErr = fmt.Errorf("update: %w", ErrSlugInUse)
	status, body := contractRequest(t, app, http.MethodPut, "/api/templates/"+id,
		map[string]interface{}{"slug": "invoice"})
	if status != http.StatusConflict {
		t.Fatalf("want 409, got %d", status)
	}
	wantCode(t, body, "slug-in-use")
	params, _ := body["params"].(map[string]interface{})
	if params["slug"] != "invoice" {
		t.Errorf("params.slug = %v, want invoice", params["slug"])
	}
}

func TestCreateAndUpdateTemplate_StorageFailureIs500(t *testing.T) {
	store, app := newFaultyApp()
	_, created := createTemplateJSON(t, app, map[string]interface{}{"name": "A"})
	id := created["id"].(string)

	store.createErr = errors.New("db down")
	status, body := contractRequest(t, app, http.MethodPost, "/api/templates",
		map[string]interface{}{"name": "B"})
	if status != http.StatusInternalServerError {
		t.Errorf("create: want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")

	store.updateErr = errors.New("db down")
	status, body = contractRequest(t, app, http.MethodPut, "/api/templates/"+id,
		map[string]interface{}{"name": "C"})
	if status != http.StatusInternalServerError {
		t.Errorf("update: want 500, got %d", status)
	}
	wantCode(t, body, "internal-error")
}

func TestUpdateTemplate_UnknownIDIs404(t *testing.T) {
	_, app := newFaultyApp()

	status, body := contractRequest(t, app, http.MethodPut, "/api/templates/missing",
		map[string]interface{}{"name": "C"})
	if status != http.StatusNotFound {
		t.Errorf("want 404, got %d", status)
	}
	wantCode(t, body, "template-not-found")
}

func TestUpdateTemplate_StorageNotFoundIs404(t *testing.T) {
	store, app := newFaultyApp()
	_, created := createTemplateJSON(t, app, map[string]interface{}{"name": "A"})
	id := created["id"].(string)

	// The template vanishes between the handler's Get and its Update.
	store.updateErr = fmt.Errorf("update: %w", ErrNotFound)
	status, body := contractRequest(t, app, http.MethodPut, "/api/templates/"+id,
		map[string]interface{}{"name": "C"})
	if status != http.StatusNotFound {
		t.Errorf("want 404, got %d", status)
	}
	wantCode(t, body, "template-not-found")
}
