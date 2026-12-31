import {
  IconCode,
  IconEye,
  IconLayoutNavbar,
  IconPhoto,
  IconTypography,
} from "@tabler/icons-react";
import AssetsPanel from "../components/assets-panel";
import FontsPanel from "../components/fonts-panel";
import HeaderFooterEditor from "../components/header-footer-editor";
import PreviewPanel from "../components/preview-panel";
import TemplateEditor from "../components/template-editor";
import type { AssetLibrary } from "../hooks/use-assets";
import type { InsertSlots } from "../hooks/use-insert-target";
import type { LabelsApi } from "../i18n/labels";
import type { Asset, LayoutConfig, ReportConfig, SchemaNode } from "../types";

export function withLayoutPatch(config: ReportConfig, patch: Partial<LayoutConfig>): ReportConfig {
  return { ...config, layout: { ...config.layout, ...patch } };
}

interface HeaderFooterPanelProps {
  config: ReportConfig;
  setConfig: (_config: ReportConfig) => void;
  schemaMap: Record<string, SchemaNode>;
  assets: Asset[];
  insertSlots: InsertSlots;
}

function HeaderFooterPanel({
  config,
  setConfig,
  schemaMap,
  assets,
  insertSlots,
}: HeaderFooterPanelProps) {
  return (
    <HeaderFooterEditor
      headerHtml={config.rawHeaderHTML || ""}
      onHeaderHtmlChange={(rawHeaderHTML) => setConfig({ ...config, rawHeaderHTML })}
      footerHtml={config.rawFooterHTML || ""}
      onFooterHtmlChange={(rawFooterHTML) => setConfig({ ...config, rawFooterHTML })}
      headerMargin={config.layout.headerMargin}
      onHeaderMarginChange={(headerMargin) => setConfig(withLayoutPatch(config, { headerMargin }))}
      footerMargin={config.layout.footerMargin}
      onFooterMarginChange={(footerMargin) => setConfig(withLayoutPatch(config, { footerMargin }))}
      pageMargin={config.layout.page?.margin}
      schemaMap={schemaMap}
      assets={assets}
      insertSlots={insertSlots}
    />
  );
}

// The page number helpers, as blocks: "{{#page}}" and "{{#totalPages}}".
const PAGE_NUMBER_TAG = /\{\{~?#\s*(page|totalPages)\b/;

// What the preview has to explain about the template itself.
function previewNotes({ rawHTML, rawHeaderHTML, rawFooterHTML }: ReportConfig) {
  const parts = [rawHTML, rawHeaderHTML, rawFooterHTML].map((part) => part ?? "");
  return {
    emptyTemplate: parts.every((part) => !part.trim()),
    hasPageNumbers: parts.some((part) => PAGE_NUMBER_TAG.test(part)),
  };
}

interface BuildTabsArgs {
  t: LabelsApi["t"];
  config: ReportConfig;
  setConfig: (_config: ReportConfig) => void;
  schemaMap: Record<string, SchemaNode>;
  assetLibrary: AssetLibrary;
  activeTab: string | null;
  previewHtml: string | null;
  unresolvedFields: string[];
  blockedUrls: string[];
  previewFailed: boolean;
  dataFailed: boolean;
  dataPending: boolean;
  insertSlots: InsertSlots;
  onInsertHtml: (_snippet: string) => void;
  onRefreshPreview: () => void;
  rendering: boolean;
}

export function buildTabs({
  t,
  config,
  setConfig,
  schemaMap,
  assetLibrary,
  activeTab,
  previewHtml,
  unresolvedFields,
  blockedUrls,
  previewFailed,
  dataFailed,
  dataPending,
  insertSlots,
  onInsertHtml,
  onRefreshPreview,
  rendering,
}: BuildTabsArgs) {
  return [
    {
      value: "code",
      label: t("editor.tabHtmlTemplate"),
      icon: <IconCode size={18} />,
      panel: (
        <TemplateEditor
          htmlContent={config.rawHTML || ""}
          onHtmlContentChange={(rawHTML) => setConfig({ ...config, rawHTML })}
          cssStyles={config.rawCSS || ""}
          onCssStylesChange={(rawCSS) => setConfig({ ...config, rawCSS })}
          schemaMap={schemaMap}
          assets={assetLibrary.assets}
          active={activeTab === "code"}
          insertSlot={insertSlots.html}
        />
      ),
    },
    {
      value: "header-footer",
      label: t("editor.tabHeaderFooter"),
      icon: <IconLayoutNavbar size={18} />,
      panel: (
        <HeaderFooterPanel
          config={config}
          setConfig={setConfig}
          schemaMap={schemaMap}
          assets={assetLibrary.assets}
          insertSlots={insertSlots}
        />
      ),
    },
    {
      value: "assets",
      label: t("editor.tabAssets"),
      icon: <IconPhoto size={18} />,
      panel: <AssetsPanel library={assetLibrary} onInsert={onInsertHtml} />,
    },
    {
      value: "fonts",
      label: t("editor.tabFonts"),
      icon: <IconTypography size={18} />,
      panel: <FontsPanel active={activeTab === "fonts"} />,
    },
    {
      value: "preview",
      label: t("editor.tabPreview"),
      icon: <IconEye size={18} />,
      panel: (
        <PreviewPanel
          previewHtml={previewHtml}
          page={config.layout.page}
          css={config.rawCSS}
          unresolvedFields={unresolvedFields}
          blockedUrls={blockedUrls}
          failed={previewFailed}
          dataFailed={dataFailed}
          dataPending={dataPending}
          {...previewNotes(config)}
          onRefresh={onRefreshPreview}
          refreshing={rendering}
        />
      ),
    },
  ];
}
