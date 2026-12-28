import { html } from "@codemirror/lang-html";
import type { EditorView } from "@uiw/react-codemirror";
import { Alert, Button, Group, Text, useComputedColorScheme } from "@mantine/core";
import { IconAlertTriangle, IconCode } from "@tabler/icons-react";
import CodeMirror from "@uiw/react-codemirror";
import prettier from "prettier/standalone";
import glimmerPlugin from "prettier/plugins/glimmer";
import htmlPlugin from "prettier/plugins/html";
import type { ReactNode } from "react";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { InsertSlot } from "../hooks/use-insert-target";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";
import type { Asset, SchemaNode } from "../types";
import { codeEditorTheme } from "./code-editor-theme";
import { handlebarsCompletions } from "./handlebars-completions";
import { findMisplacedBlock, type MisplacedBlock } from "./template-block-check";

interface HandlebarsHtmlEditorProps {
  label: string;
  value: string;
  onChange: (_value: string) => void;
  schemaMap?: Record<string, SchemaNode>;
  assets: Asset[];
  placeholder?: string;
  minHeight?: string;
  headerExtra?: ReactNode;
  // Makes this editor a target of the Assets tab's Insert.
  insertSlot?: InsertSlot;
}

// A genuinely controlled `value` — @uiw/react-codemirror treats a missing
// `value` as an empty string internally and re-asserts that emptiness whenever
// it creates its EditorView. There is no supported "uncontrolled" mode for
// this library. The editor tabs stay mounted while hidden (see
// report-editor-shell.tsx), so the view and its undo history live as long as
// the editor. The library's own typing-latch (~200ms) defers external
// updates while the user is actively typing, so this doesn't fight normal
// keystrokes or clobber in-progress snippet tab-stops.
export default function HandlebarsHtmlEditor({
  label,
  value,
  onChange,
  schemaMap,
  assets,
  placeholder,
  minHeight = "320px",
  headerExtra,
  insertSlot,
}: HandlebarsHtmlEditorProps) {
  const { t } = useLabels();
  // A ref captures the latest prop so the callback doesn't need it in deps.
  // This prevents CodeMirror's React.memo from failing due to a new onChange
  // function on every parent render.
  const onChangeRef = useRef(onChange);
  useEffect(() => {
    onChangeRef.current = onChange;
  });
  const handleChange = useCallback((next: string) => onChangeRef.current(next), []);

  const viewRef = useRef<EditorView | null>(null);
  const handleCreateEditor = useCallback(
    (view: EditorView) => {
      viewRef.current = view;
      insertSlot?.onCreateEditor(view);
    },
    [insertSlot],
  );

  // CodeMirror's own theme is independent of the surrounding Mantine
  // colorScheme — it defaults to a light editor chrome (white background,
  // dark text) regardless of the host app's scheme, unless told otherwise.
  const colorScheme = useComputedColorScheme("light", { getInitialValueInEffect: false });

  // Memoize extensions so CodeMirror's React.memo check passes.
  // Without this, a new array/extension instance on every render causes a full
  // CodeMirror re-initialization, which kills snippet tab-stop state.
  const extensions = useMemo(
    () => [
      // Auto-closing adds a second closing tag when the user types their own.
      html({ autoCloseTags: false }),
      handlebarsCompletions(schemaMap, assets),
      codeEditorTheme,
    ],
    [schemaMap, assets],
  );

  const basicSetup = useMemo(
    () => ({
      lineNumbers: true,
      foldGutter: false,
      bracketMatching: true,
      closeBrackets: false,
      indentOnInput: true,
      highlightActiveLine: true,
    }),
    [],
  );

  const codeEditor = usePart("codeEditor");

  // Kept with the text it was found in, so that any edit hides it.
  const [warning, setWarning] = useState<(MisplacedBlock & { doc: string }) | null>(null);
  const checkBlocks = useCallback((doc: string) => {
    const found = findMisplacedBlock(doc);
    setWarning(found && { ...found, doc });
  }, []);

  // Formats through the view: replacing `value` would lose the cursor.
  const handleFormat = useCallback(async () => {
    const view = viewRef.current;
    if (!view) return;
    const code = view.state.doc.toString();
    const cursorOffset = view.state.selection.main.head;
    for (const parser of ["html", "glimmer"] as const) {
      try {
        const result = await prettier.formatWithCursor(code, {
          parser,
          plugins: parser === "html" ? [htmlPlugin] : [glimmerPlugin],
          printWidth: 80,
          cursorOffset,
        });
        if (result.formatted === code) break;
        view.dispatch({
          changes: { from: 0, to: view.state.doc.length, insert: result.formatted },
          selection: {
            anchor: Math.max(0, Math.min(result.cursorOffset, result.formatted.length)),
          },
          userEvent: "input",
        });
        break;
      } catch {
        // fall through to next parser
      }
    }
    checkBlocks(view.state.doc.toString());
  }, [checkBlocks]);

  return (
    <div>
      <Group justify="space-between" mb="xs">
        <Text fw={600} size="sm">
          {label}
        </Text>
        <Group gap="xs">
          {headerExtra}
          <Button
            size="compact-xs"
            variant="subtle"
            onClick={handleFormat}
            leftSection={<IconCode size={14} />}
          >
            {t("editor.format")}
          </Button>
        </Group>
      </Group>
      {warning && warning.doc === value.replace(/\r\n?/g, "\n") && (
        <Alert
          mb="xs"
          color="yellow"
          icon={<IconAlertTriangle />}
          withCloseButton
          onClose={() => setWarning(null)}
        >
          {t("editor.formatBlockWarning", { line: warning.line, tag: warning.tag })}
        </Alert>
      )}
      <CodeMirror
        value={value}
        onChange={handleChange}
        onCreateEditor={handleCreateEditor}
        onFocus={insertSlot?.onFocus}
        extensions={extensions}
        theme={colorScheme}
        height="auto"
        minHeight={minHeight}
        placeholder={placeholder}
        basicSetup={basicSetup}
        className={codeEditor.className}
        style={codeEditor.style}
      />
    </div>
  );
}
