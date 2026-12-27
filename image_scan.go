package makereport

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// imageFile is one image file discovered on disk, paired with its
// derived human-readable asset ID.
type imageFile struct {
	ID       string
	Path     string // absolute path to the original file on disk
	Filename string
	MimeType string
	Size     int64
}

// hasImageExtension reports whether filename ends in a recognized image extension.
func hasImageExtension(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".svg":
		return true
	}
	return false
}

// deriveImageID normalizes a filename into a valid, human-readable asset ID.
// Strips the extension, lowercases, replaces spaces/underscores with hyphens,
// collapses multiple hyphens, and strips leading/trailing hyphens.
// Returns an error if the result is empty or doesn't satisfy ValidAssetID.
func deriveImageID(filename string) (string, error) {
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, "_", "-")
	name = strings.ReplaceAll(name, " ", "-")

	// Collapse multiple consecutive hyphens.
	for strings.Contains(name, "--") {
		name = strings.ReplaceAll(name, "--", "-")
	}
	name = strings.Trim(name, "-")

	if name == "" {
		return "", fmt.Errorf("makereport: cannot derive asset ID from filename %q", filename)
	}
	if !ValidAssetID(name) {
		return "", fmt.Errorf("makereport: derived ID %q from filename %q is not valid", name, filename)
	}
	return name, nil
}

// scanImageFiles recursively walks dir and reads every file with a recognized
// image extension, deriving a human-readable asset ID from each filename.
func scanImageFiles(dir string) ([]imageFile, error) {
	var files []imageFile
	seen := make(map[string]string) // derived ID → original filename

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !hasImageExtension(d.Name()) {
			return nil
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		id, err := deriveImageID(d.Name())
		if err != nil {
			return nil
		}

		if existing, ok := seen[id]; ok {
			return fmt.Errorf(
				"makereport: image ID collision: %q and %q both derive to %q",
				existing, d.Name(), id,
			)
		}
		seen[id] = d.Name()

		mimeType := sniffImageMimeType(d.Name())

		files = append(files, imageFile{
			ID:       id,
			Path:     absPath,
			Filename: d.Name(),
			MimeType: mimeType,
			Size:     info.Size(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// sniffImageMimeType returns a MIME type based on the file extension.
// Unlike font files, image types are reliable from extensions alone.
func sniffImageMimeType(filename string) string {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	default:
		return "application/octet-stream"
	}
}
