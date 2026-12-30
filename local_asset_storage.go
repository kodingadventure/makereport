package makereport

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"  // register GIF decoder for DecodeConfig
	_ "image/jpeg" // register JPEG decoder for DecodeConfig
	_ "image/png"  // register PNG decoder for DecodeConfig
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// LocalAssetStorage is the built-in disk-backed AssetStorage/FontStorage
// default: uploaded asset bytes live under BaseDir/<id> with a small sidecar
// BaseDir/<id>.meta.json that lets the list survive a restart (ADR 0008).
// Font records and scanned (path-based) assets stay in memory and are rebuilt
// by RescanFonts/RescanImages. Replaceable via SetAssetStorage/SetFontStorage.
type LocalAssetStorage struct {
	mu            sync.RWMutex
	baseDir       string
	publicBaseURL string
	assets        map[string]*Asset
	assetOrder    []string
	fonts         map[string]*Font

	// fontDir is the directory RescanFonts scans (ADR 0003). Configured only
	// via SetFontDirectory — never accepted as an HTTP request parameter, to
	// avoid a directory-traversal vector.
	fontDir string
	// imageDir is the directory RescanImages scans. Configured only via
	// SetImageDirectory — never accepted as an HTTP request parameter.
	imageDir string
	// scannedFontFaceAssetIDs/scannedFontIDs/scannedImageIDs track exactly the
	// records the last RescanFonts/RescanImages call created, so the next call
	// can clear precisely those (full clear & rebuild) without touching
	// assets/fonts created any other way (e.g. a manually-uploaded image).
	//
	// scannedFontFaceAssetIDs doubles as the exclusion set List() uses to keep
	// font face files (internal to @font-face CSS generation, never a
	// human-facing Asset) out of the general asset listing — see List()
	// (ADR 0004).
	scannedFontFaceAssetIDs []string
	scannedFontIDs          []string
	scannedImageIDs         []string
}

// NewLocalAssetStorage creates a LocalAssetStorage rooted at baseDir,
// creating the directory if it doesn't exist. It returns an error when the
// directory cannot be created (for example baseDir is an existing file).
func NewLocalAssetStorage(baseDir string) (*LocalAssetStorage, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("makereport: create asset base dir: %w", err)
	}
	s := &LocalAssetStorage{
		baseDir: baseDir,
		assets:  make(map[string]*Asset),
		fonts:   make(map[string]*Font),
	}
	s.loadUploadedAssets()
	return s, nil
}

// assetMetaVersion is the only sidecar format version this code reads or writes.
const assetMetaVersion = 1

// assetMeta is the on-disk shape of BaseDir/<id>.meta.json (ADR 0008). Path is
// never stored: only uploaded assets, which live at BaseDir/<id>, have a sidecar.
type assetMeta struct {
	Version   int       `json:"version"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	MimeType  string    `json:"mimeType"`
	Size      int64     `json:"size"`
	Width     *int      `json:"width,omitempty"`
	Height    *int      `json:"height,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *LocalAssetStorage) metaPath(id string) string {
	return filepath.Join(s.baseDir, id+".meta.json")
}

// writeAssetMeta writes the sidecar atomically (temp file + rename) so a crash
// never leaves a half-written meta file behind.
func (s *LocalAssetStorage) writeAssetMeta(meta assetMeta) error {
	data, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	final := s.metaPath(meta.ID)
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// readAssetMeta returns the sidecar for id, or false when it is missing,
// unreadable, malformed, of an unknown version or names a different id.
func (s *LocalAssetStorage) readAssetMeta(id string) (assetMeta, bool) {
	data, err := os.ReadFile(s.metaPath(id))
	if err != nil {
		return assetMeta{}, false
	}
	var meta assetMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return assetMeta{}, false
	}
	if meta.Version != assetMetaVersion || meta.ID != id {
		return assetMeta{}, false
	}
	return meta, true
}

// loadUploadedAssets rebuilds the in-memory asset list from baseDir. Every
// regular file whose name is a valid asset ID is an uploaded asset: its sidecar
// is used when valid, otherwise the metadata is reconstructed from the file
// (name = id, sniffed MIME, stat size, decoded dimensions, mod time) without
// writing a sidecar. Anything else in the directory is ignored; a file that
// cannot be read is skipped.
func (s *LocalAssetStorage) loadUploadedAssets() {
	entries, err := os.ReadDir(s.baseDir)
	if err != nil {
		return
	}

	type loaded struct {
		asset     *Asset
		createdAt time.Time
	}
	var found []loaded
	for _, entry := range entries {
		id := entry.Name()
		if !entry.Type().IsRegular() || !ValidAssetID(id) {
			continue
		}
		if meta, ok := s.readAssetMeta(id); ok {
			found = append(found, loaded{
				asset: &Asset{
					ID: id, Name: meta.Name, MimeType: meta.MimeType, Size: meta.Size,
					Width: meta.Width, Height: meta.Height,
				},
				createdAt: meta.CreatedAt,
			})
			continue
		}
		if asset, createdAt, ok := s.reconstructAsset(id); ok {
			found = append(found, loaded{asset: asset, createdAt: createdAt})
		}
	}

	sort.SliceStable(found, func(i, j int) bool {
		if !found[i].createdAt.Equal(found[j].createdAt) {
			return found[i].createdAt.Before(found[j].createdAt)
		}
		return found[i].asset.ID < found[j].asset.ID
	})
	for _, l := range found {
		s.assets[l.asset.ID] = l.asset
		s.assetOrder = append(s.assetOrder, l.asset.ID)
	}
}

// reconstructAsset builds an Asset for an upload file that has no usable
// sidecar. The MIME type is sniffed from the first 512 bytes, matching the
// upload handler, so a type accepted at upload time is reported the same way.
func (s *LocalAssetStorage) reconstructAsset(id string) (*Asset, time.Time, bool) {
	path := filepath.Join(s.baseDir, id)
	f, err := os.Open(path)
	if err != nil {
		return nil, time.Time{}, false
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return nil, time.Time{}, false
	}
	head := make([]byte, 512)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, time.Time{}, false
	}

	asset := &Asset{
		ID:       id,
		Name:     id,
		MimeType: http.DetectContentType(head[:n]),
		Size:     info.Size(),
	}
	asset.Width, asset.Height = decodeImageDimensions(path)
	return asset, info.ModTime(), true
}

// SetPublicBaseURL sets the externally-reachable base URL used to build HTTP
// preview references. Called by Engine.SetBaseURL when this storage is active.
func (s *LocalAssetStorage) SetPublicBaseURL(url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.publicBaseURL = url
}

// Create validates id, streams content to disk under BaseDir/<id>,
// best-effort decodes image dimensions, writes the BaseDir/<id>.meta.json
// sidecar and records metadata. When any step fails no asset file is left behind
// and the error is returned.
func (s *LocalAssetStorage) Create(_ context.Context, id, name, mimeType string, content io.Reader) (*Asset, error) {
	if !ValidAssetID(id) {
		return nil, ErrInvalidAssetID
	}

	s.mu.RLock()
	_, exists := s.assets[id]
	s.mu.RUnlock()
	if exists {
		return nil, ErrAssetIDExists
	}

	path := filepath.Join(s.baseDir, id)
	size, err := writeAssetFile(path, content)
	if err != nil {
		return nil, fmt.Errorf("makereport: write asset file: %w", err)
	}

	asset := &Asset{
		ID:       id,
		Name:     name,
		MimeType: mimeType,
		Size:     size,
	}
	asset.Width, asset.Height = decodeImageDimensions(path)

	meta := assetMeta{
		Version: assetMetaVersion, ID: id, Name: name, MimeType: mimeType, Size: size,
		Width: asset.Width, Height: asset.Height, CreatedAt: time.Now().UTC(),
	}
	if err := s.writeAssetMeta(meta); err != nil {
		_ = os.Remove(path)
		return nil, fmt.Errorf("makereport: write asset metadata: %w", err)
	}

	s.mu.Lock()
	s.assets[id] = asset
	s.assetOrder = append(s.assetOrder, id)
	s.mu.Unlock()

	return asset, nil
}

// writeAssetFile streams content to path through a temp file, so a failed or
// interrupted upload never leaves a partial file that the next start would list
// as an asset (an asset ID has no dot, so "<id>.tmp" is ignored).
func writeAssetFile(path string, content io.Reader) (int64, error) {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return 0, err
	}
	size, err := io.Copy(f, content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return 0, err
	}
	return size, nil
}

// decodeImageDimensions best-effort reads image Width/Height. Returns nil,nil
// when the file isn't a decodable image (business rule 8).
func decodeImageDimensions(path string) (*int, *int) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer func() { _ = f.Close() }()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, nil
	}
	w, h := cfg.Width, cfg.Height
	return &w, &h
}

func (s *LocalAssetStorage) Get(_ context.Context, id string) (*Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	asset, exists := s.assets[id]
	if !exists {
		return nil, fmt.Errorf("asset not found: %s", id)
	}
	return asset, nil
}

// List returns every human-facing asset (uploaded or filesystem-discovered
// images) in creation order, skip/limit paginated. Font face files are
// deliberately excluded (ADR 0004) — they're an internal implementation
// detail of @font-face CSS generation, never something a template author
// browses or references directly, and must not leak into the Assets panel or
// the "{{" HTML autocomplete, both of which read from this method. They
// remain individually resolvable via Get/ResolveURL, which resolveFontFaces
// (makereport.go) uses by ID, not List.
func (s *LocalAssetStorage) List(_ context.Context, skip, limit int) ([]*Asset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	fontFaceIDs := make(map[string]bool, len(s.scannedFontFaceAssetIDs))
	for _, id := range s.scannedFontFaceAssetIDs {
		fontFaceIDs[id] = true
	}

	assets := make([]*Asset, 0, len(s.assetOrder))
	for _, id := range s.assetOrder {
		if fontFaceIDs[id] {
			continue
		}
		assets = append(assets, s.assets[id])
	}

	skip = max(skip, 0)
	if skip >= len(assets) {
		return []*Asset{}, nil
	}
	end := len(assets)
	if limit > 0 && limit < end-skip {
		end = skip + limit
	}
	return assets[skip:end], nil
}

func (s *LocalAssetStorage) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	asset, exists := s.assets[id]
	if !exists {
		return fmt.Errorf("asset %s: %w", id, ErrNotFound)
	}

	delete(s.assets, id)
	for i, aid := range s.assetOrder {
		if aid == id {
			s.assetOrder = append(s.assetOrder[:i], s.assetOrder[i+1:]...)
			break
		}
	}

	// Only delete the file if it was copied into baseDir (uploaded assets).
	// Path-based assets (filesystem-discovered) are not owned by us.
	if asset.Path == "" {
		if err := os.Remove(filepath.Join(s.baseDir, id)); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("makereport: delete asset file: %w", err)
		}
		if err := os.Remove(s.metaPath(id)); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("makereport: delete asset metadata: %w", err)
		}
	}
	return nil
}

// ReadContent opens the stored file for id, for handlers that need to stream
// raw bytes directly (GET /api/assets/:id/content). Implements the optional
// contentReader interface assets_api.go type-asserts against, keeping the
// public AssetStorage interface itself free of a byte-streaming method.
func (s *LocalAssetStorage) ReadContent(_ context.Context, id string) (io.ReadCloser, *Asset, error) {
	s.mu.RLock()
	asset, exists := s.assets[id]
	s.mu.RUnlock()

	if !exists {
		return nil, nil, fmt.Errorf("asset not found: %s", id)
	}

	filePath := asset.Path
	if filePath == "" {
		filePath = filepath.Join(s.baseDir, id)
	}

	f, err := os.Open(filePath)
	if err != nil {
		return nil, nil, fmt.Errorf("makereport: open asset file: %w", err)
	}
	return f, asset, nil
}

// ResolveURL turns an asset ID into a reference a render can load:
// forPDF=true returns a file:// path the built-in PDF generator reads and
// inlines; forPDF=false returns an HTTP reference for an uploaded asset when
// PublicBaseURL is set, else a base64 data: URI built from the stored bytes.
//
// When asset.Path is set (filesystem-discovered assets like fonts), the
// original file path is used directly — no copy was made.
func (s *LocalAssetStorage) ResolveURL(_ context.Context, id string, forPDF bool) (string, error) {
	s.mu.RLock()
	asset, exists := s.assets[id]
	publicBaseURL := s.publicBaseURL
	s.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("asset not found: %s", id)
	}

	// Path-based assets (filesystem-discovered fonts and images):
	// resolve directly from the original file, no baseDir/id copy.
	filePath := asset.Path
	if filePath == "" {
		filePath = filepath.Join(s.baseDir, id)
	}

	if forPDF {
		// The PDF generator needs an absolute, valid file URL; a relative
		// baseDir or a path with spaces would otherwise produce a broken
		// reference.
		abs, err := filepath.Abs(filePath)
		if err != nil {
			return "", fmt.Errorf("makereport: resolve asset path: %w", err)
		}
		p := filepath.ToSlash(abs)
		if !strings.HasPrefix(p, "/") {
			p = "/" + p // Windows drive paths: C:/x -> /C:/x
		}
		return (&url.URL{Scheme: "file", Path: p}).String(), nil
	}

	if publicBaseURL != "" {
		// Path-based assets aren't in baseDir, so we can't serve them via
		// the content endpoint. Fall through to data URI for now.
		if asset.Path == "" {
			return publicBaseURL + "/api/assets/" + id + "/content", nil
		}
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("makereport: read asset file: %w", err)
	}
	return "data:" + asset.MimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}

// CreateFont assigns an ID (uuid) when font.ID is empty and stores the record.
func (s *LocalAssetStorage) CreateFont(_ context.Context, font *Font) error {
	if font.ID == "" {
		font.ID = uuid.New().String()
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.fonts[font.ID] = font
	return nil
}

func (s *LocalAssetStorage) GetFont(_ context.Context, id string) (*Font, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	font, exists := s.fonts[id]
	if !exists {
		return nil, fmt.Errorf("font not found: %s", id)
	}
	return font, nil
}

func (s *LocalAssetStorage) ListFonts(_ context.Context) ([]*Font, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	fonts := make([]*Font, 0, len(s.fonts))
	for _, font := range s.fonts {
		fonts = append(fonts, font)
	}
	return fonts, nil
}

func (s *LocalAssetStorage) DeleteFont(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.fonts[id]; !exists {
		return fmt.Errorf("font not found: %s", id)
	}
	delete(s.fonts, id)
	return nil
}

// SetFontDirectory configures the directory RescanFonts scans. Go-code-only
// — called once by the host app at startup (ADR 0003). Never accept this as
// an HTTP request parameter: joining a caller-supplied path into a directory
// walk would be a directory-traversal vector.
func (s *LocalAssetStorage) SetFontDirectory(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.fontDir = dir
}

// RescanFonts walks the configured font directory (SetFontDirectory) and
// fully replaces every Font/Asset record the previous scan created with
// what's on disk right now — the directory is the sole source of truth, so a
// record whose file was deleted or renamed doesn't linger pointing at
// nothing. Each face becomes an Asset with a fresh UUID that points at the
// original file (no copy is made), and each family becomes a Font.
func (s *LocalAssetStorage) RescanFonts(ctx context.Context) error {
	s.mu.RLock()
	dir := s.fontDir
	prevAssetIDs := s.scannedFontFaceAssetIDs
	prevFontIDs := s.scannedFontIDs
	s.mu.RUnlock()

	if dir == "" {
		return errors.New("makereport: font directory not set, call SetFontDirectory first")
	}

	files, err := scanFontFiles(dir)
	if err != nil {
		return fmt.Errorf("makereport: scan font directory: %w", err)
	}

	for _, id := range prevFontIDs {
		_ = s.DeleteFont(ctx, id)
	}
	for _, id := range prevAssetIDs {
		_ = s.Delete(ctx, id)
	}

	var assetIDs, fontIDs []string
	for family, group := range groupByFamily(files) {
		font, faceAssetIDs, err := s.registerScannedFamily(ctx, family, assignSlots(group))
		if err != nil {
			return err
		}
		if font == nil {
			continue
		}
		assetIDs = append(assetIDs, faceAssetIDs...)
		fontIDs = append(fontIDs, font.ID)
	}

	s.mu.Lock()
	s.scannedFontFaceAssetIDs = assetIDs
	s.scannedFontIDs = fontIDs
	s.mu.Unlock()

	return nil
}

// registerScannedFamily stores one family's matched faces as Assets and
// registers the resulting Font. Returns a nil Font (no error) when slots has
// no usable Regular face: a family needs at least a Regular face to be worth registering.
func (s *LocalAssetStorage) registerScannedFamily(
	ctx context.Context, family string, slots fontSlots,
) (*Font, []string, error) {
	if slots.Regular == nil {
		return nil, nil, nil
	}

	var assetIDs []string
	font := &Font{Family: family}

	var err error
	if font.Regular, err = s.storeScannedFontFace(ctx, slots.Regular, &assetIDs); err != nil {
		return nil, nil, err
	}
	if slots.RegularWeightRange != "" {
		font.RegularWeightRange = &slots.RegularWeightRange
	}
	if slots.Bold != nil {
		if font.Bold, err = s.storeScannedFontFace(ctx, slots.Bold, &assetIDs); err != nil {
			return nil, nil, err
		}
	}
	if slots.Italic != nil {
		if font.Italic, err = s.storeScannedFontFace(ctx, slots.Italic, &assetIDs); err != nil {
			return nil, nil, err
		}
		if slots.ItalicWeightRange != "" {
			font.ItalicWeightRange = &slots.ItalicWeightRange
		}
	}
	if slots.BoldItalic != nil {
		if font.BoldItalic, err = s.storeScannedFontFace(ctx, slots.BoldItalic, &assetIDs); err != nil {
			return nil, nil, err
		}
	}

	if err := s.CreateFont(ctx, font); err != nil {
		return nil, nil, err
	}
	return font, assetIDs, nil
}

// storeScannedFontFace registers one matched face as a path-based Asset
// (no file copy — the original file in the font directory is the single
// source of truth), appending its ID to ids for the next RescanFonts's
// clear step.
func (s *LocalAssetStorage) storeScannedFontFace(_ context.Context, f *fontFile, ids *[]string) (*string, error) {
	id := uuid.New().String()
	if !ValidAssetID(id) {
		return nil, ErrInvalidAssetID
	}

	s.mu.RLock()
	_, exists := s.assets[id]
	s.mu.RUnlock()
	if exists {
		return nil, ErrAssetIDExists
	}

	asset := &Asset{
		ID:       id,
		Name:     f.Filename,
		MimeType: f.MimeType,
		Size:     int64(len(f.Data)),
		Path:     f.Path,
	}

	s.mu.Lock()
	s.assets[id] = asset
	s.assetOrder = append(s.assetOrder, id)
	s.mu.Unlock()

	*ids = append(*ids, id)
	return &id, nil
}

// SetImageDirectory configures the directory RescanImages scans. Go-code-only
// — called once by the host app at startup. Never accept this as an HTTP
// request parameter: joining a caller-supplied path into a directory walk
// would be a directory-traversal vector.
func (s *LocalAssetStorage) SetImageDirectory(dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.imageDir = dir
}

// RescanImages walks the configured image directory (SetImageDirectory) and
// fully replaces every Asset record the previous scan created with what's on
// disk right now — the directory is the sole source of truth. Each image file's
// ID is derived from its filename via deriveImageID (human-readable, e.g.
// "farmer-1.jpg" → "farmer-1"). Path-based assets point to the original file,
// no copy is made.
func (s *LocalAssetStorage) RescanImages(ctx context.Context) error {
	s.mu.RLock()
	dir := s.imageDir
	prevImageIDs := s.scannedImageIDs
	s.mu.RUnlock()

	if dir == "" {
		return errors.New("makereport: image directory not set, call SetImageDirectory first")
	}

	files, err := scanImageFiles(dir)
	if err != nil {
		return fmt.Errorf("makereport: scan image directory: %w", err)
	}

	// Clear previous scan's assets.
	for _, id := range prevImageIDs {
		_ = s.Delete(ctx, id)
	}

	var imageIDs []string
	for _, f := range files {
		// An uploaded asset (or any record this scan did not create) that
		// already owns the ID wins: uploaded IDs come from the client and use
		// the same shape as scan-derived IDs, so a clash is realistic.
		s.mu.RLock()
		_, taken := s.assets[f.ID]
		s.mu.RUnlock()
		if taken {
			continue
		}

		asset := &Asset{
			ID:       f.ID,
			Name:     f.Filename,
			MimeType: f.MimeType,
			Size:     f.Size,
			Path:     f.Path,
		}

		s.mu.Lock()
		s.assets[f.ID] = asset
		s.assetOrder = append(s.assetOrder, f.ID)
		s.mu.Unlock()

		imageIDs = append(imageIDs, f.ID)
	}

	s.mu.Lock()
	s.scannedImageIDs = imageIDs
	s.mu.Unlock()

	return nil
}
