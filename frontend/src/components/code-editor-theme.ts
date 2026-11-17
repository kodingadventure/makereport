import { EditorView } from "@uiw/react-codemirror";

// CodeMirror ignores the surrounding font; read the Mantine theme's
// monospace family and size so hosts can restyle it via `theme`.
export const codeEditorTheme = EditorView.theme({
  "&": { fontSize: "var(--mantine-font-size-sm)" },
  ".cm-scroller": { fontFamily: "var(--mantine-font-family-monospace)" },
});
