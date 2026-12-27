package makereport

import (
	"io/fs"
	"os"
	"path/filepath"
)

// scanFontFiles recursively walks dir and reads every file with a recognized
// font extension (hasFontExtension) into a fontFile: metadata comes from ParseFontMetadata,
// falling back to guessFontMetadataFromFilename when the format can't be
// read (e.g. WOFF2). A file that yields no usable family either way is
// silently dropped — there is no per-file "skipped" report for a directory
// scan, unlike the old HTTP upload flow.
func scanFontFiles(dir string) ([]fontFile, error) {
	var files []fontFile
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !hasFontExtension(d.Name()) {
			return nil
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		meta, err := ParseFontMetadata(data)
		if err != nil {
			guessed := guessFontMetadataFromFilename(d.Name())
			if guessed.Family == "" {
				return nil
			}
			meta = &guessed
		}

		files = append(files, fontFile{
			Filename: d.Name(),
			Path:     absPath,
			Data:     data,
			MimeType: sniffFontMimeType(data),
			Meta:     *meta,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
