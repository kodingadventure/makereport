package makereport

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func newAssetTestApp(t *testing.T) (*testApp, *Engine) {
	t.Helper()
	engine := New()
	storage := newTestAssetStorage(t, t.TempDir())
	engine.SetAssetStorage(storage)
	engine.SetFontStorage(storage)
	app := newTestApp(engine)
	return app, engine
}

func uploadPNG(t *testing.T, app *testApp, id, filename string) *http.Response {
	t.Helper()
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	if id != "" {
		if err := writer.WriteField("id", id); err != nil {
			t.Fatalf("WriteField id: %v", err)
		}
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(pngBytes(t, 2, 2)); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/assets", buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func uploadText(t *testing.T, app *testApp, id, filename, content string) *http.Response {
	t.Helper()
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	if id != "" {
		if err := writer.WriteField("id", id); err != nil {
			t.Fatalf("WriteField id: %v", err)
		}
	}
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write([]byte(content)); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	req := httptest.NewRequest("POST", "/api/assets", buf)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	return resp
}

func TestUploadAssetHandler_RealPNGAccepted(t *testing.T) {
	app, _ := newAssetTestApp(t)
	resp := uploadPNG(t, app, "logo", "logo.png")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestUploadAssetHandler_MissingIDRejected(t *testing.T) {
	app, _ := newAssetTestApp(t)
	resp := uploadPNG(t, app, "", "logo.png")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUploadAssetHandler_InvalidIDRejected(t *testing.T) {
	app, _ := newAssetTestApp(t)
	resp := uploadPNG(t, app, "Not Valid!", "logo.png")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUploadAssetHandler_DuplicateIDRejected(t *testing.T) {
	app, _ := newAssetTestApp(t)
	resp := uploadPNG(t, app, "logo", "logo.png")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("first upload: expected 201, got %d", resp.StatusCode)
	}
	resp = uploadPNG(t, app, "logo", "logo-2.png")
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("duplicate upload: expected 409, got %d", resp.StatusCode)
	}
}

func TestUploadAssetHandler_MislabeledTextFileRejected(t *testing.T) {
	app, _ := newAssetTestApp(t)
	resp := uploadText(t, app, "not-really", "not-really.png", "just plain text, not an image")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestAssetUploadListDeleteFlow(t *testing.T) {
	app, _ := newAssetTestApp(t)

	resp := uploadPNG(t, app, "logo", "logo.png")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload: expected 201, got %d", resp.StatusCode)
	}
	var uploaded Asset
	if err := json.NewDecoder(resp.Body).Decode(&uploaded); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/assets", nil)
	listResp, err := app.Test(req)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var listBody struct {
		Data []*Asset `json:"data"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	found := false
	for _, a := range listBody.Data {
		if a.ID == uploaded.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("uploaded asset not found in list")
	}

	req = httptest.NewRequest("DELETE", "/api/assets/"+uploaded.ID, nil)
	delResp, err := app.Test(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if delResp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: expected 204, got %d", delResp.StatusCode)
	}

	req = httptest.NewRequest("GET", "/api/assets", nil)
	listResp2, err := app.Test(req)
	if err != nil {
		t.Fatalf("list after delete: %v", err)
	}
	var listBody2 struct {
		Data []*Asset `json:"data"`
	}
	if err := json.NewDecoder(listResp2.Body).Decode(&listBody2); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	for _, a := range listBody2.Data {
		if a.ID == uploaded.ID {
			t.Fatal("deleted asset still present in list")
		}
	}
}

func TestAssetContentHandler(t *testing.T) {
	app, _ := newAssetTestApp(t)

	resp := uploadPNG(t, app, "logo", "logo.png")
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload: expected 201, got %d", resp.StatusCode)
	}
	var uploaded Asset
	if err := json.NewDecoder(resp.Body).Decode(&uploaded); err != nil {
		t.Fatalf("decode upload response: %v", err)
	}

	req := httptest.NewRequest("GET", "/api/assets/"+uploaded.ID+"/content", nil)
	contentResp, err := app.Test(req)
	if err != nil {
		t.Fatalf("content: %v", err)
	}
	if contentResp.StatusCode != http.StatusOK {
		t.Fatalf("content: expected 200, got %d", contentResp.StatusCode)
	}
	if ct := contentResp.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("content: expected Content-Type image/png, got %q", ct)
	}
	data, err := io.ReadAll(contentResp.Body)
	if err != nil {
		t.Fatalf("read content body: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("content: empty body")
	}
}

func TestAssetContentHandler_NotFound(t *testing.T) {
	app, _ := newAssetTestApp(t)

	req := httptest.NewRequest("GET", "/api/assets/nonexistent/content", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestListFontsHandler(t *testing.T) {
	app, engine := newAssetTestApp(t)
	ctx := context.Background()

	for _, family := range []string{"FontA", "FontB"} {
		if err := engine.fontStorage.CreateFont(ctx, &Font{Family: family}); err != nil {
			t.Fatalf("CreateFont %s: %v", family, err)
		}
	}

	req := httptest.NewRequest("GET", "/api/fonts", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var body struct {
		Data []*Font `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 2 {
		t.Fatalf("expected 2 fonts, got %d", len(body.Data))
	}
	families := map[string]bool{}
	for _, f := range body.Data {
		families[f.Family] = true
	}
	if !families["FontA"] || !families["FontB"] {
		t.Fatalf("expected FontA and FontB, got %v", families)
	}
}

func TestRescanFontsHandler(t *testing.T) {
	app, engine := newAssetTestApp(t)

	fontDir := t.TempDir()
	writeFontFixture(t, fontDir, "Lato-Regular.ttf", "Lato-Regular.ttf")
	writeFontFixture(t, fontDir, "Lato-Bold.ttf", "Lato-Bold.ttf")

	storage, ok := engine.assetStorage.(*LocalAssetStorage)
	if !ok {
		t.Fatalf("expected *LocalAssetStorage, got %T", engine.assetStorage)
	}
	storage.SetFontDirectory(fontDir)

	req := httptest.NewRequest("POST", "/api/fonts/rescan", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("rescan: %v", err)
	}
	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("rescan: expected 204, got %d: %s", resp.StatusCode, body)
	}

	listReq := httptest.NewRequest("GET", "/api/fonts", nil)
	listResp, err := app.Test(listReq)
	if err != nil {
		t.Fatalf("list fonts: %v", err)
	}
	var listBody struct {
		Data []*Font `json:"data"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(listBody.Data) != 1 || listBody.Data[0].Family != "Lato" {
		t.Fatalf("expected 1 Lato font after rescan, got %+v", listBody.Data)
	}
}

func TestRescanFontsHandler_NoDirectoryConfiguredReturnsError(t *testing.T) {
	app, _ := newAssetTestApp(t)

	req := httptest.NewRequest("POST", "/api/fonts/rescan", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestAssetHandlers_NilStorage(t *testing.T) {
	engine := New()
	app := newTestApp(engine)

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{"POST", "/api/assets", ""},
		{"GET", "/api/assets", ""},
		{"DELETE", "/api/assets/fake-id", ""},
		{"GET", "/api/assets/fake-id/content", ""},
	}
	for _, tt := range tests {
		var req *http.Request
		if tt.method == "POST" && tt.body != "" {
			req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
		} else {
			req = httptest.NewRequest(tt.method, tt.path, nil)
		}
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tt.method, tt.path, err)
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("%s %s: expected 503, got %d", tt.method, tt.path, resp.StatusCode)
		}
	}
}

func TestFontHandlers_NilStorage(t *testing.T) {
	engine := New()
	app := newTestApp(engine)

	tests := []struct {
		method string
		path   string
	}{
		{"GET", "/api/fonts"},
		{"POST", "/api/fonts/rescan"},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tt.method, tt.path, err)
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Fatalf("%s %s: expected 503, got %d", tt.method, tt.path, resp.StatusCode)
		}
	}
}

func TestFontHandlers_RemovedRoutesGone(t *testing.T) {
	app, _ := newAssetTestApp(t)

	tests := []struct {
		method string
		path   string
		// wantStatuses covers both possible "route doesn't exist" shapes:
		// 405 when the path exists under a different method (e.g. GET
		// /api/fonts), 404 when the path itself was never registered.
		wantStatuses []int
	}{
		{"POST", "/api/fonts", []int{http.StatusNotFound, http.StatusMethodNotAllowed}},
		{"POST", "/api/fonts/detect", []int{http.StatusNotFound, http.StatusMethodNotAllowed}},
		{"DELETE", "/api/fonts/fake-id", []int{http.StatusNotFound, http.StatusMethodNotAllowed}},
	}
	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("%s %s: %v", tt.method, tt.path, err)
		}
		if !slices.Contains(tt.wantStatuses, resp.StatusCode) {
			t.Fatalf("%s %s: expected one of %v (route removed), got %d", tt.method, tt.path, tt.wantStatuses, resp.StatusCode)
		}
	}
}
