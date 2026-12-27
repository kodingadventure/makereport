package handlebars

import "github.com/aymerick/raymond"

// AssetHelpers returns a helper map providing {{asset "id"}}, which emits
// the reference produced by resolve(id). resolve is expected to close over
// ctx + forPDF + the AssetStorage in the caller (package makereport), keeping this
// package free of an import cycle back to makereport.
func AssetHelpers(resolve func(id string) string) map[string]interface{} {
	return map[string]interface{}{
		"asset": func(id string) raymond.SafeString {
			return raymond.SafeString(resolve(id))
		},
	}
}
