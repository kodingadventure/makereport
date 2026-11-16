package renderer

import (
	"fmt"
	"strings"
)

// FontFaceRule is one resolved @font-face declaration. URL is already
// resolved via AssetStorage.ResolveURL(ctx, faceID, forPDF) by the caller —
// this package must not know about Font/AssetStorage (no import cycle).
type FontFaceRule struct {
	Family string // CSS font-family value
	Weight string // "normal" | "bold"
	Style  string // "normal" | "italic"
	URL    string
}

// FontFaceCSS emits one @font-face block per rule. Callers only pass present
// faces (ADR 0002, business rule 5) — an empty slice yields "".
func FontFaceCSS(rules []FontFaceRule) string {
	var sb strings.Builder
	for _, r := range rules {
		fmt.Fprintf(&sb,
			"@font-face {\n  font-family: '%s';\n  font-weight: %s;\n  font-style: %s;\n  src: url(%s);\n}\n",
			r.Family, r.Weight, r.Style, r.URL,
		)
	}
	return sb.String()
}
