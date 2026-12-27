// Package embed exposes the React embed contract
// (makereport-designer.tsx + makereport-designer-elements.d.ts +
// makereport-designer-labels.ts) as embedded
// bytes, so cmd/makereport-sync can copy them into a consumer app without
// the consumer needing an npm package or a manual copy-paste.
package embed

import _ "embed"

// DesignerComponent is the contents of makereport-designer.tsx — the
// reference <MakeReportDesigner/> React wrapper.
//
//go:embed makereport-designer.tsx
var DesignerComponent []byte

// DesignerTypes is the contents of makereport-designer-elements.d.ts — the
// canonical JSX/prop/event contract for <makereport-designer>.
//
//go:embed makereport-designer-elements.d.ts
var DesignerTypes []byte

// DesignerLabels is the contents of makereport-designer-labels.ts — the
// built-in English label dictionary and the label key/dictionary types
// consumers translate against.
//
//go:embed makereport-designer-labels.ts
var DesignerLabels []byte
