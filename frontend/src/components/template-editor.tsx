import { autocompletion } from "@codemirror/autocomplete";
import { css, cssLanguage } from "@codemirror/lang-css";
import { Button, Card, Group, Stack, Text, useComputedColorScheme } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { IconCode, IconHelp } from "@tabler/icons-react";
import CodeMirror from "@uiw/react-codemirror";
import prettier from "prettier/standalone";
import cssPlugin from "prettier/plugins/postcss";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useFonts } from "../hooks/use-fonts";
import type { InsertSlot } from "../hooks/use-insert-target";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";
import type { Asset, SchemaNode } from "../types";
import { codeEditorTheme } from "./code-editor-theme";
import CssEditorHelpModal from "./css-editor-help-modal";
import { fontFamilyCompletions } from "./css-font-completions";
import HandlebarsHtmlEditor from "./handlebars-html-editor";
import TemplateEditorHelpModal from "./template-editor-help-modal";

interface TemplateEditorProps {
  htmlContent: string;
  onHtmlContentChange: (_value: string) => void;
  cssStyles: string;
  onCssStylesChange: (_value: string) => void;
  schemaMap?: Record<string, SchemaNode>;
  assets: Asset[];
  // Whether this editor's tab is the one shown.
  active: boolean;
  // Set on the HTML template only: images are never inserted into CSS.
  insertSlot?: InsertSlot;
}

const htmlPlaceholder = `<table>
  {{#each rows}}
    <tr>
      <td>{{this.id}}</td>
      <td>{{this.name}}</td>
    </tr>
  {{/each}}
</table>`;

const cssPlaceholder = `table { border-collapse: collapse; }
td { border: 1px solid #ddd; padding: 8px; }`;

// Module-level so CodeMirror sees the same object on every render.
const cssBasicSetup = {
  lineNumbers: true,
  foldGutter: false,
  bracketMatching: true,
  closeBrackets: true,
  indentOnInput: true,
  highlightActiveLine: true,
  // @uiw/react-codemirror's implicit basicSetup bundle otherwise adds its own
  // unconfigured autocompletion() alongside the explicit one in cssExtensions;
  // two competing instances is still wrong even though neither uses `override`
  // anymore.
  autocompletion: false,
};

export default function TemplateEditor({
  htmlContent,
  onHtmlContentChange,
  cssStyles,
  onCssStylesChange,
  schemaMap,
  assets,
  active,
  insertSlot,
}: TemplateEditorProps) {
  const { t } = useLabels();
  // Ref-based callback so onChange prop is a stable reference (empty deps).
  // This prevents CodeMirror's React.memo from failing due to a new onChange
  // function on every parent render.
  const onCssChangeRef = useRef(onCssStylesChange);
  const cssValueRef = useRef(cssStyles);
  useEffect(() => {
    onCssChangeRef.current = onCssStylesChange;
    cssValueRef.current = cssStyles;
  });
  const handleCssChange = useCallback((value: string) => onCssChangeRef.current(value), []);

  const handleCssFormat = useCallback(async () => {
    try {
      const formatted = await prettier.format(cssValueRef.current, {
        parser: "css",
        plugins: [cssPlugin],
        printWidth: 80,
      });
      onCssChangeRef.current(formatted);
    } catch {
      // css formatting failed, keep original
    }
  }, []);

  // See handlebars-html-editor.tsx — CodeMirror's own theme doesn't follow
  // Mantine's colorScheme on its own.
  const colorScheme = useComputedColorScheme("light", { getInitialValueInEffect: false });

  const codeEditor = usePart("codeEditor");

  const { fonts, listFonts } = useFonts();

  // Reloaded on every visit: the Fonts tab can rescan while this one is hidden.
  useEffect(() => {
    if (active) listFonts().catch(() => {});
  }, [active, listFonts]);

  const cssExtensions = useMemo(
    () => [
      css(),
      // Registered via language data (not `autocompletion({ override })`,
      // which discards @codemirror/lang-css's own keyword/value completion
      // source entirely rather than adding to it) so plain CSS completion
      // keeps working alongside the font-family-scoped source.
      cssLanguage.data.of({ autocomplete: fontFamilyCompletions(fonts) }),
      autocompletion(),
      codeEditorTheme,
    ],
    [fonts],
  );

  const [helpOpened, { open: openHelp, close: closeHelp }] = useDisclosure(false);
  const [cssHelpOpened, { open: openCssHelp, close: closeCssHelp }] = useDisclosure(false);

  return (
    <Card withBorder p="md">
      <Stack gap="md">
        <HandlebarsHtmlEditor
          label={t("editor.htmlTemplateLabel")}
          value={htmlContent}
          onChange={onHtmlContentChange}
          schemaMap={schemaMap}
          assets={assets}
          placeholder={htmlPlaceholder}
          minHeight="320px"
          insertSlot={insertSlot}
          headerExtra={
            <Button
              size="compact-xs"
              variant="subtle"
              onClick={openHelp}
              leftSection={<IconHelp size={14} />}
            >
              {t("editor.help")}
            </Button>
          }
        />

        <div>
          <Group justify="space-between" mb="xs">
            <Text fw={600} size="sm">
              {t("editor.cssStylesLabel")}
            </Text>
            <Group gap="xs">
              <Button
                size="compact-xs"
                variant="subtle"
                onClick={openCssHelp}
                leftSection={<IconHelp size={14} />}
              >
                {t("editor.help")}
              </Button>
              <Button
                size="compact-xs"
                variant="subtle"
                onClick={handleCssFormat}
                leftSection={<IconCode size={14} />}
              >
                {t("editor.format")}
              </Button>
            </Group>
          </Group>
          <CodeMirror
            value={cssStyles}
            onChange={handleCssChange}
            extensions={cssExtensions}
            theme={colorScheme}
            height="auto"
            minHeight="180px"
            placeholder={cssPlaceholder}
            basicSetup={cssBasicSetup}
            className={codeEditor.className}
            style={codeEditor.style}
          />
        </div>
      </Stack>

      <TemplateEditorHelpModal opened={helpOpened} onClose={closeHelp} />
      <CssEditorHelpModal opened={cssHelpOpened} onClose={closeCssHelp} />
    </Card>
  );
}
