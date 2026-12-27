package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/fiberadapter"
)

// mockDataSource is an in-memory DataSource for tests.
type mockDataSource struct {
	rows []map[string]interface{}
}

func (m *mockDataSource) Fetch(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	return m.rows, nil
}

func (m *mockDataSource) TestConnection(_ context.Context) error {
	return nil
}

func newTestDataSource() *mockDataSource {
	return &mockDataSource{
		rows: []map[string]interface{}{
			{"id": "ORD-1", "customer": "Jane", "amount": 1500.5},
			{"id": "ORD-2", "customer": "Bob", "amount": 890.0},
		},
	}
}

// mockObjectDataSource returns a single object (not an array) from Fetch.
type mockObjectDataSource struct {
	obj map[string]interface{}
}

func (m *mockObjectDataSource) Fetch(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	return m.obj, nil
}

func (m *mockObjectDataSource) TestConnection(_ context.Context) error {
	return nil
}

// mockBadDataSource returns a value Fetch does not support (neither array nor object).
type mockBadDataSource struct{}

func (m *mockBadDataSource) Fetch(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	return "not supported", nil
}

func (m *mockBadDataSource) TestConnection(_ context.Context) error {
	return nil
}

func pdfEngineAvailable() bool {
	info, err := makereport.CheckPDFEngine(context.Background(), "")
	return err == nil && info.Ready()
}

func TestEngineConfiguration(t *testing.T) {
	engine := makereport.New()

	storage := makereport.NewMemoryStorage()
	engine.SetStorage(storage)
	engine.RegisterDataSource("orders", newTestDataSource())
	engine.SetPDFGenerator(nil) // nil restores the built-in generator

	tpl := makereport.NewTemplate("Orders", "orders")
	require.NoError(t, storage.Create(context.Background(), tpl))

	got, err := storage.Get(context.Background(), tpl.ID)
	require.NoError(t, err)
	assert.Equal(t, "Orders", got.Name)

	list, err := storage.List(context.Background(), 0, 10)
	require.NoError(t, err)
	assert.Len(t, list, 1)

	require.NoError(t, storage.Delete(context.Background(), tpl.ID))
	_, err = storage.Get(context.Background(), tpl.ID)
	require.Error(t, err)
}

func TestValidateExpression(t *testing.T) {
	engine := makereport.New()

	assert.NoError(t, engine.ValidateExpression(context.Background(), `{{uppercase name}}`))
	assert.NoError(t, engine.ValidateExpression(context.Background(), `{{concat (concat a " ") b}}`))
	assert.Error(t, engine.ValidateExpression(context.Background(), `{{#each rows}}unclosed`))
	assert.Error(t, engine.ValidateExpression(context.Background(), ``))
}

func newTestApp(t *testing.T) (*fiber.App, *makereport.Engine) {
	t.Helper()
	engine := makereport.New()
	engine.RegisterDataSource("orders", newTestDataSource())
	engine.RegisterDataSource("company", &mockObjectDataSource{
		obj: map[string]interface{}{"name": "Acme Inc", "city": "Springfield"},
	})
	engine.RegisterDataSource("bad", &mockBadDataSource{})
	app := fiber.New()
	fiberadapter.RegisterRoutes(app, engine)
	return app, engine
}

func TestAPITemplateCRUD(t *testing.T) {
	app, _ := newTestApp(t)

	// Create
	body := `{"name": "My Report", "description": "Test", ` +
		`"dataSource": {"type": "orders", "staticParams": {}}, ` +
		`"config": {"rawHTML": "<p>{{x}}</p>", "layout": {}}}`
	req := httptest.NewRequest("POST", "/api/templates", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 201, resp.StatusCode)

	var created makereport.Template
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&created))
	assert.NotEmpty(t, created.ID)
	assert.Equal(t, "My Report", created.Name)

	// List
	req = httptest.NewRequest("GET", "/api/templates", nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	listBody, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(listBody), created.ID)

	// Get
	req = httptest.NewRequest("GET", "/api/templates/"+created.ID, nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	// Update
	req = httptest.NewRequest("PUT", "/api/templates/"+created.ID, bytes.NewReader([]byte(`{"name": "Renamed"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	var updated makereport.Template
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&updated))
	assert.Equal(t, "Renamed", updated.Name)

	// Delete
	req = httptest.NewRequest("DELETE", "/api/templates/"+created.ID, nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 204, resp.StatusCode)

	// Get after delete → 404
	req = httptest.NewRequest("GET", "/api/templates/"+created.ID, nil)
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 404, resp.StatusCode)
}

func TestAPIDataSources(t *testing.T) {
	app, _ := newTestApp(t)

	req := httptest.NewRequest("GET", "/api/data-sources", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "orders")

	req = httptest.NewRequest("POST", "/api/data-sources/orders/test-fetch", bytes.NewReader([]byte(`{"params": {}}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var testResp makereport.TestDataSourceResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&testResp))
	assert.True(t, testResp.Success)
	assert.Len(t, testResp.SampleData, 2)
	require.Len(t, testResp.SchemaTree, 1)
	assert.Equal(t, "rows", testResp.SchemaTree[0].Path)
	assert.Equal(t, "array", testResp.SchemaTree[0].Type)

	req = httptest.NewRequest("POST", "/api/data-sources/missing/test-fetch", bytes.NewReader([]byte(`{"params": {}}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 404, resp.StatusCode)
}

func TestAPIDataSourcesObjectShape(t *testing.T) {
	app, _ := newTestApp(t)

	req := httptest.NewRequest("POST", "/api/data-sources/company/test-fetch", bytes.NewReader([]byte(`{"params": {}}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var testResp makereport.TestDataSourceResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&testResp))
	assert.True(t, testResp.Success)
	sampleData, ok := testResp.SampleData.(map[string]interface{})
	require.True(t, ok, "SampleData should decode as an object")
	assert.Equal(t, "Acme Inc", sampleData["name"])
	// Flat (unwrapped) schema — not a single "rows" array node.
	for _, node := range testResp.SchemaTree {
		assert.NotEqual(t, "rows", node.Path)
	}
}

func TestAPIDataSourcesUnsupportedFetchType(t *testing.T) {
	app, _ := newTestApp(t)

	req := httptest.NewRequest("POST", "/api/data-sources/bad/test-fetch", bytes.NewReader([]byte(`{"params": {}}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 500, resp.StatusCode)
	body, _ := io.ReadAll(resp.Body)
	assert.Contains(t, string(body), "string")
}

func TestAPIRenderPreviewInlineData(t *testing.T) {
	app, _ := newTestApp(t)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"rawHTML": "<p>Hello {{name}}</p>",
			"layout":  map[string]interface{}{},
		},
		"data": map[string]interface{}{"name": "World"},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/render/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var preview makereport.PreviewResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&preview))
	assert.Contains(t, preview.HTML, "Hello World")
	assert.Empty(t, preview.UnresolvedFields)
}

func TestAPIRenderPreviewFlagsUnresolvedField(t *testing.T) {
	app, _ := newTestApp(t)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"rawHTML": "<p>{{this.company.name}}</p><p>{{this.company.email}}</p>",
			"layout":  map[string]interface{}{},
		},
		"data": map[string]interface{}{
			"company": map[string]interface{}{"name": "Acme"},
		},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/render/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var preview makereport.PreviewResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&preview))
	assert.Equal(t, []string{"company.email"}, preview.UnresolvedFields)
}

func TestAPIRenderPreviewFromDataSource(t *testing.T) {
	app, _ := newTestApp(t)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"rawHTML": "{{#each rows}}[{{this.id}}]{{/each}}",
			"layout":  map[string]interface{}{},
		},
		"dataSource": map[string]interface{}{"type": "orders", "staticParams": map[string]interface{}{}},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/render/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var preview makereport.PreviewResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&preview))
	assert.Contains(t, preview.HTML, "[ORD-1][ORD-2]")
}

func TestAPIRenderPreviewFromObjectDataSource(t *testing.T) {
	app, _ := newTestApp(t)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"rawHTML": "<p>{{name}} - {{city}}</p>",
			"layout":  map[string]interface{}{},
		},
		"dataSource": map[string]interface{}{"type": "company", "staticParams": map[string]interface{}{}},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/render/preview", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)

	var preview makereport.PreviewResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&preview))
	assert.Contains(t, preview.HTML, "Acme Inc - Springfield")
}

func TestAPIValidateExpression(t *testing.T) {
	app, _ := newTestApp(t)

	req := httptest.NewRequest("POST", "/api/render/validate-expression",
		bytes.NewReader([]byte(`{"expression": "{{uppercase name}}"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	require.NoError(t, err)
	var ok makereport.ValidateExpressionResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&ok))
	assert.True(t, ok.Valid)

	req = httptest.NewRequest("POST", "/api/render/validate-expression",
		bytes.NewReader([]byte(`{"expression": "{{#if x}}bad"}`)))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	require.NoError(t, err)
	var bad makereport.ValidateExpressionResponse
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&bad))
	assert.False(t, bad.Valid)
	assert.NotEmpty(t, bad.Error)
}

func TestAPIRenderPDF(t *testing.T) {
	skipWithoutPDFEngine(t)
	app, _ := newTestApp(t)

	payload := map[string]interface{}{
		"config": map[string]interface{}{
			"rawHTML": "<p>PDF body</p>",
			"layout":  map[string]interface{}{},
		},
		"data": map[string]interface{}{},
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/api/render/pdf", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	require.NoError(t, err)
	require.Equal(t, 200, resp.StatusCode)
	assert.Equal(t, "application/pdf", resp.Header.Get("Content-Type"))
	pdfBytes, _ := io.ReadAll(resp.Body)
	assert.True(t, bytes.HasPrefix(pdfBytes, []byte("%PDF")))
}
