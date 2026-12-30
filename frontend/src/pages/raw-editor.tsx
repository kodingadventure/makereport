import { Stack, type ButtonProps } from "@mantine/core";
import type { MouseEventHandler, RefObject } from "react";
import BuiltInStylesSwitch from "../components/built-in-styles-switch";
import DesignerHeader from "../components/designer-header";
import PageSettings from "../components/page-settings";
import ReportEditorShell from "../components/report-editor-shell";
import ReportSettings from "../components/report-settings";
import SchemaFieldList from "../components/schema-field-list";
import { useEditorAssets } from "../hooks/use-assets";
import { useEditorPage } from "../hooks/use-editor-page";
import { useInsertTarget } from "../hooks/use-insert-target";
import { useSchemaMap } from "../hooks/use-schema-map";
import { useLabels } from "../i18n/labels";
import type { ReportConfig, Template } from "../types";
import { buildTabs, withLayoutPatch } from "./raw-editor-tabs";
import { useDiscardGuard, type LeaveGuard } from "./use-discard-guard";

type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface RawEditorProps {
  templateId: string;
  onBack: () => void;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  saveButton?: HostButton;
  defaultPanelsCollapsed?: boolean | { left?: boolean; right?: boolean };
  onSaved?: (template: Template) => void;
  leaveGuardRef?: RefObject<LeaveGuard | null>;
}

// The tabs that show the asset list, as cards or as {{asset}} suggestions.
const ASSET_TABS = ["code", "header-footer", "assets"];

function LayoutSettings({
  config,
  onChange,
}: {
  config: ReportConfig;
  onChange: (config: ReportConfig) => void;
}) {
  return (
    <Stack gap="sm">
      <PageSettings
        page={config.layout.page ?? {}}
        onChange={(page) => onChange(withLayoutPatch(config, { page }))}
      />
      <BuiltInStylesSwitch
        disabled={config.layout.disableBuiltInStyles}
        onChange={(v) => onChange(withLayoutPatch(config, { disableBuiltInStyles: v }))}
      />
    </Stack>
  );
}

export default function RawEditor({
  templateId,
  onBack,
  backButton,
  downloadPdfButton,
  saveButton,
  defaultPanelsCollapsed,
  onSaved,
  leaveGuardRef,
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
    sourceParams,
    sampleParams,
    config,
    setConfig,
    loading,
    saving,
    error,
    clearError,
    activeTab,
    handleTabChange,
    previewHtml,
    unresolvedFields,
    blockedUrls,
    previewFailed,
    rendering,
    renderError,
    clearRenderError,
    dirty,
    hasSaved,
    savedName,
    handleSave,
    handlePreview,
    handleGeneratePDF,
  } = useEditorPage(templateId, "code", onSaved);

  const { handleBack, discardDialog } = useDiscardGuard(dirty, savedName, onBack, leaveGuardRef);
  const { schemaMap, error: schemaError } = useSchemaMap(
    dataSourceType,
    sourceParams,
    discoverSchema,
  );

  const assetLibrary = useEditorAssets(activeTab, ASSET_TABS);

  const insertTarget = useInsertTarget(activeTab, handleTabChange);

  return (
    <>
      <ReportEditorShell
        defaultPanelsCollapsed={defaultPanelsCollapsed}
        loading={loading}
        error={error}
        renderError={renderError}
        onCloseError={() => {
          clearError();
          clearRenderError();
        }}
        header={
          <DesignerHeader
            title={t("editor.rawTitle", { name })}
            saving={saving}
            rendering={rendering}
            dirty={dirty}
            hasSaved={hasSaved}
            onBack={handleBack}
            backButton={backButton}
            downloadPdfButton={downloadPdfButton}
            saveButton={saveButton}
            onGeneratePDF={handleGeneratePDF}
            onSave={() => handleSave(() => (config.rawHTML?.trim() ? null : "html"))}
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
            dataSourceError={schemaError}
            sampleParams={sampleParams}
          />
        }
        fieldsPanel={<SchemaFieldList schemaMap={schemaMap} />}
        pageSettings={<LayoutSettings config={config} onChange={setConfig} />}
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
          previewFailed,
          insertSlots: insertTarget.slots,
          onInsertHtml: insertTarget.insert,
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
