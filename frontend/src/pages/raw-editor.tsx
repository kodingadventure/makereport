import {
  IconCode,
  IconEye,
  IconLayoutNavbar,
  IconPhoto,
  IconTypography,
} from "@tabler/icons-react";
import type { ButtonProps } from "@mantine/core";
import { useEffect, useState, type MouseEventHandler } from "react";
import AssetsPanel from "../components/assets-panel";
import DesignerHeader from "../components/designer-header";
import FontsPanel from "../components/fonts-panel";
import { buildSchemaMap } from "../components/schema-utils";
import HeaderFooterEditor from "../components/header-footer-editor";
import PageSettings from "../components/page-settings";
import ReportEditorShell from "../components/report-editor-shell";
import ReportSettings from "../components/report-settings";
import PreviewPanel from "../components/preview-panel";
import SchemaFieldList from "../components/schema-field-list";
import TemplateEditor from "../components/template-editor";
import { useEditorPage } from "../hooks/use-editor-page";
import { useLabels, type LabelsApi } from "../i18n/labels";
import { LayoutConfig, ReportConfig, SchemaNode, Template } from "../types";

type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface RawEditorProps {
  templateId: string;
  onBack: () => void;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  defaultPanelsCollapsed?: boolean | { left?: boolean; right?: boolean };
  onSaved?: (template: Template) => void;
}

function withLayoutPatch(config: ReportConfig, patch: Partial<LayoutConfig>): ReportConfig {
  return { ...config, layout: { ...config.layout, ...patch } };
}

interface HeaderFooterPanelProps {
  config: ReportConfig;
  setConfig: (_config: ReportConfig) => void;
  schemaMap: Record<string, SchemaNode>;
}

function HeaderFooterPanel({ config, setConfig, schemaMap }: HeaderFooterPanelProps) {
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
    />
  );
}

interface BuildTabsArgs {
  t: LabelsApi["t"];
  config: ReportConfig;
  setConfig: (_config: ReportConfig) => void;
  schemaMap: Record<string, SchemaNode>;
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
        />
      ),
    },
    {
      value: "header-footer",
      label: t("editor.tabHeaderFooter"),
      icon: <IconLayoutNavbar size={18} />,
      panel: <HeaderFooterPanel config={config} setConfig={setConfig} schemaMap={schemaMap} />,
    },
    {
      value: "assets",
      label: t("editor.tabAssets"),
      icon: <IconPhoto size={18} />,
      panel: <AssetsPanel onInsert={onInsertHtml} />,
    },
    {
      value: "fonts",
      label: t("editor.tabFonts"),
      icon: <IconTypography size={18} />,
      panel: <FontsPanel />,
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

const EMPTY_SCHEMA_MAP: Record<string, SchemaNode> = {};

export default function RawEditor({
  templateId,
  onBack,
  backButton,
  downloadPdfButton,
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
    handleSave,
    handlePreview,
    handleGeneratePDF,
  } = useEditorPage(templateId, "code", onSaved);

  const [discoveredSchemaMap, setSchemaMap] =
    useState<Record<string, SchemaNode>>(EMPTY_SCHEMA_MAP);
  const schemaMap = dataSourceType ? discoveredSchemaMap : EMPTY_SCHEMA_MAP;

  // Appends rather than inserting at the live cursor position: Mantine Tabs'
  // Activity-driven hide/show tears down and recreates the CodeMirror view
  // (see handlebars-html-editor.tsx), so a captured view/cursor ref would be
  // stale by the time this fires from the Assets tab. Appending to the
  // controlled `rawHTML` string works regardless of which tab is mounted.
  const handleInsertHtml = (snippet: string) => {
    const current = config.rawHTML || "";
    setConfig({ ...config, rawHTML: current ? `${current}\n${snippet}` : snippet });
    handleTabChange("code");
  };

  useEffect(() => {
    if (!dataSourceType) return;
    discoverSchema(dataSourceType)
      .then((tree) => setSchemaMap(buildSchemaMap(tree)))
      .catch(() => {});
  }, [dataSourceType, discoverSchema]);

  return (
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
          onBack={onBack}
          backButton={backButton}
          downloadPdfButton={downloadPdfButton}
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
        <PageSettings
          page={config.layout.page ?? {}}
          onChange={(page) => setConfig(withLayoutPatch(config, { page }))}
        />
      }
      tabs={buildTabs({
        t,
        config,
        setConfig,
        schemaMap,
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
  );
}
