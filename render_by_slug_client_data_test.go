package makereport

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// paramEchoSource renders its received static params as the "name" field.
type paramEchoSource struct{}

func (paramEchoSource) Fetch(_ context.Context, params map[string]interface{}) (interface{}, error) {
	name, _ := params["who"].(string)
	return map[string]interface{}{"name": "stored:" + name}, nil
}

func (paramEchoSource) TestConnection(context.Context) error { return nil }

func newSlugClientDataApp(t *testing.T, allow bool) *testApp {
	t.Helper()
	engine, app := newRenderBySlugTestApp()
	engine.RegisterDataSource("echo", paramEchoSource{})
	engine.SetAllowSlugClientData(allow)

	body, _ := json.Marshal(map[string]interface{}{
		"name":   "Official",
		"slug":   "official",
		"config": map[string]interface{}{"rawHTML": "<p>Hello {{name}}</p>"},
		"dataSource": map[string]interface{}{
			"type":         "echo",
			"staticParams": map[string]interface{}{"who": "template"},
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/templates", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create template: %v, status %v", err, resp)
	}
	return app
}

func postSlug(t *testing.T, app *testApp, path string, body map[string]interface{}) (int, string) {
	t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(out)
}

func TestRenderBySlug_ClientDataAllowedByDefault(t *testing.T) {
	app := newSlugClientDataApp(t, true)
	status, out := postSlug(t, app, "/api/render/preview-by-slug/official",
		map[string]interface{}{"data": map[string]interface{}{"name": "client"}})
	if status != http.StatusOK || !strings.Contains(out, "Hello client") {
		t.Errorf("want 200 rendered from client data, got %d %s", status, out)
	}
}

func TestRenderBySlug_StoredStaticParamsUsedWhenBodyHasNone(t *testing.T) {
	app := newSlugClientDataApp(t, true)
	status, out := postSlug(t, app, "/api/render/preview-by-slug/official", map[string]interface{}{})
	if status != http.StatusOK || !strings.Contains(out, "Hello stored:template") {
		t.Errorf("want stored params used, got %d %s", status, out)
	}
	status, out = postSlug(t, app, "/api/render/preview-by-slug/official",
		map[string]interface{}{"staticParams": map[string]interface{}{"who": "caller"}})
	if status != http.StatusOK || !strings.Contains(out, "Hello stored:caller") {
		t.Errorf("want caller params to win when allowed, got %d %s", status, out)
	}
}

func TestRenderBySlug_ClientDataRejectedWhenDisabled(t *testing.T) {
	app := newSlugClientDataApp(t, false)
	const want = "client data is not accepted for by-slug rendering"

	for _, path := range []string{
		"/api/render/preview-by-slug/official",
		"/api/render/pdf-by-slug/official",
	} {
		for name, body := range map[string]map[string]interface{}{
			"data":         {"data": map[string]interface{}{"name": "client"}},
			"staticParams": {"staticParams": map[string]interface{}{"who": "caller"}},
		} {
			status, out := postSlug(t, app, path, body)
			if status != http.StatusForbidden || !strings.Contains(out, want) {
				t.Errorf("%s with %s: want 403 %q, got %d %s", path, name, want, status, out)
			}
		}
	}

	status, out := postSlug(t, app, "/api/render/preview-by-slug/official", map[string]interface{}{})
	if status != http.StatusOK || !strings.Contains(out, "Hello stored:template") {
		t.Errorf("empty body: want 200 from stored params, got %d %s", status, out)
	}
}
