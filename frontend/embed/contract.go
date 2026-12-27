// Package embed exposes the React embed contract
// (goweasy-designer.tsx + goweasy-designer-elements.d.ts +
// goweasy-designer-labels.ts) as embedded
// bytes, so cmd/makereport-sync can copy them into a consumer app without
// the consumer needing an npm package or a manual copy-paste.
package embed

import _ "embed"

// DesignerComponent is the contents of goweasy-designer.tsx — the
// reference <GoWeasyDesigner/> React wrapper.
//
//go:embed goweasy-designer.tsx
var DesignerComponent []byte

// DesignerTypes is the contents of goweasy-designer-elements.d.ts — the
// canonical JSX/prop/event contract for <goweasy-designer>.
//
//go:embed goweasy-designer-elements.d.ts
var DesignerTypes []byte

// DesignerLabels is the contents of goweasy-designer-labels.ts — the
// built-in English label dictionary and the label key/dictionary types
// consumers translate against.
//
//go:embed goweasy-designer-labels.ts
var DesignerLabels []byte
