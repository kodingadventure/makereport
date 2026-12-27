import { Card, Stack, Switch, Text } from "@mantine/core";
import type { InsertSlots } from "../hooks/use-insert-target";
import { useLabels } from "../i18n/labels";
import type { Asset, SchemaNode } from "../types";
import HandlebarsHtmlEditor from "./handlebars-html-editor";
import MarginInput from "./margin-input";
import {
  defaultHeaderFooterMargin,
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
  assets: Asset[];
  insertSlots?: InsertSlots;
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
  // caption and the source of the toggle's seed value.
  pageMargin: string;
}

// Header/footer content already aligns with the page's left/right content
// edge by default — the page margin box Fagus renders it in is itself
// inset by the page margin, so no extra CSS is applied (see headerMarginCSS
// in internal/renderer/css.go). In a custom margin, left and right are
// distances from the physical page edge, so the page margin's own values line
// up with the body. Top and bottom are padding inside the page margin strip,
// whose height is fixed: 0 is flush against the page edge. This only makes
// sense with the current page margin visible alongside it, so MarginOverride
// is always given one via the pageMargin prop.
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
        // Turning this on doesn't change anything visually: the override
        // starts out reproducing the default. The page margin itself would
        // not, as its top and bottom would push the content into the body.
        onChange={(e) =>
          onChange(e.currentTarget.checked ? defaultHeaderFooterMargin(pageMargin) : "")
        }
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
  assets,
  insertSlots,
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
          assets={assets}
          placeholder={headerPlaceholder}
          minHeight="160px"
          insertSlot={insertSlots?.header}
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
          assets={assets}
          placeholder={footerPlaceholder}
          minHeight="160px"
          insertSlot={insertSlots?.footer}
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
