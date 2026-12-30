package makereport

import (
	"context"
	"errors"
	"io"
	"regexp"
)

// Asset is a stored binary file (image or font file).
type Asset struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	Size     int64  `json:"size"`
	Width    *int   `json:"width,omitempty"`
	Height   *int   `json:"height,omitempty"`
	// Path is the absolute filesystem path to the original file, when the
	// asset was discovered from a local directory (fonts via RescanFonts,
	// and images via RescanImages). When set, ResolveURL uses this path
	// directly instead of baseDir/id — the directory is the single source
	// of truth, no copy is made. Empty for uploaded assets. Never encoded as
	// JSON, so the API does not show server paths.
	Path string `json:"-"`
}

// Font groups up to four Font Faces under one CSS family name.
// A Font is built from Assets — it is not itself an Asset.
type Font struct {
	ID      string  `json:"id"`
	Family  string  `json:"family"`
	Regular *string `json:"regular,omitempty"`
	// RegularWeightRange is a CSS font-weight range ("100 900") emitted
	// instead of the literal "normal" when Regular is a variable font, so
	// e.g. font-weight:600 resolves to that font's own interpolated weight
	// instead of the browser or PDF engine synthesizing a faux bold. Nil for a
	// static file. Set by LocalAssetStorage.RescanFonts (ADR 0003).
	RegularWeightRange *string `json:"regularWeightRange,omitempty"`
	Bold               *string `json:"bold,omitempty"`
	Italic             *string `json:"italic,omitempty"`
	// ItalicWeightRange mirrors RegularWeightRange for the Italic slot.
	ItalicWeightRange *string `json:"italicWeightRange,omitempty"`
	BoldItalic        *string `json:"boldItalic,omitempty"`
}

// assetIDPattern is the required Asset ID shape: lowercase alphanumeric
// segments separated by single hyphens. Anchored and free of ".", "/" so an
// implementation that joins id straight into a filesystem path (as
// LocalAssetStorage does) can't be pointed outside its base directory.
var assetIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidAssetID reports whether id is lowercase letters and digits in segments
// joined by single hyphens, such as "company-logo". AssetStorage
// implementations must reject anything that fails this check.
func ValidAssetID(id string) bool {
	return assetIDPattern.MatchString(id)
}

// ErrInvalidAssetID is returned by AssetStorage.Create when id fails ValidAssetID.
var ErrInvalidAssetID = errors.New("makereport: invalid asset id")

// ErrAssetIDExists is returned by AssetStorage.Create when id is already in use.
var ErrAssetIDExists = errors.New("makereport: asset id already exists")

// AssetStorage persists uploaded binaries and resolves them to a render-time
// reference. Mirrors Storage/DataSource: host app implements it, or uses the
// built-in LocalAssetStorage.
type AssetStorage interface {
	// Create stores content under the caller-supplied, human-readable id
	// (see ValidAssetID) rather than generating one. Returns
	// ErrInvalidAssetID or ErrAssetIDExists when id fails validation or is
	// already taken.
	Create(ctx context.Context, id, name, mimeType string, content io.Reader) (*Asset, error)
	Get(ctx context.Context, id string) (*Asset, error)
	// List returns human-facing assets only (ADR 0004) — an Asset created as
	// a font face (see FontStorage) must not appear here, since it's an
	// internal implementation detail of @font-face CSS generation, not
	// something a template author browses or references directly. It remains
	// reachable via Get/ResolveURL by ID.
	List(ctx context.Context, skip, limit int) ([]*Asset, error)
	// Delete removes the asset. It must return an error wrapping ErrNotFound
	// when no asset has that id (the API answers 404); any other error is 500.
	Delete(ctx context.Context, id string) error

	// ResolveURL turns an Asset ID into a render-ready reference.
	// forPDF=true:  readable by the PDFGenerator (e.g. file://).
	// forPDF=false: fetchable by a browser (e.g. https://).
	// Implementations without a reachable path/URL may return a data: URI.
	ResolveURL(ctx context.Context, id string, forPDF bool) (string, error)
}

// FontStorage manages Font records. Faces reference Assets already created
// through AssetStorage.
type FontStorage interface {
	CreateFont(ctx context.Context, font *Font) error
	GetFont(ctx context.Context, id string) (*Font, error)
	ListFonts(ctx context.Context) ([]*Font, error)
	DeleteFont(ctx context.Context, id string) error
}
