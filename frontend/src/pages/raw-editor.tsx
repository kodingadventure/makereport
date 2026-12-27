import {
  IconCode,
  IconEye,
  IconLayoutNavbar,
  IconPhoto,
  IconTypography,
} from "@tabler/icons-react";
import { Stack, type ButtonProps } from "@mantine/core";
import type { MouseEventHandler } from "react";
import AssetsPanel from "../components/assets-panel";
import BuiltInStylesSwitch from "../components/built-in-styles-switch";
import DesignerHeader from "../components/designer-header";
import FontsPanel from "../components/fonts-panel";
import HeaderFooterEditor from "../components/header-footer-editor";
import PageSettings from "../components/page-settings";
import ReportEditorShell from "../components/report-editor-shell";
import ReportSettings from "../components/report-settings";
import PreviewPanel from "../components/preview-panel";
import SchemaFieldList from "../components/schema-field-list";
import TemplateEditor from "../components/template-editor";
import { useEditorAssets, type AssetLibrary } from "../hooks/use-assets";
import { useEditorPage } from "../hooks/use-editor-page";
import { useSchemaMap } from "../hooks/use-schema-map";
import { useLabels, type LabelsApi } from "../i18n/labels";
import { Asset, LayoutConfig, ReportConfig, SchemaNode, Template } from "../types";
import { useDiscardGuard } from "./use-discard-guard";

type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface RawEditorProps {
  templateId: string;
  onBack: () => void;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  saveButton?: HostButton;
  defaultPanelsCollapsed?: boolean | { left?: boolean; right?: boolean };
  onSaved?: (template: Template) => void;
}

// The tabs that show the asset list, as cards or as {{asset}} suggestions.
const ASSET_TABS = ["code", "header-footer", "assets"];

function withLayoutPatch(config: ReportConfig, patch: Partial<LayoutConfig>): ReportConfig {
  return { ...config, layout: { ...config.layout, ...patch } };
}

interface HeaderFooterPanelProps {
  config: ReportConfig;
  setConfig: (_config: ReportConfig) => void;
  schemaMap: Record<string, SchemaNode>;
  assets: Asset[];
}

function HeaderFooterPanel({ config, setConfig, schemaMap, assets }: HeaderFooterPanelProps) {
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
    />
  );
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
  onInsertHtml: (_snippet: string) => void;
  onRefreshPreview: () => void;
  rendering: boolean;
}

function buildTabs({
  t,
  config,
  setConfig,
  schemaMap,
  assetLibrary,
  activeTab,
  previewHtml,
  unresolvedFields,
  blockedUrls,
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
          unresolvedFields={unresolvedFields}
          blockedUrls={blockedUrls}
          onRefresh={onRefreshPreview}
          refreshing={rendering}
        />
      ),
    },
  ];
}

export default function RawEditor({
  templateId,
  onBack,
  backButton,
  downloadPdfButton,
  saveButton,
  defaultPanelsCollapsed,
  onSaved,
}: RawEditorProps) {
  const { t } = useLabels();
  const {
    sources,
    discoverSchema,
    name,
    setName,
    description,
    setDescription,
    slug,
    setSlug,
    slugError,
    dataSourceType,
    setDataSourceType,
    config,
    setConfig,
    loading,
    saving,
    error,
    setError,
    activeTab,
    handleTabChange,
    previewHtml,
    unresolvedFields,
    blockedUrls,
    rendering,
    renderError,
    dirty,
    savedName,
    handleSave,
    handlePreview,
    handleGeneratePDF,
  } = useEditorPage(templateId, "code", onSaved);

  const { handleBack, discardDialog } = useDiscardGuard(dirty, savedName, onBack);
  const schemaMap = useSchemaMap(dataSourceType, discoverSchema);

  const assetLibrary = useEditorAssets(activeTab, ASSET_TABS);

  // Appends to the controlled `rawHTML` string rather than inserting at the
  // cursor: the Assets tab has no handle on the HTML editor's view.
  const handleInsertHtml = (snippet: string) => {
    const current = config.rawHTML || "";
    setConfig({ ...config, rawHTML: current ? `${current}\n${snippet}` : snippet });
    handleTabChange("code");
  };

  return (
    <>
      <ReportEditorShell
        defaultPanelsCollapsed={defaultPanelsCollapsed}
        loading={loading}
        error={error}
        renderError={renderError}
        onCloseError={() => setError(null)}
        header={
          <DesignerHeader
            title={t("editor.rawTitle", { name })}
            saving={saving}
            rendering={rendering}
            onBack={handleBack}
            backButton={backButton}
            downloadPdfButton={downloadPdfButton}
            saveButton={saveButton}
            onGeneratePDF={handleGeneratePDF}
            onSave={() =>
              handleSave(() => (!config.rawHTML?.trim() ? t("editor.htmlRequired") : null))
            }
          />
        }
        reportSettings={
          <ReportSettings
            name={name}
            onNameChange={setName}
            description={description}
            onDescriptionChange={setDescription}
            slug={slug}
            onSlugChange={setSlug}
            slugError={slugError}
            selectedDataSource={dataSourceType}
            onDataSourceChange={setDataSourceType}
            sources={sources}
          />
        }
        fieldsPanel={<SchemaFieldList schemaMap={schemaMap} />}
        pageSettings={
          <Stack gap="sm">
            <PageSettings
              page={config.layout.page ?? {}}
              onChange={(page) => setConfig(withLayoutPatch(config, { page }))}
            />
            <BuiltInStylesSwitch
              disabled={config.layout.disableBuiltInStyles}
              onChange={(v) => setConfig(withLayoutPatch(config, { disableBuiltInStyles: v }))}
            />
          </Stack>
        }
        tabs={buildTabs({
          t,
          config,
          setConfig,
          schemaMap,
          assetLibrary,
          activeTab,
          previewHtml,
          unresolvedFields,
          blockedUrls,
          onInsertHtml: handleInsertHtml,
          onRefreshPreview: handlePreview,
          rendering,
        })}
        activeTab={activeTab}
        onTabChange={handleTabChange}
      />
      {discardDialog}
    </>
  );
}
