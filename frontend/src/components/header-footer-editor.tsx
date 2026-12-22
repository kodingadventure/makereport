import { Card, Stack, Switch, Text } from "@mantine/core";
import { useLabels } from "../i18n/labels";
import type { SchemaNode } from "../types";
import HandlebarsHtmlEditor from "./handlebars-html-editor";
import MarginInput from "./margin-input";
import {
  expressMarginInUnitOf,
  parseMarginShorthand,
  serializeMargin,
  shouldWarnAboutVerticalOverflow,
} from "./margin-utils";

interface HeaderFooterEditorProps {
  headerHtml: string;
  onHeaderHtmlChange: (_value: string) => void;
  footerHtml: string;
  onFooterHtmlChange: (_value: string) => void;
  headerMargin?: string;
  onHeaderMarginChange: (_value: string) => void;
  footerMargin?: string;
  onFooterMarginChange: (_value: string) => void;
  // The page's current margin (LayoutConfig.page.margin), shown as a
  // reference next to the override controls below — see MarginOverride's
  // doc comment for why the two are tied together.
  pageMargin?: string;
  schemaMap?: Record<string, SchemaNode>;
}

const headerPlaceholder = `<div>{{title}}</div>`;

const footerPlaceholder = `<div>Page {{#page}} of {{#totalPages}}</div>`;

// Must match internal/renderer/css.go's pageCSS fallback (pageMargin :=
// "20mm 15mm") — shown when the page margin hasn't been set yet, so the
// reference caption below still reflects the value that's actually in
// effect.
const DEFAULT_PAGE_MARGIN = "20mm 15mm";

interface MarginOverrideProps {
  kind: "header" | "footer";
  // Which page margin strip the content lives in: a header sits in the top
  // margin, a footer in the bottom one.
  edge: "top" | "bottom";
  margin?: string;
  onChange: (_value: string) => void;
  // Normalized (unit/shorthand-consistent) current page margin — always a
  // concrete value, never empty, so it can double as both the reference
  // caption and the toggle's seed value.
  pageMargin: string;
}

// Header/footer content already aligns with the page's left/right content
// edge by default — the page margin box WeasyPrint renders it in is itself
// inset by the page margin, so no extra CSS is applied (see headerMarginCSS
// in internal/renderer/css.go). A custom left/right/top/bottom margin is an
// absolute distance from the physical page edge, not extra spacing on top of
// that default alignment — "0" means flush against the page edge with no
// margin at all, a value equal to the page margin reproduces the default,
// and values above the page margin push further in than the default. This
// only makes sense with the current page margin visible alongside it, so
// MarginOverride is always given one via the pageMargin prop.
function MarginOverride({ kind, edge, margin, onChange, pageMargin }: MarginOverrideProps) {
  const { t } = useLabels();
  const custom = !!margin;
  // Shown in the unit picked for the override, so both numbers compare directly.
  const shownPageMargin = custom ? expressMarginInUnitOf(pageMargin, margin) : pageMargin;
  const warnOverflow = shouldWarnAboutVerticalOverflow(margin, pageMargin, edge);

  return (
    <Stack gap={4}>
      <Switch
        label={t(kind === "header" ? "editor.headerMarginSwitch" : "editor.footerMarginSwitch")}
        checked={custom}
        // Seeding with the current page margin (not e.g. "0 0") means
        // turning this on doesn't change anything visually — the override
        // starts out reproducing the default, and the user adjusts from
        // there instead of the header/footer jumping to the page edge.
        onChange={(e) => onChange(e.currentTarget.checked ? pageMargin : "")}
      />
      <Text size="xs" c="dimmed">
        {t("editor.marginHint", { pageMargin: shownPageMargin })}
      </Text>
      {custom && (
        <MarginInput
          label={t(kind === "header" ? "editor.headerMarginLabel" : "editor.footerMarginLabel")}
          value={margin || ""}
          onChange={onChange}
        />
      )}
      {warnOverflow && (
        <Text size="xs" c="orange">
          {t(kind === "header" ? "editor.headerOverflowWarning" : "editor.footerOverflowWarning")}
        </Text>
      )}
    </Stack>
  );
}

export default function HeaderFooterEditor({
  headerHtml,
  onHeaderHtmlChange,
  footerHtml,
  onFooterHtmlChange,
  headerMargin,
  onHeaderMarginChange,
  footerMargin,
  onFooterMarginChange,
  pageMargin,
  schemaMap,
}: HeaderFooterEditorProps) {
  const { t } = useLabels();
  const normalizedPageMargin = serializeMargin(
    parseMarginShorthand(pageMargin || DEFAULT_PAGE_MARGIN),
  );

  return (
    <Card withBorder p="md">
      <Stack gap="md">
        <HandlebarsHtmlEditor
          label={t("editor.headerTemplateLabel")}
          value={headerHtml}
          onChange={onHeaderHtmlChange}
          schemaMap={schemaMap}
          placeholder={headerPlaceholder}
          minHeight="160px"
        />
        <MarginOverride
          kind="header"
          edge="top"
          margin={headerMargin}
          onChange={onHeaderMarginChange}
          pageMargin={normalizedPageMargin}
        />
        <HandlebarsHtmlEditor
          label={t("editor.footerTemplateLabel")}
          value={footerHtml}
          onChange={onFooterHtmlChange}
          schemaMap={schemaMap}
          placeholder={footerPlaceholder}
          minHeight="160px"
        />
        <MarginOverride
          kind="footer"
          edge="bottom"
          margin={footerMargin}
          onChange={onFooterMarginChange}
          pageMargin={normalizedPageMargin}
        />
      </Stack>
    </Card>
  );
}
