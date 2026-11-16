package goweasy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const secretErrText = "open /srv/secret/db.sqlite: permission denied"

// failingStorage is a MemoryStorage whose Create and List fail with a
// message a server operator would not want to reach the browser.
type failingStorage struct {
	*MemoryStorage
}

func (failingStorage) Create(context.Context, *Template) error {
	return errors.New(secretErrText)
}

func (failingStorage) List(context.Context, int, int) ([]*Template, error) {
	return nil, errors.New(secretErrText)
}

// stubDataSource returns fixed Fetch and TestConnection results.
type stubDataSource struct {
	fetchErr error
	connErr  error
}

func (s stubDataSource) Fetch(context.Context, map[string]interface{}) (interface{}, error) {
	if s.fetchErr != nil {
		return nil, s.fetchErr
	}
	return map[string]interface{}{"name": "x"}, nil
}

func (s stubDataSource) TestConnection(context.Context) error { return s.connErr }

func newErrorPolicyApp(t *testing.T) (*Goweasy, *testApp, *bytes.Buffer) {
	t.Helper()
	gw := New()
	var logs bytes.Buffer
	gw.SetLogger(slog.New(slog.NewTextHandler(&logs, nil)))
	app := newTestApp(gw)
	return gw, app, &logs
}

func postJSON(t *testing.T, app *testApp, path string, body interface{}) (int, string) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return doRaw(t, app, http.MethodPost, path, raw)
}

func doRaw(t *testing.T, app *testApp, method, path string, raw []byte) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	var decoded map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		t.Fatalf("decode (status %d): %v", resp.StatusCode, err)
	}
	msg, _ := decoded["error"].(string)
	return resp.StatusCode, msg
}

func TestPublicError(t *testing.T) {
	if PublicError(nil) != nil {
		t.Error("PublicError(nil) should be nil")
	}
	inner := errors.New("customer 42 not found")
	err := PublicError(inner)
	if err.Error() != inner.Error() || !errors.Is(err, inner) {
		t.Errorf("PublicError should keep message and unwrap, got %q", err)
	}

	// The message comes from the PublicError, not from an outer wrapper.
	wrapped := errors.Join(errors.New(secretErrText), err)
	msg, ok := publicMessage(wrapped)
	if !ok || msg != "customer 42 not found" {
		t.Errorf("publicMessage = %q, %v", msg, ok)
	}
	if _, ok := publicMessage(errors.New("plain")); ok {
		t.Error("plain error must not be public")
	}
}

func TestErrorPolicy_StorageErrorIsGenericAndLogged(t *testing.T) {
	gw, app, logs := newErrorPolicyApp(t)
	gw.SetStorage(failingStorage{NewMemoryStorage()})

	status, msg := postJSON(t, app, "/api/templates", map[string]interface{}{"name": "T"})
	if status != http.StatusInternalServerError || msg != "internal error" {
		t.Errorf("create: want 500 %q, got %d %q", "internal error", status, msg)
	}
	status, msg = doRaw(t, app, http.MethodGet, "/api/templates", nil)
	if status != http.StatusInternalServerError || msg != "internal error" {
		t.Errorf("list: want 500 %q, got %d %q", "internal error", status, msg)
	}
	if strings.Contains(msg, "/srv/secret") {
		t.Error("response leaks the storage error")
	}
	if !strings.Contains(logs.String(), "/srv/secret/db.sqlite") {
		t.Errorf("log should hold the original error, got: %s", logs.String())
	}
}

func TestErrorPolicy_DataSourceErrors(t *testing.T) {
	gw, app, logs := newErrorPolicyApp(t)
	gw.RegisterDataSource("private", stubDataSource{fetchErr: errors.New(secretErrText)})
	gw.RegisterDataSource("public", stubDataSource{fetchErr: PublicError(errors.New("customer 42 not found"))})
	gw.RegisterDataSource("down", stubDataSource{connErr: errors.New(secretErrText)})
	gw.RegisterDataSource("down-public", stubDataSource{connErr: PublicError(errors.New("vpn is off"))})

	cases := []struct {
		name, path string
		body       interface{}
		status     int
		want       string
	}{
		{"test-fetch private", "/api/data-sources/private/test-fetch", map[string]interface{}{}, 500, "Fetch failed"},
		{"test-fetch public", "/api/data-sources/public/test-fetch", map[string]interface{}{},
			500, "Fetch failed: customer 42 not found"},
		{"test-fetch conn private", "/api/data-sources/down/test-fetch", map[string]interface{}{}, 500, "Connection failed"},
		{"test-fetch conn public", "/api/data-sources/down-public/test-fetch", map[string]interface{}{},
			500, "Connection failed: vpn is off"},
		{"preview private", "/api/render/preview", map[string]interface{}{
			"config": map[string]interface{}{"rawHTML": "x"}, "dataSource": map[string]interface{}{"type": "private"},
		}, 400, "Bad Request"},
		{"preview public", "/api/render/preview", map[string]interface{}{
			"config": map[string]interface{}{"rawHTML": "x"}, "dataSource": map[string]interface{}{"type": "public"},
		}, 400, "customer 42 not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, msg := postJSON(t, app, tc.path, tc.body)
			if status != tc.status || msg != tc.want {
				t.Errorf("want %d %q, got %d %q", tc.status, tc.want, status, msg)
			}
			if strings.Contains(msg, "/srv/secret") {
				t.Error("response leaks the data source error")
			}
		})
	}
	if !strings.Contains(logs.String(), "/srv/secret/db.sqlite") {
		t.Errorf("log should hold the original error, got: %s", logs.String())
	}
}

func TestErrorPolicy_TemplateParseErrorIsShown(t *testing.T) {
	_, app, _ := newErrorPolicyApp(t)
	status, msg := postJSON(t, app, "/api/render/preview", map[string]interface{}{
		"config": map[string]interface{}{"rawHTML": "{{#each items}}<p>x</p>"},
		"data":   map[string]interface{}{"items": []interface{}{}},
	})
	if status != http.StatusBadRequest {
		t.Errorf("status: want 400, got %d", status)
	}
	if !strings.HasPrefix(msg, "goweasy: render raw template: ") || msg == "internal error" {
		t.Errorf("want raymond parse message, got %q", msg)
	}
}

func TestErrorPolicy_TemplateErrorIs400OnEveryRenderRoute(t *testing.T) {
	_, app, _ := newErrorPolicyApp(t)
	broken := "{{#each items}}<p>x</p>"
	status, _ := postJSON(t, app, "/api/templates", map[string]interface{}{
		"name": "Broken", "slug": "broken",
		"config": map[string]interface{}{"rawHTML": broken},
	})
	if status != http.StatusCreated {
		t.Fatalf("create: want 201, got %d", status)
	}
	inline := map[string]interface{}{"config": map[string]interface{}{"rawHTML": broken}}
	for _, path := range []string{
		"/api/render/preview", "/api/render/pdf",
		"/api/render/preview-by-slug/broken", "/api/render/pdf-by-slug/broken",
	} {
		t.Run(path, func(t *testing.T) {
			status, msg := postJSON(t, app, path, inline)
			if status != http.StatusBadRequest {
				t.Errorf("want 400, got %d (%s)", status, msg)
			}
			if !strings.HasPrefix(msg, "goweasy: render raw template: ") {
				t.Errorf("want raymond message, got %q", msg)
			}
		})
	}
}

func TestRenderErrorStatus(t *testing.T) {
	if got := renderErrorStatus(newTemplateError(errors.New("bad"))); got != http.StatusBadRequest {
		t.Errorf("template error: want 400, got %d", got)
	}
	if got := renderErrorStatus(PublicError(errors.New("pdf failed"))); got != http.StatusInternalServerError {
		t.Errorf("other public error: want 500, got %d", got)
	}
	if got := renderErrorStatus(errors.New("boom")); got != http.StatusInternalServerError {
		t.Errorf("plain error: want 500, got %d", got)
	}
}

func TestErrorPolicy_BySlugInputErrors(t *testing.T) {
	_, app, _ := newErrorPolicyApp(t)
	createTemplateForSlugTest(t, app, "known")

	status, msg := postJSON(t, app, "/api/render/preview-by-slug/known", map[string]interface{}{})
	if status != http.StatusOK {
		t.Fatalf("sanity: want 200, got %d (%s)", status, msg)
	}
	status, msg = doRaw(t, app, http.MethodPost, "/api/render/preview-by-slug/known", nil)
	if status != http.StatusOK {
		t.Errorf("empty body: want 200, got %d (%s)", status, msg)
	}
	status, msg = doRaw(t, app, http.MethodPost, "/api/render/preview-by-slug/known", []byte("{not json"))
	if status != http.StatusBadRequest || msg != "invalid request body" {
		t.Errorf("bad body: want 400 %q, got %d %q", "invalid request body", status, msg)
	}
	status, msg = postJSON(t, app, "/api/render/pdf-by-slug/missing", map[string]interface{}{})
	if status != http.StatusNotFound || msg != "template not found for slug: missing" {
		t.Errorf("unknown slug: got %d %q", status, msg)
	}
}

func TestSlugErrorStatus(t *testing.T) {
	for err, want := range map[error]int{
		errSlugRequired:   http.StatusBadRequest,
		errInvalidBody:    http.StatusBadRequest,
		errSlugClientData: http.StatusForbidden,
		PublicError(errors.New("template not found for slug: x")): http.StatusNotFound,
	} {
		if got := slugErrorStatus(err); got != want {
			t.Errorf("slugErrorStatus(%v) = %d, want %d", err, got, want)
		}
	}
}

func TestSetLogger_NilRestoresDefault(t *testing.T) {
	gw := New()
	gw.SetLogger(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	gw.SetLogger(nil)
	if gw.logger != slog.Default() {
		t.Error("SetLogger(nil) should restore slog.Default()")
	}
}
