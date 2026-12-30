package makereport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"time"
)

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestLocalAssetStorage_ResolveURL_ForPDF(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 2, 2)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	url, err := storage.ResolveURL(ctx, asset.ID, true)
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	if !strings.HasPrefix(url, "file://") {
		t.Errorf("forPDF=true: expected file:// prefix, got %q", url)
	}
	if !strings.HasSuffix(url, asset.ID) {
		t.Errorf("forPDF=true: expected url to end with asset id, got %q", url)
	}
}

func TestLocalAssetStorage_ResolveURL_ForPDF_RelativeBaseDirIsAbsolute(t *testing.T) {
	t.Chdir(t.TempDir())
	storage := newTestAssetStorage(t, "assets")
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 2, 2)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := storage.ResolveURL(ctx, asset.ID, true)
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	if !strings.HasPrefix(got, "file:///") {
		t.Errorf("expected file:/// prefix, got %q", got)
	}
	if !strings.HasSuffix(got, "/assets/logo") {
		t.Errorf("expected url to end with /assets/logo, got %q", got)
	}
}

func TestLocalAssetStorage_ResolveURL_ForPDF_EscapesSpaces(t *testing.T) {
	storage := newTestAssetStorage(t, filepath.Join(t.TempDir(), "my assets"))
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 2, 2)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := storage.ResolveURL(ctx, asset.ID, true)
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	if strings.Contains(got, " ") {
		t.Errorf("url must not contain a raw space, got %q", got)
	}
	if !strings.Contains(got, "my%20assets") {
		t.Errorf("expected escaped space (my%%20assets), got %q", got)
	}
}

func TestLocalAssetStorage_ResolveURL_PreviewWithPublicBaseURL(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	storage.SetPublicBaseURL("https://example.com")
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 2, 2)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	url, err := storage.ResolveURL(ctx, asset.ID, false)
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	want := "https://example.com/api/assets/" + asset.ID + "/content"
	if url != want {
		t.Errorf("forPDF=false with PublicBaseURL: got %q, want %q", url, want)
	}
}

func TestLocalAssetStorage_ResolveURL_PreviewFallsBackToDataURI(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 2, 2)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	url, err := storage.ResolveURL(ctx, asset.ID, false)
	if err != nil {
		t.Fatalf("ResolveURL: %v", err)
	}
	if !strings.HasPrefix(url, "data:image/png;base64,") {
		t.Errorf("forPDF=false without PublicBaseURL: expected data: URI, got %q", url[:min(40, len(url))])
	}
}

func TestLocalAssetStorage_Create_DecodesImageDimensions(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	asset, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 3, 5)))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if asset.Width == nil || asset.Height == nil {
		t.Fatalf("expected non-nil Width/Height, got Width=%v Height=%v", asset.Width, asset.Height)
	}
	if *asset.Width != 3 || *asset.Height != 5 {
		t.Errorf("got Width=%d Height=%d, want 3x5", *asset.Width, *asset.Height)
	}
}

func TestLocalAssetStorage_Create_NonImageLeavesDimensionsNil(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	content := strings.NewReader("not an image")
	asset, err := storage.Create(ctx, "font-file", "font.ttf", "application/octet-stream", content)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if asset.Width != nil || asset.Height != nil {
		t.Errorf("expected nil Width/Height for non-image, got Width=%v Height=%v", asset.Width, asset.Height)
	}
}

func TestLocalAssetStorage_Create_RejectsInvalidID(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	for _, id := range []string{"", "Logo", "logo.png", "_logo", "logo_2", "logo/2"} {
		_, err := storage.Create(ctx, id, "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1)))
		if !errors.Is(err, ErrInvalidAssetID) {
			t.Errorf("Create(id=%q): got err=%v, want ErrInvalidAssetID", id, err)
		}
	}
}

func TestLocalAssetStorage_Create_RejectsDuplicateID(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	if _, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1))); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	_, err := storage.Create(ctx, "logo", "logo-2.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1)))
	if !errors.Is(err, ErrAssetIDExists) {
		t.Errorf("duplicate Create: got err=%v, want ErrAssetIDExists", err)
	}
}

// writeFontFixture copies a real testdata font file into dir/name, so
// RescanFonts tests exercise the same SFNT-table parsing path as
// TestParseFontMetadata_RealLatoFiles rather than a synthetic stand-in.
func writeFontFixture(t *testing.T, dir, name, fixture string) {
	t.Helper()
	data := loadTestdataFont(t, fixture)
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatalf("write font fixture %s: %v", name, err)
	}
}

func TestLocalAssetStorage_RescanFonts_NoDirectorySetErrors(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())

	if err := storage.RescanFonts(context.Background()); err == nil {
		t.Fatal("expected error when no font directory is configured")
	}
}

func TestLocalAssetStorage_RescanFonts_RegistersFamilyFromDirectory(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	fontDir := t.TempDir()
	familyDir := filepath.Join(fontDir, "Lato")
	if err := os.MkdirAll(familyDir, 0o755); err != nil {
		t.Fatalf("mkdir family dir: %v", err)
	}
	writeFontFixture(t, familyDir, "Lato-Regular.ttf", "Lato-Regular.ttf")
	writeFontFixture(t, familyDir, "Lato-Bold.ttf", "Lato-Bold.ttf")
	writeFontFixture(t, familyDir, "Lato-Italic.ttf", "Lato-Italic.ttf")
	writeFontFixture(t, familyDir, "Lato-BoldItalic.ttf", "Lato-BoldItalic.ttf")
	// A non-font file dropped alongside the family (e.g. Google Fonts' own
	// OFL.txt/README.txt) must be silently ignored, not registered.
	if err := os.WriteFile(filepath.Join(familyDir, "OFL.txt"), []byte("license"), 0o644); err != nil {
		t.Fatalf("write license file: %v", err)
	}

	storage.SetFontDirectory(fontDir)
	if err := storage.RescanFonts(ctx); err != nil {
		t.Fatalf("RescanFonts: %v", err)
	}

	fonts, err := storage.ListFonts(ctx)
	if err != nil {
		t.Fatalf("ListFonts: %v", err)
	}
	if len(fonts) != 1 {
		t.Fatalf("expected 1 registered font, got %d", len(fonts))
	}
	font := fonts[0]
	if font.Family != "Lato" {
		t.Errorf("Family = %q, want %q", font.Family, "Lato")
	}
	if font.Regular == nil || font.Bold == nil || font.Italic == nil || font.BoldItalic == nil {
		t.Fatalf("expected all four faces present, got %+v", font)
	}

	// Each face was stored as an Asset resolvable through the normal path.
	url, err := storage.ResolveURL(ctx, *font.Regular, true)
	if err != nil {
		t.Fatalf("ResolveURL(regular): %v", err)
	}
	if !strings.HasPrefix(url, "file://") {
		t.Errorf("ResolveURL(regular) = %q, want file:// prefix", url)
	}

	// Face assets are stored (resolvable individually above) but excluded from
	// List() — they're internal to @font-face CSS generation, not something a
	// template author browses or references directly (ADR 0004).
	assets, err := storage.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(assets) != 0 {
		t.Fatalf("expected 0 listed assets (font faces excluded), got %d", len(assets))
	}
}

func TestLocalAssetStorage_RescanFonts_FullClearAndRebuild(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	fontDir := t.TempDir()
	writeFontFixture(t, fontDir, "Lato-Regular.ttf", "Lato-Regular.ttf")
	writeFontFixture(t, fontDir, "Lato-Bold.ttf", "Lato-Bold.ttf")

	storage.SetFontDirectory(fontDir)
	if err := storage.RescanFonts(ctx); err != nil {
		t.Fatalf("first RescanFonts: %v", err)
	}
	firstFonts, err := storage.ListFonts(ctx)
	if err != nil {
		t.Fatalf("ListFonts: %v", err)
	}
	if len(firstFonts) != 1 {
		t.Fatalf("expected 1 font after first scan, got %d", len(firstFonts))
	}
	firstRegularAssetID := *firstFonts[0].Regular

	// A manually-created asset unrelated to any scan must survive rescans.
	_, err = storage.Create(ctx, "manual-logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1)))
	if err != nil {
		t.Fatalf("create manual asset: %v", err)
	}

	// Remove the Bold face from disk and rescan: the family should still be
	// registered (Regular alone is enough), but under a fresh Font/Asset ID
	// and the old ones gone, per ADR 0003's full clear & rebuild semantics.
	if err := os.Remove(filepath.Join(fontDir, "Lato-Bold.ttf")); err != nil {
		t.Fatalf("remove bold fixture: %v", err)
	}
	if err := storage.RescanFonts(ctx); err != nil {
		t.Fatalf("second RescanFonts: %v", err)
	}

	secondFonts, err := storage.ListFonts(ctx)
	if err != nil {
		t.Fatalf("ListFonts: %v", err)
	}
	if len(secondFonts) != 1 {
		t.Fatalf("expected 1 font after second scan, got %d", len(secondFonts))
	}
	if secondFonts[0].Bold != nil {
		t.Errorf("expected Bold slot empty after removing the file, got %v", *secondFonts[0].Bold)
	}
	if secondFonts[0].ID == firstFonts[0].ID {
		t.Error("expected a fresh Font ID after rebuild, got the same one")
	}

	if _, err := storage.GetFont(ctx, firstFonts[0].ID); err == nil {
		t.Error("expected the first scan's Font record to be gone")
	}
	if _, err := storage.Get(ctx, firstRegularAssetID); err == nil {
		t.Error("expected the first scan's Regular face Asset to be gone")
	}

	// The manually-created asset must not have been touched by the rescan.
	if _, err := storage.Get(ctx, "manual-logo"); err != nil {
		t.Errorf("expected manually-created asset to survive rescan, got err=%v", err)
	}
}

// TestLocalAssetStorage_List_ExcludesFontFacesButKeepsManualAssets covers
// ADR 0004: font face Assets (internal to @font-face CSS generation) must never
// appear in List() — the source GET /api/assets, the Assets panel, and the
// HTML "{{" autocomplete all read from — while manually-created assets do,
// both before and after a rescan.
func TestLocalAssetStorage_List_ExcludesFontFacesButKeepsManualAssets(t *testing.T) {
	storage := newTestAssetStorage(t, t.TempDir())
	ctx := context.Background()

	fontDir := t.TempDir()
	writeFontFixture(t, fontDir, "Lato-Regular.ttf", "Lato-Regular.ttf")
	storage.SetFontDirectory(fontDir)
	if err := storage.RescanFonts(ctx); err != nil {
		t.Fatalf("RescanFonts: %v", err)
	}

	_, err := storage.Create(ctx, "manual-logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1)))
	if err != nil {
		t.Fatalf("create manual asset: %v", err)
	}

	assets, err := storage.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(assets) != 1 || assets[0].ID != "manual-logo" {
		t.Fatalf("expected List() to contain only manual-logo, got %+v", assets)
	}

	// Rescanning must not change what List() reports.
	if err := storage.RescanFonts(ctx); err != nil {
		t.Fatalf("second RescanFonts: %v", err)
	}
	assets, err = storage.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("List after rescan: %v", err)
	}
	if len(assets) != 1 || assets[0].ID != "manual-logo" {
		t.Fatalf("expected List() to still contain only manual-logo after rescan, got %+v", assets)
	}
}

func listIDs(t *testing.T, s *LocalAssetStorage) []string {
	t.Helper()
	assets, err := s.List(context.Background(), 0, 100)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	ids := make([]string, 0, len(assets))
	for _, a := range assets {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestLocalAssetStorage_Persistence_SurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()

	first := newTestAssetStorage(t, dir)
	logoPNG := pngBytes(t, 3, 5)
	if _, err := first.Create(ctx, "logo", "Company Logo.png", "image/png", bytes.NewReader(logoPNG)); err != nil {
		t.Fatalf("Create logo: %v", err)
	}
	if _, err := first.Create(ctx, "aaa-notes", "notes.txt", "text/plain", strings.NewReader("hello")); err != nil {
		t.Fatalf("Create notes: %v", err)
	}
	wantList, err := first.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	second := newTestAssetStorage(t, dir)
	gotList, err := second.List(ctx, 0, 100)
	if err != nil {
		t.Fatalf("List after restart: %v", err)
	}
	if len(gotList) != len(wantList) {
		t.Fatalf("got %d assets after restart, want %d", len(gotList), len(wantList))
	}
	for i := range wantList {
		w, g := wantList[i], gotList[i]
		if g.ID != w.ID || g.Name != w.Name || g.MimeType != w.MimeType || g.Size != w.Size {
			t.Errorf("asset %d: got %+v, want %+v", i, g, w)
		}
		if (g.Width == nil) != (w.Width == nil) || (g.Width != nil && *g.Width != *w.Width) {
			t.Errorf("asset %s: width got %v, want %v", w.ID, g.Width, w.Width)
		}
		if (g.Height == nil) != (w.Height == nil) || (g.Height != nil && *g.Height != *w.Height) {
			t.Errorf("asset %s: height got %v, want %v", w.ID, g.Height, w.Height)
		}
	}
	// Creation order, not id order: "logo" was created before "aaa-notes".
	if gotList[0].ID != "logo" || gotList[1].ID != "aaa-notes" {
		t.Errorf("order after restart: got %s, %s; want logo, aaa-notes", gotList[0].ID, gotList[1].ID)
	}

	got, err := second.Get(ctx, "logo")
	if err != nil || got.Name != "Company Logo.png" {
		t.Fatalf("Get logo: %+v, %v", got, err)
	}
	if _, err := second.ResolveURL(ctx, "logo", true); err != nil {
		t.Errorf("ResolveURL after restart: %v", err)
	}
	rc, _, err := second.ReadContent(ctx, "logo")
	if err != nil {
		t.Fatalf("ReadContent after restart: %v", err)
	}
	_ = rc.Close()
}

func TestLocalAssetStorage_Persistence_WritesVersionedSidecar(t *testing.T) {
	dir := t.TempDir()
	storage := newTestAssetStorage(t, dir)
	logoPNG := pngBytes(t, 2, 4)
	ctx := context.Background()
	if _, err := storage.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(logoPNG)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "logo.meta.json"))
	if err != nil {
		t.Fatalf("read meta: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal meta: %v", err)
	}
	if got["version"] != float64(1) || got["id"] != "logo" || got["name"] != "logo.png" ||
		got["mimeType"] != "image/png" || got["width"] != float64(2) || got["height"] != float64(4) {
		t.Errorf("unexpected meta: %s", data)
	}
	if _, ok := got["path"]; ok {
		t.Errorf("meta must not contain path: %s", data)
	}
	if _, err := os.Stat(filepath.Join(dir, "logo.meta.json.tmp")); !os.IsNotExist(err) {
		t.Errorf("temp meta file left behind: %v", err)
	}
}

func TestLocalAssetStorage_Persistence_FileWithoutMetaFallsBack(t *testing.T) {
	dir := t.TempDir()
	png := pngBytes(t, 7, 9)
	if err := os.WriteFile(filepath.Join(dir, "driver2"), png, 0o644); err != nil {
		t.Fatal(err)
	}

	storage := newTestAssetStorage(t, dir)
	got, err := storage.Get(context.Background(), "driver2")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.Name != "driver2" || got.MimeType != "image/png" || got.Size != int64(len(png)) {
		t.Errorf("fallback asset: %+v", got)
	}
	if got.Width == nil || *got.Width != 7 || *got.Height != 9 {
		t.Errorf("fallback dimensions: %v x %v", got.Width, got.Height)
	}
	if _, err := os.Stat(filepath.Join(dir, "driver2.meta.json")); !os.IsNotExist(err) {
		t.Errorf("fallback must not write a meta file: %v", err)
	}
}

func TestLocalAssetStorage_Persistence_DeleteRemovesAssetAndMeta(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	first := newTestAssetStorage(t, dir)
	if _, err := first.Create(ctx, "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1))); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := first.Delete(ctx, "logo"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "logo.meta.json")); !os.IsNotExist(err) {
		t.Errorf("meta file should be removed: %v", err)
	}
	if ids := listIDs(t, newTestAssetStorage(t, dir)); len(ids) != 0 {
		t.Errorf("assets after restart: %v, want none", ids)
	}
}

func TestLocalAssetStorage_Persistence_BadMetaFallsBackAndStrayFilesIgnored(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	png := string(pngBytes(t, 1, 1))
	write("corrupt", png)
	write("corrupt.meta.json", "{not json")
	write("wrong-version", png)
	write("wrong-version.meta.json", `{"version":2,"id":"wrong-version","name":"x.png","mimeType":"image/png","size":1}`)
	write("wrong-id", png)
	write("wrong-id.meta.json", `{"version":1,"id":"other","name":"x.png","mimeType":"image/png","size":1}`)
	write("orphan.meta.json", `{"version":1,"id":"orphan","name":"x.png","mimeType":"image/png","size":1}`)
	write("half.meta.json.tmp", "{")
	write(".DS_Store", "junk")
	write("Not_An_ID.png", png)
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Fallback order is mod time, then id: pin the mod times so id decides.
	fixed := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"corrupt", "wrong-id", "wrong-version"} {
		if err := os.Chtimes(filepath.Join(dir, id), fixed, fixed); err != nil {
			t.Fatal(err)
		}
	}

	storage := newTestAssetStorage(t, dir)
	ids := listIDs(t, storage)
	want := []string{"corrupt", "wrong-id", "wrong-version"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("assets: got %v, want %v", ids, want)
	}
	for _, id := range want {
		a, err := storage.Get(context.Background(), id)
		if err != nil || a.Name != id || a.MimeType != "image/png" {
			t.Errorf("%s: got %+v, %v; want fallback name %q", id, a, err, id)
		}
	}
}

func TestLocalAssetStorage_Create_MetaWriteFailureRemovesAssetFile(t *testing.T) {
	dir := t.TempDir()
	storage := newTestAssetStorage(t, dir)
	// A directory squatting on the temp meta path makes the sidecar write fail.
	if err := os.Mkdir(filepath.Join(dir, "logo.meta.json.tmp"), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := storage.Create(context.Background(), "logo", "logo.png", "image/png", bytes.NewReader(pngBytes(t, 1, 1)))
	if err == nil {
		t.Fatal("expected Create to fail when the sidecar cannot be written")
	}
	if _, statErr := os.Stat(filepath.Join(dir, "logo")); !os.IsNotExist(statErr) {
		t.Errorf("asset file should be removed after failed Create: %v", statErr)
	}
	if ids := listIDs(t, storage); len(ids) != 0 {
		t.Errorf("failed Create must not register the asset: %v", ids)
	}
}

func TestLocalAssetStorage_Create_InterruptedUploadLeavesNoFile(t *testing.T) {
	dir := t.TempDir()
	storage := newTestAssetStorage(t, dir)
	broken := io.MultiReader(bytes.NewReader(pngBytes(t, 1, 1)), iotest.ErrReader(errors.New("connection lost")))

	if _, err := storage.Create(context.Background(), "logo", "logo.png", "image/png", broken); err == nil {
		t.Fatal("expected Create to fail when the content cannot be read")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("failed Create left files behind: %v", entries)
	}
	if ids := listIDs(t, newTestAssetStorage(t, dir)); len(ids) != 0 {
		t.Errorf("failed Create shows up as an asset after a restart: %v", ids)
	}
}

func TestLocalAssetStorage_RescanImages_KeepsUploadedAssetOnIDClash(t *testing.T) {
	baseDir := t.TempDir()
	ctx := context.Background()

	first := newTestAssetStorage(t, baseDir)
	uploaded := pngBytes(t, 4, 4)
	if _, err := first.Create(ctx, "farmer-1", "farmer-1.jpg", "image/png", bytes.NewReader(uploaded)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	imageDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(imageDir, "farmer-1.jpg"), pngBytes(t, 1, 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(imageDir, "other.png"), pngBytes(t, 1, 1), 0o644); err != nil {
		t.Fatal(err)
	}

	// Restart so the uploaded asset is the reloaded one, then scan twice
	// (the second scan clears the first scan's records).
	storage := newTestAssetStorage(t, baseDir)
	storage.SetImageDirectory(imageDir)
	for scan := 1; scan <= 2; scan++ {
		if err := storage.RescanImages(ctx); err != nil {
			t.Fatalf("RescanImages #%d: %v", scan, err)
		}
		got, err := storage.Get(ctx, "farmer-1")
		if err != nil {
			t.Fatalf("Get farmer-1 after scan #%d: %v", scan, err)
		}
		if got.Path != "" || got.Name != "farmer-1.jpg" || got.Size != int64(len(uploaded)) {
			t.Errorf("scan #%d replaced the uploaded asset: %+v", scan, got)
		}
		if ids := listIDs(t, storage); strings.Join(ids, ",") != "farmer-1,other" {
			t.Errorf("scan #%d assets: %v, want farmer-1,other", scan, ids)
		}
	}

	// Deleting the uploaded asset must not touch the scanned image directory.
	if err := storage.Delete(ctx, "farmer-1"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := os.Stat(filepath.Join(imageDir, "farmer-1.jpg")); err != nil {
		t.Errorf("scanned source file must survive: %v", err)
	}
}

func newTestAssetStorage(t *testing.T, baseDir string) *LocalAssetStorage {
	t.Helper()
	s, err := NewLocalAssetStorage(baseDir)
	if err != nil {
		t.Fatalf("NewLocalAssetStorage: %v", err)
	}
	return s
}

func TestNewLocalAssetStorage_BaseDirIsFile_ReturnsError(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := NewLocalAssetStorage(file)
	if err == nil {
		t.Fatalf("want error for file baseDir, got storage %v", s)
	}
	if s != nil {
		t.Errorf("storage = %v, want nil on error", s)
	}
}
