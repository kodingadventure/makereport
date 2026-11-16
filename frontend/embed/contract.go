// Package embed exposes the React embed contract
// (goweasy-designer.tsx + goweasy-designer-elements.d.ts) as embedded
// bytes, so cmd/goweasy-sync can copy them into a consumer app without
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
