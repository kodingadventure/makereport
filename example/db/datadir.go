package db

import "os"

// DataDir returns the directory that holds the example's SQLite file. The
// EXAMPLE_DATA_DIR environment variable overrides def; the browser tests set
// it so they never touch a developer's own example/data.
func DataDir(def string) string {
	if dir := os.Getenv("EXAMPLE_DATA_DIR"); dir != "" {
		return dir
	}
	return def
}
