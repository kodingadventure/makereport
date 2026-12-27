package tests

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kodingadventure/makereport"
	"github.com/kodingadventure/makereport/fiberadapter"
)

// The tests in this file pin the HTTP contract of the REST API and the
// embedded UI. Every case talks to the library through a transport (a plain
// func(*http.Request)), so the same case bodies run against any HTTP stack.

type doFunc func(*http.Request) (*http.Response, error)

type transport struct {
	name  string
	build func(engine *makereport.Engine) doFunc
}

var transports = []transport{
	{
		name: "fiber",
		build: func(engine *makereport.Engine) doFunc {
			app := fiber.New()
			fiberadapter.RegisterRoutes(app, engine)
			return func(req *http.Request) (*http.Response, error) {
				return app.Test(req, fiber.TestConfig{Timeout: 0})
			}
		},
	},
	{
		name: "nethttp",
		build: func(engine *makereport.Engine) doFunc {
			h := engine.Handler()
			return func(req *http.Request) (*http.Response, error) {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				return rec.Result(), nil
			}
		},
	},
}

// reply is a fully read response.
type reply struct {
	status int
	header http.Header
	body   []byte
}

func (r *reply) contentType() string { return r.header.Get("Content-Type") }

func (r *reply) decode(t *testing.T) map[string]any {
	t.Helper()
	var out map[string]any
	require.NoError(t, json.Unmarshal(r.body, &out), "body: %s", r.body)
	return out
}

func (r *reply) errorMessage(t *testing.T) string {
	t.Helper()
	msg, _ := r.decode(t)["error"].(string)
	return msg
}

type client struct {
	t  *testing.T
	do doFunc
}

func (c *client) send(method, path, contentType string, body []byte) *reply {
	c.t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	resp, err := c.do(req)
	require.NoError(c.t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(c.t, err)
	return &reply{status: resp.StatusCode, header: resp.Header, body: raw}
}

func (c *client) get(path string) *reply { return c.send(http.MethodGet, path, "", nil) }

func (c *client) del(path string) *reply { return c.send(http.MethodDelete, path, "", nil) }

func (c *client) jsonReq(method, path string, v any) *reply {
	c.t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(c.t, err)
	return c.send(method, path, "application/json", raw)
}

func (c *client) rawJSON(method, path, body string) *reply {
	return c.send(method, path, "application/json", []byte(body))
}

// multipartUpload posts a multipart form. An empty id or filename omits that part.
func (c *client) multipartUpload(id, filename string, content []byte) *reply {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if id != "" {
		require.NoError(c.t, mw.WriteField("id", id))
	}
	if filename != "" {
		fw, err := mw.CreateFormFile("file", filename)
		require.NoError(c.t, err)
		_, err = fw.Write(content)
		require.NoError(c.t, err)
	}
	require.NoError(c.t, mw.Close())
	return c.send(http.MethodPost, "/api/assets", mw.FormDataContentType(), buf.Bytes())
}

// runContract runs fn once per transport against a fresh Engine configured by setup.
func runContract(t *testing.T, setup func(engine *makereport.Engine), fn func(t *testing.T, c *client)) {
	t.Helper()
	for _, tr := range transports {
		t.Run(tr.name, func(t *testing.T) {
			engine := makereport.New()
			if setup != nil {
				setup(engine)
			}
			fn(t, &client{t: t, do: tr.build(engine)})
		})
	}
}

func assertJSON(t *testing.T, r *reply, status int) {
	t.Helper()
	assert.Equal(t, status, r.status, "body: %s", r.body)
	assert.Equal(t, "application/json; charset=utf-8", r.contentType())
}

func assertError(t *testing.T, r *reply, status int, msg string) {
	t.Helper()
	assertJSON(t, r, status)
	assert.Equal(t, msg, r.errorMessage(t))
}

// --- fakes -----------------------------------------------------------------

type fakePDF struct{ out []byte }

func (f *fakePDF) Generate(_ context.Context, _ []byte) ([]byte, error) { return f.out, nil }

// failDataSource fails Fetch with err; TestConnection always succeeds.
type failDataSource struct{ err error }

func (f *failDataSource) Fetch(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	return nil, f.err
}

func (f *failDataSource) TestConnection(_ context.Context) error { return nil }

// failCreateStorage fails Create with a plain (non-public) error.
type failCreateStorage struct{ makereport.Storage }

func (failCreateStorage) Create(_ context.Context, _ *makereport.Template) error {
	return errors.New("db password is hunter2")
}

func withOrders(engine *makereport.Engine) {
	engine.RegisterDataSource("orders", newTestDataSource())
}

var pngBytes = func() []byte {
	b, err := base64.StdEncoding.DecodeString(
		"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNkYPhfDwAChwGA60e6kgAAAABJRU5ErkJggg==")
	if err != nil {
		panic(err)
	}
	return b
}()

const pdfSignature = "%PDF-fake"

// --- templates -------------------------------------------------------------

func TestContract_CreateTemplate(t *testing.T) {
	runContract(t, withOrders, func(t *testing.T, c *client) {
		assertError(t, c.rawJSON("POST", "/api/templates", "{not json"), 400, "Invalid request body")
		assertError(t, c.rawJSON("POST", "/api/templates", ""), 400, "Invalid request body")
		assertError(t, c.rawJSON("POST", "/api/templates", "{} x"), 400, "Invalid request body")
		assertError(t, c.rawJSON("POST", "/api/templates", `{"description":"d"}`), 400, "name is required")
		assertError(t, c.jsonReq("POST", "/api/templates", map[string]any{
			"name": "A", "dataSource": map[string]any{"type": "nope"},
		}), 400, "data source not found: nope")

		r := c.jsonReq("POST", "/api/templates", map[string]any{
			"name": "A", "slug": "inv", "dataSource": map[string]any{"type": "orders"},
		})
		assertJSON(t, r, 201)
		tpl := r.decode(t)
		assert.NotEmpty(t, tpl["id"])
		assert.Equal(t, "A", tpl["name"])
		assert.Equal(t, "inv", tpl["slug"])

		assertError(t, c.jsonReq("POST", "/api/templates", map[string]any{"name": "B", "slug": "inv"}),
			409, "slug already in use: inv")
	})
}

func TestContract_ListTemplates(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		r := c.get("/api/templates?limit=1000")
		assertJSON(t, r, 200)
		body := r.decode(t)
		assert.EqualValues(t, 100, body["limit"])
		assert.EqualValues(t, 0, body["skip"])
		assert.Contains(t, body, "data")

		body = c.get("/api/templates?skip=abc").decode(t)
		assert.EqualValues(t, 0, body["skip"])
		assert.EqualValues(t, 50, body["limit"])

		for _, name := range []string{"A", "B", "C"} {
			assertJSON(t, c.jsonReq("POST", "/api/templates", map[string]any{"name": name}), 201)
		}
		body = c.get("/api/templates?skip=1&limit=1").decode(t)
		assert.EqualValues(t, 1, body["skip"])
		assert.Len(t, body["data"], 1)
	})
}

func TestContract_GetTemplate(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		created := c.jsonReq("POST", "/api/templates", map[string]any{"name": "A", "slug": "inv"}).decode(t)
		id := created["id"].(string)

		r := c.get("/api/templates/" + id)
		assertJSON(t, r, 200)
		assert.Equal(t, "A", r.decode(t)["name"])
		assertError(t, c.get("/api/templates/missing"), 404, "Template not found")

		r = c.get("/api/templates/by-slug/inv")
		assertJSON(t, r, 200)
		assert.Equal(t, id, r.decode(t)["id"])
		assertError(t, c.get("/api/templates/by-slug/missing"), 404, "Template not found")
	})
}

func TestContract_UpdateAndDeleteTemplate(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		a := c.jsonReq("POST", "/api/templates", map[string]any{"name": "A", "slug": "a"}).decode(t)["id"].(string)
		assertJSON(t, c.jsonReq("POST", "/api/templates", map[string]any{"name": "B", "slug": "b"}), 201)

		r := c.jsonReq("PUT", "/api/templates/"+a, map[string]any{"name": "A2"})
		assertJSON(t, r, 200)
		assert.Equal(t, "A2", r.decode(t)["name"])
		assert.Equal(t, "a", r.decode(t)["slug"])

		assertError(t, c.rawJSON("PUT", "/api/templates/"+a, "{bad"), 400, "Invalid request body")
		assertError(t, c.jsonReq("PUT", "/api/templates/missing", map[string]any{"name": "x"}),
			404, "Template not found")
		assertError(t, c.jsonReq("PUT", "/api/templates/"+a, map[string]any{"slug": "b"}),
			409, "slug already in use: b")

		r = c.del("/api/templates/" + a)
		assert.Equal(t, 204, r.status)
		assert.Empty(t, r.body)
		assertError(t, c.get("/api/templates/"+a), 404, "Template not found")

		assertError(t, c.del("/api/templates/missing"), 404, "Template not found")
		assertError(t, c.del("/api/templates/"+a), 404, "Template not found")
	})
}

func TestContract_UnknownAPIRoute(t *testing.T) {
	for _, base := range []string{"", "/designer"} {
		t.Run("base="+base, func(t *testing.T) {
			setup := func(engine *makereport.Engine) { engine.SetBasePath(base) }
			runContract(t, setup, func(t *testing.T, c *client) {
				for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
					assertError(t, c.send(m, base+"/api/does-not-exist", "", nil), 404, "route not found")
					assertError(t, c.send(m, base+"/api/templates/a/b/c", "", nil), 404, "route not found")
				}
				assertError(t, c.get(base+"/api/"), 404, "route not found")

				// Known path, wrong method stays 405.
				r := c.send("PUT", base+"/api/templates", "", nil)
				assert.Equal(t, 405, r.status)
				assert.Contains(t, r.header.Get("Allow"), "POST")

				// The UI shell is untouched.
				assert.Equal(t, 200, c.get(base+"/").status)
				assert.Equal(t, 200, c.get(base+"/some/client/route").status)
			})
		})
	}
}

func TestContract_JSONResponsesAreNotCached(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		s, err := makereport.NewLocalAssetStorage(t.TempDir())
		require.NoError(t, err)
		engine.SetAssetStorage(s)
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		r := c.get("/api/assets")
		assertJSON(t, r, 200)
		assert.Equal(t, "no-store", r.header.Get("Cache-Control"))

		r = c.get("/api/templates/missing")
		assertError(t, r, 404, "Template not found")
		assert.Equal(t, "no-store", r.header.Get("Cache-Control"))
	})
}

// --- rendering -------------------------------------------------------------

func TestContract_RenderPreview(t *testing.T) {
	runContract(t, withOrders, func(t *testing.T, c *client) {
		r := c.jsonReq("POST", "/api/render/preview", map[string]any{
			"config": map[string]any{"rawHTML": "<p>Hi {{name}}</p>"},
			"data":   map[string]any{"name": "Jane"},
		})
		assertJSON(t, r, 200)
		assert.Contains(t, r.decode(t)["html"], "Hi Jane")

		r = c.jsonReq("POST", "/api/render/preview", map[string]any{
			"config": map[string]any{"rawHTML": "{{#each rows}}unclosed"},
			"data":   map[string]any{},
		})
		assertJSON(t, r, 400)
		assert.NotEmpty(t, r.errorMessage(t))

		assertError(t, c.jsonReq("POST", "/api/render/preview", map[string]any{
			"config": map[string]any{"rawHTML": "x"}, "dataSource": map[string]any{"type": "nope"},
		}), 400, "data source not found: nope")
		assertError(t, c.rawJSON("POST", "/api/render/preview", "{bad"), 400, "Invalid request body")
	})
}

func TestContract_RenderPDF(t *testing.T) {
	setup := func(engine *makereport.Engine) { engine.SetPDFGenerator(&fakePDF{out: []byte(pdfSignature)}) }
	runContract(t, setup, func(t *testing.T, c *client) {
		r := c.jsonReq("POST", "/api/render/pdf", map[string]any{
			"config": map[string]any{"rawHTML": "<p>x</p>"}, "data": map[string]any{},
		})
		assert.Equal(t, 200, r.status)
		assert.Equal(t, "application/pdf", r.contentType())
		assert.Equal(t, "attachment; filename=report.pdf", r.header.Get("Content-Disposition"))
		assert.Equal(t, pdfSignature, string(r.body))

		assertError(t, c.rawJSON("POST", "/api/render/pdf", "{bad"), 400, "Invalid request body")
	})
}

func seedSlugTemplate(t *testing.T, c *client) {
	t.Helper()
	assertJSON(t, c.jsonReq("POST", "/api/templates", map[string]any{
		"name": "S", "slug": "inv", "dataSource": map[string]any{"type": "orders"},
		"config": map[string]any{"rawHTML": "<p>{{name}}</p>"},
	}), 201)
}

func TestContract_RenderBySlug(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		engine.SetPDFGenerator(&fakePDF{out: []byte(pdfSignature)})
		engine.RegisterDataSource("orders", &mockObjectDataSource{obj: map[string]interface{}{"name": "Acme"}})
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		seedSlugTemplate(t, c)

		r := c.rawJSON("POST", "/api/render/preview-by-slug/inv", "{}")
		assertJSON(t, r, 200)
		assert.Contains(t, r.decode(t)["html"], "Acme")

		r = c.jsonReq("POST", "/api/render/preview-by-slug/inv", map[string]any{"data": map[string]any{"name": "Zed"}})
		assertJSON(t, r, 200)
		assert.Contains(t, r.decode(t)["html"], "Zed")

		r = c.rawJSON("POST", "/api/render/pdf-by-slug/inv", "{}")
		assert.Equal(t, 200, r.status)
		assert.Equal(t, "application/pdf", r.contentType())
		assert.Equal(t, "attachment; filename=report.pdf", r.header.Get("Content-Disposition"))
		assert.Equal(t, pdfSignature, string(r.body))

		for _, kind := range []string{"preview", "pdf"} {
			base := "/api/render/" + kind + "-by-slug/"
			assertError(t, c.rawJSON("POST", base+"nope", "{}"), 404, "template not found for slug: nope")
			assertError(t, c.rawJSON("POST", base+"inv", "{bad"), 400, "invalid request body")
		}
	})
}

func TestContract_RenderBySlugEmptyBody(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		engine.RegisterDataSource("orders", &mockObjectDataSource{obj: map[string]interface{}{"name": "Acme"}})
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		seedSlugTemplate(t, c)
		// An empty body renders like `{}`.
		r := c.send("POST", "/api/render/preview-by-slug/inv", "application/json", nil)
		assertJSON(t, r, 200)
	})
}

func TestContract_RenderBySlugClientDataForbidden(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		engine.SetAllowSlugClientData(false)
		engine.RegisterDataSource("orders", &mockObjectDataSource{obj: map[string]interface{}{"name": "Acme"}})
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		seedSlugTemplate(t, c)
		for _, kind := range []string{"preview", "pdf"} {
			r := c.jsonReq("POST", "/api/render/"+kind+"-by-slug/inv", map[string]any{"data": map[string]any{"a": 1}})
			assertError(t, r, 403, "client data is not accepted for by-slug rendering")
		}
		assertJSON(t, c.rawJSON("POST", "/api/render/preview-by-slug/inv", "{}"), 200)
	})
}

func TestContract_ValidateExpression(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		r := c.jsonReq("POST", "/api/render/validate-expression", map[string]any{"expression": "{{uppercase name}}"})
		assertJSON(t, r, 200)
		assert.Equal(t, true, r.decode(t)["valid"])

		r = c.jsonReq("POST", "/api/render/validate-expression", map[string]any{"expression": "{{#each rows}}unclosed"})
		assertJSON(t, r, 200)
		body := r.decode(t)
		assert.Equal(t, false, body["valid"])
		assert.NotEmpty(t, body["error"])

		assertError(t, c.rawJSON("POST", "/api/render/validate-expression", "{bad"), 400, "Invalid request body")
	})
}

// --- data sources ----------------------------------------------------------

func TestContract_DataSources(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		withOrders(engine)
		engine.RegisterDataSource("secret", &failDataSource{err: errors.New("dial tcp 10.0.0.1: refused")})
		engine.RegisterDataSource("public", &failDataSource{err: makereport.PublicError(errors.New("quota exceeded"))})
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		r := c.get("/api/data-sources")
		assertJSON(t, r, 200)
		assert.ElementsMatch(t, []any{"orders", "secret", "public"}, r.decode(t)["data"])

		r = c.rawJSON("POST", "/api/data-sources/orders/test-fetch", "{}")
		assertJSON(t, r, 200)
		body := r.decode(t)
		assert.Equal(t, true, body["success"])
		assert.Len(t, body["sampleData"], 2)
		assert.NotNil(t, body["schemaTree"])

		assertError(t, c.rawJSON("POST", "/api/data-sources/nope/test-fetch", "{}"), 404, "Data source not found: nope")
		assertError(t, c.rawJSON("POST", "/api/data-sources/orders/test-fetch", "{bad"), 400, "Invalid request body")
		assertError(t, c.rawJSON("POST", "/api/data-sources/secret/test-fetch", "{}"), 500, "Fetch failed")
		assertError(t, c.rawJSON("POST", "/api/data-sources/public/test-fetch", "{}"),
			500, "Fetch failed: quota exceeded")
	})
}

// --- assets ----------------------------------------------------------------

// withLocalAssets gives every transport its own empty asset directory.
func withLocalAssets(t *testing.T) func(engine *makereport.Engine) {
	return func(engine *makereport.Engine) {
		s, err := makereport.NewLocalAssetStorage(t.TempDir())
		require.NoError(t, err)
		engine.SetAssetStorage(s)
		engine.SetFontStorage(s)
	}
}

func TestContract_AssetUpload(t *testing.T) {
	runContract(t, withLocalAssets(t), func(t *testing.T, c *client) {
		r := c.multipartUpload("logo", "logo.png", pngBytes)
		assertJSON(t, r, 201)
		asset := r.decode(t)
		assert.Equal(t, "logo", asset["id"])
		assert.Equal(t, "image/png", asset["mimeType"])

		assertError(t, c.multipartUpload("", "logo.png", pngBytes), 400, "id is required")
		assert.Equal(t, 400, c.multipartUpload("Bad_ID", "logo.png", pngBytes).status)
		assertError(t, c.multipartUpload("noid", "", nil), 400, "file is required")
		assert.Equal(t, 400, c.multipartUpload("text", "a.txt", []byte("hello world")).status)
		assert.Contains(t, c.multipartUpload("text", "a.txt", []byte("hello world")).errorMessage(t),
			"unsupported file type: text/plain")
		assert.Equal(t, 409, c.multipartUpload("logo", "logo.png", pngBytes).status)

		assertError(t, c.rawJSON("POST", "/api/assets", `{"id":"x"}`), 400, "id is required")
	})
}

func TestContract_AssetContentListDelete(t *testing.T) {
	runContract(t, withLocalAssets(t), func(t *testing.T, c *client) {
		assertJSON(t, c.multipartUpload("logo", "logo.png", pngBytes), 201)

		r := c.get("/api/assets/logo/content")
		assert.Equal(t, 200, r.status)
		mt, _, err := mime.ParseMediaType(r.contentType())
		require.NoError(t, err)
		assert.Equal(t, "image/png", mt)
		assert.Equal(t, pngBytes, r.body)
		assertError(t, c.get("/api/assets/missing/content"), 404, "asset not found")

		r = c.get("/api/assets")
		assertJSON(t, r, 200)
		assert.Len(t, r.decode(t)["data"], 1)
		assert.Len(t, c.get("/api/images").decode(t)["data"], 1)
		assertJSON(t, c.get("/api/fonts"), 200)

		r = c.del("/api/assets/logo")
		assert.Equal(t, 204, r.status)
		assert.Empty(t, r.body)
		assertError(t, c.get("/api/assets/logo/content"), 404, "asset not found")
		assertError(t, c.del("/api/assets/logo"), 404, "asset not found")
		assertError(t, c.del("/api/assets/missing"), 404, "asset not found")

		// Directories are not configured: the rescan error is withheld.
		assertError(t, c.send("POST", "/api/fonts/rescan", "", nil), 500, "internal error")
		assertError(t, c.send("POST", "/api/images/rescan", "", nil), 500, "internal error")
	})
}

func TestContract_Rescan(t *testing.T) {
	setup := func(engine *makereport.Engine) {
		s, err := makereport.NewLocalAssetStorage(t.TempDir())
		require.NoError(t, err)
		s.SetFontDirectory(t.TempDir())
		s.SetImageDirectory(t.TempDir())
		engine.SetAssetStorage(s)
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		for _, p := range []string{"/api/fonts/rescan", "/api/images/rescan"} {
			r := c.send("POST", p, "", nil)
			assert.Equal(t, 204, r.status, p)
			assert.Empty(t, r.body, p)
		}
	})
}

func TestContract_NoAssetStorage(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		assertError(t, c.get("/api/assets"), 503, "asset storage not configured")
		assertError(t, c.get("/api/assets/x/content"), 503, "asset storage not configured")
		assertError(t, c.del("/api/assets/x"), 503, "asset storage not configured")
		assertError(t, c.multipartUpload("x", "x.png", pngBytes), 503, "asset storage not configured")
		assertError(t, c.get("/api/fonts"), 503, "font storage not configured")
		assertError(t, c.get("/api/images"), 503, "asset storage not configured")
		assertError(t, c.send("POST", "/api/fonts/rescan", "", nil), 503, "asset storage not configured")
		assertError(t, c.send("POST", "/api/images/rescan", "", nil), 503, "asset storage not configured")
	})
}

// --- withheld errors -------------------------------------------------------

func TestContract_WithheldErrorIsLogged(t *testing.T) {
	var logs bytes.Buffer
	setup := func(engine *makereport.Engine) {
		engine.SetStorage(failCreateStorage{Storage: makereport.NewMemoryStorage()})
		engine.SetLogger(slog.New(slog.NewJSONHandler(&logs, nil)))
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		logs.Reset()
		r := c.jsonReq("POST", "/api/templates", map[string]any{"name": "A"})
		assertError(t, r, 500, "internal error")
		assert.NotContains(t, string(r.body), "hunter2")

		var rec map[string]any
		require.NoError(t, json.Unmarshal(bytes.TrimSpace(logs.Bytes()), &rec), "log: %s", logs.String())
		assert.Equal(t, "POST", rec["method"])
		assert.Equal(t, "/api/templates", rec["path"])
		assert.EqualValues(t, 500, rec["status"])
		assert.Contains(t, rec["err"], "hunter2")
	})
}

// --- UI --------------------------------------------------------------------

func TestContract_UI(t *testing.T) {
	for _, base := range []string{"", "/designer"} {
		t.Run("base="+base, func(t *testing.T) {
			setup := func(engine *makereport.Engine) { engine.SetBasePath(base) }
			runContract(t, setup, func(t *testing.T, c *client) {
				assertWidget(t, c, base)
				assertShell(t, c, base)
				assertUIEdges(t, c, base)
			})
		})
	}
}

func assertWidget(t *testing.T, c *client, base string) {
	t.Helper()
	r := c.get(base + "/widget.js")
	assert.Equal(t, 200, r.status)
	assert.Equal(t, "application/javascript; charset=utf-8", r.contentType())
	assert.True(t, strings.HasPrefix(string(r.body), `window.__MAKEREPORT_BASE_PATH__="`+base+`";`))
}

func assertShell(t *testing.T, c *client, base string) {
	t.Helper()
	for _, p := range []string{base, base + "/", base + "/some/client/route"} {
		if p == "" {
			p = "/"
		}
		r := c.get(p)
		assert.Equal(t, 200, r.status, p)
		assert.Equal(t, "text/html; charset=utf-8", r.contentType(), p)
		assert.Contains(t, string(r.body), `src="`+base+`/widget.js"`, p)
	}
}

func assertUIEdges(t *testing.T, c *client, base string) {
	t.Helper()
	assert.Equal(t, 200, c.send("HEAD", base+"/", "", nil).status)
	post := c.send("POST", base+"/some/client/route", "", nil).status
	assert.Contains(t, []int{404, 405}, post)
	if base != "" {
		assert.Equal(t, 404, c.get("/foo").status)
		assert.NotEqual(t, 200, c.get("/api/data-sources").status)
	}
}

// --- body limits -----------------------------------------------------------

// A 5 MiB body is over the default 4 MiB limit on every transport. The body is
// not pinned: Fiber rejects it before the adaptor, net/http through the body
// limit in Handler.
func TestContract_BodyOverDefaultLimit(t *testing.T) {
	runContract(t, nil, func(t *testing.T, c *client) {
		big := `{"name":"` + strings.Repeat("a", 5<<20) + `"}`
		req := httptest.NewRequest("POST", "/api/templates", strings.NewReader(big))
		req.Header.Set("Content-Type", "application/json")
		resp, err := c.do(req)
		if err != nil {
			// Fiber's test client reports its own body limit as an error, not a response.
			assert.ErrorContains(t, err, "body size exceeds the given limit")
			return
		}
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, 413, resp.StatusCode)
	})
}

func netHTTPClient(t *testing.T, engine *makereport.Engine) *client {
	t.Helper()
	for _, tr := range transports {
		if tr.name == "nethttp" {
			return &client{t: t, do: tr.build(engine)}
		}
	}
	t.Fatal("nethttp transport missing")
	return nil
}

func TestNetHTTP_CustomBodyLimit(t *testing.T) {
	engine := makereport.New()
	engine.SetMaxBodySize(1024)
	s, err := makereport.NewLocalAssetStorage(t.TempDir())
	require.NoError(t, err)
	engine.SetAssetStorage(s)
	c := netHTTPClient(t, engine)

	assertJSON(t, c.jsonReq("POST", "/api/templates", map[string]any{"name": "S", "slug": "inv"}), 201)

	big := `{"name":"` + strings.Repeat("a", 2048) + `"}`
	assertError(t, c.rawJSON("POST", "/api/templates", big), 413, "request body too large")
	assertError(t, c.rawJSON("POST", "/api/render/preview-by-slug/inv", big), 413, "request body too large")
	assertJSON(t, c.rawJSON("POST", "/api/templates", `{"name":"ok"}`), 201)

	assertError(t, c.multipartUpload("logo", "logo.png", append(pngBytes, make([]byte, 2048)...)),
		413, "request body too large")
	assertJSON(t, c.multipartUpload("logo", "logo.png", pngBytes), 201)
}

func TestNetHTTP_SetMaxBodySizeNonPositiveRestoresDefault(t *testing.T) {
	engine := makereport.New()
	engine.SetMaxBodySize(1024)
	engine.SetMaxBodySize(0)
	c := netHTTPClient(t, engine)

	body := `{"name":"` + strings.Repeat("a", 2048) + `"}`
	assertJSON(t, c.rawJSON("POST", "/api/templates", body), 201)
}

// The net/http transport hands handlers a decoded path parameter.
func TestNetHTTP_EncodedSlug(t *testing.T) {
	c := netHTTPClient(t, makereport.New())
	assertJSON(t, c.jsonReq("POST", "/api/templates", map[string]any{"name": "A", "slug": "my slug"}), 201)

	r := c.get("/api/templates/by-slug/my%20slug")
	assertJSON(t, r, 200)
	assert.Equal(t, "my slug", r.decode(t)["slug"])
}

// A response that cannot be encoded answers a clean 500 and reaches the host's logger.
type nanDataSource struct{}

func (nanDataSource) Fetch(_ context.Context, _ map[string]any) (any, error) {
	return map[string]any{"x": math.NaN()}, nil
}

func (nanDataSource) TestConnection(_ context.Context) error { return nil }

func TestContract_UnencodableResponseIsLogged(t *testing.T) {
	var logs bytes.Buffer
	setup := func(engine *makereport.Engine) {
		engine.RegisterDataSource("nan", nanDataSource{})
		engine.SetLogger(slog.New(slog.NewJSONHandler(&logs, nil)))
	}
	runContract(t, setup, func(t *testing.T, c *client) {
		logs.Reset()
		assertError(t, c.rawJSON("POST", "/api/data-sources/nan/test-fetch", "{}"), 500, "internal error")
		assert.Contains(t, logs.String(), "encode response")
	})
}

func TestBasePathIsNormalized(t *testing.T) {
	engine := makereport.New()
	assert.Equal(t, "", engine.BasePath())
	engine.SetBasePath("designer/")
	assert.Equal(t, "/designer", engine.BasePath())
}
