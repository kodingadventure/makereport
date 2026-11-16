package goweasy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxSniffLen is the number of leading bytes read for MIME sniffing
// (business rule 1).
const maxSniffLen = 512

// maxMultipartMemory is how much of a multipart upload is kept in memory; the
// rest spills to temporary files.
const maxMultipartMemory = 32 << 20

// contentReader is the optional interface an AssetStorage implements to serve
// raw bytes for GET /api/assets/{id}/content. Kept separate from AssetStorage
// itself so the public interface stays minimal — the built-in
// LocalAssetStorage implements it; custom AssetStorage implementations may
// opt in too, but aren't required to.
type contentReader interface {
	ReadContent(ctx context.Context, id string) (io.ReadCloser, *Asset, error)
}

// isAcceptedMimeType implements business rule 1: accept image/* and the font
// set, including the application/octet-stream fallback DetectContentType
// often returns for .ttf/.otf/.woff — reject clearly-wrong types such as
// text/plain or text/html.
func isAcceptedMimeType(mimeType string) bool {
	base, _, _ := strings.Cut(mimeType, ";")
	if strings.HasPrefix(base, "image/") {
		return true
	}
	switch base {
	case "font/ttf", "font/otf", "font/woff", "font/woff2",
		"application/font-sfnt", "application/font-woff", "application/font-woff2",
		"application/vnd.ms-fontobject", "application/octet-stream":
		return true
	}
	return strings.HasPrefix(base, "application/font-")
}

// uploadID returns the "id" form field of an upload. When it is missing or
// malformed it answers 400 and reports false.
func (gw *Goweasy) uploadID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PostFormValue("id")
	if id == "" {
		gw.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "id is required"})
		return "", false
	}
	if !ValidAssetID(id) {
		gw.writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "id must be lowercase alphanumeric segments separated by hyphens",
		})
		return "", false
	}
	return id, true
}

// uploadAssetHandler handles POST /api/assets (multipart, field "file").
func (gw *Goweasy) uploadAssetHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	// A body over the limit is the only parse failure that matters here: any
	// other one (a non-multipart request) falls through to the checks below.
	var tooLarge *http.MaxBytesError
	if err := r.ParseMultipartForm(maxMultipartMemory); errors.As(err, &tooLarge) {
		gw.errorJSON(w, r, http.StatusRequestEntityTooLarge, errRequestTooLarge)
		return
	}
	if r.MultipartForm != nil {
		defer func() { _ = r.MultipartForm.RemoveAll() }()
	}

	id, ok := gw.uploadID(w, r)
	if !ok {
		return
	}

	f, fileHeader, err := r.FormFile("file")
	if err != nil {
		gw.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"error": "file is required"})
		return
	}
	defer func() { _ = f.Close() }()

	head := make([]byte, maxSniffLen)
	n, err := io.ReadFull(f, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	head = head[:n]

	sniffed := http.DetectContentType(head)
	if !isAcceptedMimeType(sniffed) {
		gw.writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": fmt.Sprintf("unsupported file type: %s", sniffed),
		})
		return
	}

	content := io.MultiReader(bytes.NewReader(head), f)
	asset, err := gw.assetStorage.Create(r.Context(), id, fileHeader.Filename, sniffed, content)
	if err != nil {
		gw.createAssetError(w, r, err)
		return
	}

	gw.writeJSON(w, http.StatusCreated, asset)
}

// createAssetError answers a failed AssetStorage.Create.
func (gw *Goweasy) createAssetError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidAssetID):
		gw.writeJSON(w, http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
	case errors.Is(err, ErrAssetIDExists):
		gw.writeJSON(w, http.StatusConflict, map[string]interface{}{"error": err.Error()})
	default:
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
	}
}

// listAssetsHandler handles GET /api/assets (skip/limit — business rule 9).
func (gw *Goweasy) listAssetsHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	skip := queryInt(r, "skip", 0)
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}

	assets, err := gw.assetStorage.List(r.Context(), skip, limit)
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	gw.writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  assets,
		"skip":  skip,
		"limit": limit,
	})
}

// assetContentHandler handles GET /api/assets/{id}/content — the browser
// preview resolver LocalAssetStorage.ResolveURL(forPDF=false) points at when
// no data: fallback is needed (business rule 2).
func (gw *Goweasy) assetContentHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	reader, ok := gw.assetStorage.(contentReader)
	if !ok {
		gw.errorJSON(w, r, http.StatusNotImplemented, errContentNotSupported)
		return
	}

	rc, asset, err := reader.ReadContent(r.Context(), r.PathValue("id"))
	if err != nil {
		gw.writeJSON(w, http.StatusNotFound, map[string]interface{}{"error": "asset not found"})
		return
	}
	defer func() { _ = rc.Close() }()

	data, err := io.ReadAll(rc)
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	writeBytes(w, asset.MimeType, data)
}

// deleteAssetHandler handles DELETE /api/assets/{id}.
func (gw *Goweasy) deleteAssetHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	if err := gw.assetStorage.Delete(r.Context(), r.PathValue("id")); err != nil {
		if errors.Is(err, ErrNotFound) {
			gw.writeJSON(w, http.StatusNotFound, map[string]interface{}{"error": "asset not found"})
			return
		}
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	writeNoContent(w)
}

// listFontsHandler handles GET /api/fonts — the CSS autocomplete source.
func (gw *Goweasy) listFontsHandler(w http.ResponseWriter, r *http.Request) {
	if gw.fontStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errFontStorageMissing)
		return
	}

	fonts, err := gw.fontStorage.ListFonts(r.Context())
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	gw.writeJSON(w, http.StatusOK, map[string]interface{}{"data": fonts})
}

// fontRescanner is the optional interface an AssetStorage implements to
// support directory-based font (re)scanning (ADR 0003). The built-in
// LocalAssetStorage implements it; rescanFontsHandler type-asserts against
// it, keeping the public AssetStorage interface itself free of this method —
// a custom AssetStorage with no filesystem concept simply doesn't support it.
type fontRescanner interface {
	RescanFonts(ctx context.Context) error
}

// rescanFontsHandler handles POST /api/fonts/rescan — no body/params (the
// scanned directory is configured only via LocalAssetStorage.SetFontDirectory
// in Go code, never from a request, to avoid a directory-traversal vector).
// Re-scans and fully replaces every Font/Asset record the previous scan
// created (ADR 0003).
func (gw *Goweasy) rescanFontsHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	rescanner, ok := gw.assetStorage.(fontRescanner)
	if !ok {
		gw.errorJSON(w, r, http.StatusNotImplemented, errFontRescanUnsupported)
		return
	}

	if err := rescanner.RescanFonts(r.Context()); err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	writeNoContent(w)
}

// sniffFontMimeType mirrors uploadAssetHandler's MIME sniffing. Font files
// frequently sniff as application/octet-stream — isAcceptedMimeType already
// treats that as valid for this reason, so scanFontFiles doesn't re-validate
// the result here.
func sniffFontMimeType(data []byte) string {
	n := min(len(data), maxSniffLen)
	return http.DetectContentType(data[:n])
}

// imageRescanner is the optional interface an AssetStorage implements to
// support directory-based image rescanning. The built-in
// LocalAssetStorage implements it; rescanImagesHandler type-asserts against it.
type imageRescanner interface {
	RescanImages(ctx context.Context) error
}

// rescanImagesHandler handles POST /api/images/rescan — no body/params.
// Re-scans and fully replaces every image Asset record the previous scan
// created.
func (gw *Goweasy) rescanImagesHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	rescanner, ok := gw.assetStorage.(imageRescanner)
	if !ok {
		gw.errorJSON(w, r, http.StatusNotImplemented, errImgRescanUnsupported)
		return
	}

	if err := rescanner.RescanImages(r.Context()); err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}
	writeNoContent(w)
}

// listImagesHandler handles GET /api/images — lists all filesystem-discovered
// image assets.
func (gw *Goweasy) listImagesHandler(w http.ResponseWriter, r *http.Request) {
	if gw.assetStorage == nil {
		gw.errorJSON(w, r, http.StatusServiceUnavailable, errAssetStorageMissing)
		return
	}

	skip := queryInt(r, "skip", 0)
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}

	assets, err := gw.assetStorage.List(r.Context(), skip, limit)
	if err != nil {
		gw.errorJSON(w, r, http.StatusInternalServerError, err)
		return
	}

	gw.writeJSON(w, http.StatusOK, map[string]interface{}{
		"data":  assets,
		"skip":  skip,
		"limit": limit,
	})
}
