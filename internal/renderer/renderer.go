// Package renderer provides shared CSS and document-wrapper functions for raw mode rendering.
package renderer

import "fmt"

// WrapHTMLDocument wraps a body fragment and CSS into a complete HTML document.
func WrapHTMLDocument(body, css string) string {
	return fmt.Sprintf(
		`<!DOCTYPE html><html><head><meta charset="utf-8"><style>%s</style></head><body>%s</body></html>`,
		css, body,
	)
}
