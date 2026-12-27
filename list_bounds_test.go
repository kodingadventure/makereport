package makereport

import (
	"context"
	"encoding/json"
	"math"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestListRoutesClampSkipAndLimit(t *testing.T) {
	app, _ := newAssetTestApp(t)

	cases := []struct {
		query       string
		skip, limit int
	}{
		{"", 0, 50},
		{"?skip=-1&limit=-1", 0, 50},
		{"?skip=-100&limit=0", 0, 50},
		{"?skip=2&limit=101", 2, 100},
		{"?skip=1&limit=1", 1, 1},
	}
	for _, route := range []string{"/api/templates", "/api/assets", "/api/images"} {
		for _, c := range cases {
			resp, err := app.Test(httptest.NewRequest("GET", route+c.query, nil))
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			var body struct{ Skip, Limit int }
			err = json.NewDecoder(resp.Body).Decode(&body)
			_ = resp.Body.Close()
			if err != nil || resp.StatusCode != 200 {
				t.Fatalf("GET %s%s: status %d, %v", route, c.query, resp.StatusCode, err)
			}
			if body.Skip != c.skip || body.Limit != c.limit {
				t.Errorf("GET %s%s: skip=%d limit=%d, want %d and %d",
					route, c.query, body.Skip, body.Limit, c.skip, c.limit)
			}
		}
	}
}

func TestBuiltInListsAcceptNegativeSkip(t *testing.T) {
	ctx := context.Background()

	templates := NewMemoryStorage()
	if err := templates.Create(ctx, &Template{Name: "a"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	assets := newTestAssetStorage(t, t.TempDir())
	if _, err := assets.Create(ctx, "a", "a.txt", "image/png", strings.NewReader("x")); err != nil {
		t.Fatalf("Create: %v", err)
	}

	for _, args := range [][2]int{{-1, 0}, {-5, 10}, {0, math.MaxInt}} {
		gotTemplates, err := templates.List(ctx, args[0], args[1])
		if err != nil || len(gotTemplates) != 1 {
			t.Errorf("MemoryStorage.List(%d, %d) = %d items, %v", args[0], args[1], len(gotTemplates), err)
		}
		gotAssets, err := assets.List(ctx, args[0], args[1])
		if err != nil || len(gotAssets) != 1 {
			t.Errorf("LocalAssetStorage.List(%d, %d) = %d items, %v", args[0], args[1], len(gotAssets), err)
		}
	}
}

func TestListRoutesDoNotExposeAssetPaths(t *testing.T) {
	app, engine := newAssetTestApp(t)
	dir := filepath.Join(t.TempDir(), "secret-image-folder")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "logo.png"), pngBytes(t, 2, 2), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	storage := engine.assetStorage.(*LocalAssetStorage)
	storage.SetImageDirectory(dir)
	if err := storage.RescanImages(context.Background()); err != nil {
		t.Fatalf("RescanImages: %v", err)
	}

	for _, route := range []string{"/api/images", "/api/assets"} {
		resp, err := app.Test(httptest.NewRequest("GET", route, nil))
		if err != nil {
			t.Fatalf("app.Test: %v", err)
		}
		var body struct{ Data []map[string]any }
		err = json.NewDecoder(resp.Body).Decode(&body)
		_ = resp.Body.Close()
		if err != nil || len(body.Data) != 1 {
			t.Fatalf("GET %s: %d assets, %v", route, len(body.Data), err)
		}
		raw, _ := json.Marshal(body)
		if _, ok := body.Data[0]["path"]; ok || strings.Contains(string(raw), "secret-image-folder") {
			t.Errorf("GET %s leaks the server path: %s", route, raw)
		}
	}
}
