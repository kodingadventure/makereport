import { html } from "@codemirror/lang-html";
import { Button, Group, Text, useComputedColorScheme } from "@mantine/core";
import { IconCode } from "@tabler/icons-react";
import CodeMirror from "@uiw/react-codemirror";
import prettier from "prettier/standalone";
import glimmerPlugin from "prettier/plugins/glimmer";
import htmlPlugin from "prettier/plugins/html";
import type { ReactNode } from "react";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useAssets } from "../hooks/use-assets";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";
import type { SchemaNode } from "../types";
import { codeEditorTheme } from "./code-editor-theme";
import { handlebarsCompletions } from "./handlebars-completions";

interface HandlebarsHtmlEditorProps {
  label: string;
  value: string;
  onChange: (_value: string) => void;
  schemaMap?: Record<string, SchemaNode>;
  placeholder?: string;
  minHeight?: string;
  headerExtra?: ReactNode;
}

// A genuinely controlled `value` — @uiw/react-codemirror treats a missing
// `value` as an empty string internally and re-asserts that emptiness every
// time it (re)creates its EditorView (initial mount, Mantine Tabs' Activity-
// driven remount on tab switch, etc). There is no supported "uncontrolled"
// mode for this library: `value` is the only way content survives a
// view recreation. The library's own typing-latch (~200ms) defers external
// updates while the user is actively typing, so this doesn't fight normal
// keystrokes or clobber in-progress snippet tab-stops.
export default function HandlebarsHtmlEditor({
  label,
  value,
  onChange,
  schemaMap,
  placeholder,
  minHeight = "320px",
  headerExtra,
}: HandlebarsHtmlEditorProps) {
  const { t } = useLabels();
  // Refs capture latest props so callbacks don't need them in deps.
  // This prevents CodeMirror's React.memo from failing due to a new onChange
  // function on every parent render.
  const onChangeRef = useRef(onChange);
  const valueRef = useRef(value);
  useEffect(() => {
    onChangeRef.current = onChange;
    valueRef.current = value;
  });
  const handleChange = useCallback((next: string) => onChangeRef.current(next), []);

  // CodeMirror's own theme is independent of the surrounding Mantine
  // colorScheme — it defaults to a light editor chrome (white background,
  // dark text) regardless of the host app's scheme, unless told otherwise.
  const colorScheme = useComputedColorScheme("light", { getInitialValueInEffect: false });

  // Own fetch rather than a prop — this editor backs both the RawHTML tab
  // and the Header/Footer tab, so pulling assets here covers {{asset "..."}}
  // completion in both without threading a prop through each parent.
  const { assets, listAssets } = useAssets();
  useEffect(() => {
    listAssets(0, 100).catch(() => {});
  }, [listAssets]);

  // Memoize extensions so CodeMirror's React.memo check passes.
  // Without this, a new array/extension instance on every render causes a full
  // CodeMirror re-initialization, which kills snippet tab-stop state.
  const extensions = useMemo(
    () => [html(), handlebarsCompletions(schemaMap, assets), codeEditorTheme],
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

  const handleFormat = useCallback(async () => {
    const code = valueRef.current;
    for (const parser of ["html", "glimmer"] as const) {
      try {
        const formatted = await prettier.format(code, {
          parser,
          plugins: parser === "html" ? [htmlPlugin] : [glimmerPlugin],
          printWidth: 80,
        });
        onChangeRef.current(formatted);
        return;
      } catch {
        // fall through to next parser
      }
    }
  }, []);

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
      <CodeMirror
        value={value}
        onChange={handleChange}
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
