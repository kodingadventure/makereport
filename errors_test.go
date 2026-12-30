package makereport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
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

func newErrorPolicyApp(t *testing.T) (*Engine, *testApp, *bytes.Buffer) {
	t.Helper()
	engine := New()
	var logs bytes.Buffer
	engine.SetLogger(slog.New(slog.NewTextHandler(&logs, nil)))
	app := newTestApp(engine)
	return engine, app, &logs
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
	engine, app, logs := newErrorPolicyApp(t)
	engine.SetStorage(failingStorage{NewMemoryStorage()})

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
	engine, app, logs := newErrorPolicyApp(t)
	engine.RegisterDataSource("private", stubDataSource{fetchErr: errors.New(secretErrText)})
	engine.RegisterDataSource("public", stubDataSource{fetchErr: PublicError(errors.New("customer 42 not found"))})
	engine.RegisterDataSource("down", stubDataSource{connErr: errors.New(secretErrText)})
	engine.RegisterDataSource("down-public", stubDataSource{connErr: PublicError(errors.New("vpn is off"))})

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
	if !strings.HasPrefix(msg, "makereport: render raw template: ") || msg == "internal error" {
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
			if !strings.HasPrefix(msg, "makereport: render raw template: ") {
				t.Errorf("want raymond message, got %q", msg)
			}
		})
	}
}

func TestErrorPolicy_PanickingTemplateIs400(t *testing.T) {
	engine, app, logs := newErrorPolicyApp(t)
	engine.RegisterHelpers(map[string]interface{}{"explode": func() string { panic("secret detail") }})
	for _, field := range []string{"rawHTML", "rawHeaderHTML", "rawFooterHTML"} {
		for _, tpl := range []string{"{{continuationNotice z}}", "{{explode}}"} {
			body := map[string]interface{}{"config": map[string]interface{}{field: tpl}}
			for _, path := range []string{"/api/render/preview", "/api/render/pdf"} {
				status, msg := postJSON(t, app, path, body)
				if status != http.StatusBadRequest || !strings.Contains(msg, "could not be rendered") ||
					strings.Contains(msg, "secret") {
					t.Errorf("%s %s=%s: got %d (%s)", path, field, tpl, status, msg)
				}
			}
		}
	}
	if !strings.Contains(logs.String(), "secret detail") {
		t.Error("the panic is not in the log")
	}
	_, err := engine.RenderHTML(context.Background(), &ReportConfig{RawHTML: "{{continuationNotice z}}"}, nil)
	if !IsTemplateError(err) {
		t.Errorf("RenderHTML: want a template error, got %v", err)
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

// failingPDFGenerator fails every render with err.
type failingPDFGenerator struct{ err error }

func (g failingPDFGenerator) Generate(context.Context, []byte) ([]byte, error) {
	return nil, g.err
}

func TestRenderErrorStatus_PDFEngine(t *testing.T) {
	err := fmt.Errorf("render: %w", &PDFEngineError{Code: PDFEngineFailed})
	if got := renderErrorStatus(err); got != http.StatusServiceUnavailable {
		t.Errorf("engine error: want 503, got %d", got)
	}
}

// Deep enough nesting overflows the Go stack in the Handlebars parser, which
// kills the whole process, so no route may hand such a template to it.
func TestErrorPolicy_DeepTemplateIsRejectedOnEveryRoute(t *testing.T) {
	_, app, _ := newErrorPolicyApp(t)
	deep := "{{a " + strings.Repeat("(a ", 20_000)
	config := map[string]interface{}{"config": map[string]interface{}{"rawHTML": deep}}
	for _, path := range []string{"/api/render/preview", "/api/render/pdf"} {
		if status, msg := postJSON(t, app, path, config); status != http.StatusBadRequest ||
			!strings.Contains(msg, "nest deeper") {
			t.Errorf("%s: want 400 with a nesting message, got %d (%s)", path, status, msg)
		}
	}
	_, msg := postJSON(t, app, "/api/render/validate-expression", map[string]interface{}{"expression": deep})
	if !strings.Contains(msg, "nest deeper") {
		t.Errorf("validate-expression: want a nesting message, got %q", msg)
	}
}

func TestIsTemplateError(t *testing.T) {
	if !IsTemplateError(fmt.Errorf("wrap: %w", newTemplateError(errors.New("bad")))) {
		t.Error("broken template should be a template error")
	}
	if IsTemplateError(&PDFEngineError{Code: PDFEngineFailed}) {
		t.Error("engine error is not a template error")
	}
	if IsTemplateError(nil) {
		t.Error("nil is not a template error")
	}
}

// postPDF posts a minimal PDF render request and returns status and raw body.
func postPDF(t *testing.T, app *testApp) (int, string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/render/pdf",
		strings.NewReader(`{"config":{"rawHTML":"<p>x</p>"}}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(raw)
}

func TestErrorJSON_PDFEngineError(t *testing.T) {
	cases := []struct {
		name   string
		err    *PDFEngineError
		code   string
		params map[string]string
	}{
		{"too old",
			&PDFEngineError{Code: PDFEngineTooOld, Path: "/secret/path", Version: "1.4.1"},
			"pdf-engine-too-old", map[string]string{"version": "1.4.1", "minimum": "1.5"}},
		{"not found",
			&PDFEngineError{Code: PDFEngineNotFound, Path: "/secret/path", Err: errors.New("exec: /secret/path: no such file")},
			"pdf-engine-not-found", nil},
		{"not executable",
			&PDFEngineError{Code: PDFEngineNotExecutable, Path: "/secret/path", Err: fs.ErrPermission},
			"pdf-engine-not-executable", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			engine, app, logs := newErrorPolicyApp(t)
			engine.SetPDFGenerator(failingPDFGenerator{err: tc.err})

			status, raw := postPDF(t, app)
			if status != http.StatusServiceUnavailable {
				t.Fatalf("status: want 503, got %d (%s)", status, raw)
			}
			if strings.Contains(raw, "/secret/path") {
				t.Errorf("response leaks the engine path: %s", raw)
			}
			if !strings.Contains(logs.String(), "/secret/path") {
				t.Errorf("log should hold the engine path, got: %s", logs.String())
			}
			var body struct {
				Error  string            `json:"error"`
				Code   string            `json:"code"`
				Params map[string]string `json:"params"`
			}
			if err := json.Unmarshal([]byte(raw), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Code != tc.code {
				t.Errorf("code: want %q, got %q", tc.code, body.Code)
			}
			if want := "PDF engine unavailable: " + string(tc.err.Code); body.Error != want {
				t.Errorf("error: want %q, got %q", want, body.Error)
			}
			if len(body.Params) != len(tc.params) {
				t.Errorf("params: want %v, got %v", tc.params, body.Params)
			}
			for k, v := range tc.params {
				if body.Params[k] != v {
					t.Errorf("params[%s]: want %q, got %q", k, v, body.Params[k])
				}
			}
		})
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
		PublicError(fmt.Errorf("%w: x", errSlugNotFound)): http.StatusNotFound,
		errors.New("db down"):                             http.StatusInternalServerError,
	} {
		if got := slugErrorStatus(err); got != want {
			t.Errorf("slugErrorStatus(%v) = %d, want %d", err, got, want)
		}
	}
}

func TestSetLogger_NilRestoresDefault(t *testing.T) {
	engine := New()
	engine.SetLogger(slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	engine.SetLogger(nil)
	if engine.logger != slog.Default() {
		t.Error("SetLogger(nil) should restore slog.Default()")
	}
}

// codedBody returns status and the decoded JSON body of a response.
func codedBody(t *testing.T, resp *http.Response) (int, map[string]interface{}) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode (status %d): %v", resp.StatusCode, err)
	}
	return resp.StatusCode, body
}

//nolint:funlen // one table of representative cases
func TestErrorCodes(t *testing.T) {
	engine, app, _ := newErrorPolicyApp(t)
	engine.RegisterDataSource("private", stubDataSource{fetchErr: errors.New(secretErrText)})
	engine.RegisterDataSource("public", stubDataSource{fetchErr: PublicError(errors.New("customer 42 not found"))})
	engine.RegisterDataSource("plain", stubDataSource{})
	assetStorage := newTestAssetStorage(t, t.TempDir())
	engine.SetAssetStorage(assetStorage)
	assetApp := app

	seed := map[string]interface{}{"name": "T", "slug": "invoice"}
	if st, _ := postJSON(t, app, "/api/templates", seed); st != http.StatusCreated {
		t.Fatalf("seed template: got %d", st)
	}

	do := func(method, path string, body interface{}) (int, map[string]interface{}) {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		resp, err := assetApp.Test(req)
		if err != nil {
			t.Fatalf("request: %v", err)
		}
		return codedBody(t, resp)
	}

	cases := []struct {
		name, method, path string
		body               interface{}
		status             int
		errText, code      string
		params             map[string]string
	}{
		{"slug in use", "POST", "/api/templates", map[string]interface{}{"name": "T", "slug": "invoice"},
			409, "slug already in use: invoice", "slug-in-use", map[string]string{"slug": "invoice"}},
		{"template not found", "GET", "/api/templates/nope", nil, 404, "Template not found", "template-not-found", nil},
		{"name required", "POST", "/api/templates", map[string]interface{}{}, 400, "name is required", "name-required", nil},
		{"fetch failed private", "POST", "/api/data-sources/private/test-fetch", map[string]interface{}{},
			500, "Fetch failed", "data-source-fetch-failed", nil},
		{"fetch failed public", "POST", "/api/data-sources/public/test-fetch", map[string]interface{}{},
			500, "Fetch failed: customer 42 not found", "data-source-fetch-failed",
			map[string]string{"detail": "customer 42 not found"}},
		{"template error", "POST", "/api/render/preview", map[string]interface{}{
			"config": map[string]interface{}{"rawHTML": "{{#each items}}<p>x</p>"},
			"data":   map[string]interface{}{"items": []interface{}{}},
		}, 400, "", "template-error", nil},
		{"unknown route", "GET", "/api/nothing", nil, 404, "route not found", "route-not-found", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := do(tc.method, tc.path, tc.body)
			if status != tc.status {
				t.Fatalf("status: want %d, got %d (%v)", tc.status, status, body)
			}
			if tc.errText != "" && body["error"] != tc.errText {
				t.Errorf("error: want %q, got %v", tc.errText, body["error"])
			}
			if body["code"] != tc.code {
				t.Errorf("code: want %q, got %v", tc.code, body["code"])
			}
			if tc.code == "template-error" {
				params, _ := body["params"].(map[string]interface{})
				if params["detail"] != body["error"] {
					t.Errorf("detail should equal error text, got %v", body["params"])
				}
				return
			}
			got, hasParams := body["params"].(map[string]interface{})
			if len(tc.params) == 0 && hasParams {
				t.Errorf("unexpected params %v", got)
			}
			for k, v := range tc.params {
				if got[k] != v {
					t.Errorf("params[%s]: want %q, got %v", k, v, got[k])
				}
			}
		})
	}

	t.Run("unsupported upload type", func(t *testing.T) {
		resp := uploadText(t, app, "plain-file", "a.png", "just plain text")
		status, body := codedBody(t, resp)
		params, _ := body["params"].(map[string]interface{})
		if status != 400 || body["code"] != "file-type-unsupported" || params["type"] == "" || params["type"] == nil {
			t.Errorf("got %d %v", status, body)
		}
	})
}

func TestErrorCodes_ConsumerPublicErrorHasNoCode(t *testing.T) {
	engine, app, _ := newErrorPolicyApp(t)
	engine.RegisterDataSource("public", stubDataSource{fetchErr: PublicError(errors.New("customer 42 not found"))})
	req := httptest.NewRequest(http.MethodPost, "/api/render/preview", strings.NewReader(
		`{"config":{"rawHTML":"x"},"dataSource":{"type":"public"}}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	status, body := codedBody(t, resp)
	if status != 400 || body["error"] != "customer 42 not found" {
		t.Fatalf("got %d %v", status, body)
	}
	if _, ok := body["code"]; ok {
		t.Errorf("consumer PublicError must carry no code, got %v", body["code"])
	}
}

func TestErrorCodes_NonPublicIsInternalError(t *testing.T) {
	engine, app, _ := newErrorPolicyApp(t)
	engine.SetStorage(failingStorage{NewMemoryStorage()})
	req := httptest.NewRequest(http.MethodPost, "/api/templates", strings.NewReader(`{"name":"T"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	status, body := codedBody(t, resp)
	if status != 500 || body["error"] != "internal error" || body["code"] != "internal-error" {
		t.Errorf("got %d %v", status, body)
	}
}

// The render routes answer an unknown slug or data source with the same codes
// as the template routes.
func TestErrorCodes_RenderRoutesUnknownSlugAndDataSource(t *testing.T) {
	engine, app, _ := newErrorPolicyApp(t)
	// Stored directly: the API refuses to save an unregistered data source.
	err := engine.storage.Create(context.Background(), &Template{
		ID: "1", Name: "T", Slug: "orphan", DataSource: DataSourceConfig{Type: "gone"},
	})
	if err != nil {
		t.Fatalf("seed template: %v", err)
	}

	inline := map[string]interface{}{
		"config":     map[string]interface{}{"rawHTML": "x"},
		"dataSource": map[string]interface{}{"type": "gone"},
	}
	empty := map[string]interface{}{}
	cases := []struct {
		path          string
		body          map[string]interface{}
		status        int
		errText, code string
		params        map[string]interface{}
	}{
		{"/api/render/preview", inline, 400,
			"data source not found: gone", "data-source-not-found", map[string]interface{}{"type": "gone"}},
		{"/api/render/pdf", inline, 400,
			"data source not found: gone", "data-source-not-found", map[string]interface{}{"type": "gone"}},
		{"/api/render/preview-by-slug/orphan", empty, 400,
			"data source not found: gone", "data-source-not-found", map[string]interface{}{"type": "gone"}},
		{"/api/render/pdf-by-slug/orphan", empty, 400,
			"data source not found: gone", "data-source-not-found", map[string]interface{}{"type": "gone"}},
		{"/api/render/preview-by-slug/missing", empty, 404,
			"template not found for slug: missing", "template-not-found", nil},
		{"/api/render/pdf-by-slug/missing", empty, 404,
			"template not found for slug: missing", "template-not-found", nil},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			status, body := contractRequest(t, app, http.MethodPost, tc.path, tc.body)
			if status != tc.status || body["error"] != tc.errText {
				t.Errorf("got %d %v, want %d %q", status, body, tc.status, tc.errText)
			}
			wantCode(t, body, tc.code)
			if got, _ := body["params"].(map[string]interface{}); !reflect.DeepEqual(got, tc.params) {
				t.Errorf("params = %v, want %v", got, tc.params)
			}
		})
	}
}
