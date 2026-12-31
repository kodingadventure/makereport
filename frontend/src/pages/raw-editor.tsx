import { Stack, type ButtonProps } from "@mantine/core";
import { useState, type MouseEventHandler, type RefObject } from "react";
import BuiltInStylesSwitch from "../components/built-in-styles-switch";
import DataSettings from "../components/data-settings";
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

// Reads the fields of the data source, and picks what the editor's banner has to
// say about a render.
function useEditorData(page: ReturnType<typeof useEditorPage>) {
  const { dataSourceType, sourceParams, discoverSchema, previewError, pdfError } = page;
  const schema = useSchemaMap(dataSourceType, sourceParams, discoverSchema);
  // A preview that fails because the data cannot be read is explained under Data
  // Settings, so it gets no banner until the data is known to be readable.
  const unreadable = schema.pending || schema.error !== null;
  const refreshPreview = () => {
    if (schema.error) schema.reload();
    page.handlePreview();
  };
  return { schema, renderError: pdfError ?? (unreadable ? null : previewError), refreshPreview };
}

// Counts the Saves that wrong sample parameters have held back.
function useHeldSaves(sampleParamsValid: boolean) {
  const [heldSaves, setHeldSaves] = useState(0);
  const noteSave = () => {
    if (!sampleParamsValid) setHeldSaves((count) => count + 1);
  };
  return { heldSaves, noteSave };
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
  const page = useEditorPage(templateId, "code", onSaved);
  const {
    sources,
    name,
    setName,
    description,
    setDescription,
    slug,
    setSlug,
    slugError,
    dataSourceType,
    setDataSourceType,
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
    clearRenderError,
    dirty,
    hasSaved,
    savedName,
    handleSave,
    handleGeneratePDF,
  } = page;

  const { handleBack, discardDialog } = useDiscardGuard(dirty, savedName, onBack, leaveGuardRef);
  const { schema, renderError, refreshPreview } = useEditorData(page);
  const { schemaMap } = schema;
  const { heldSaves, noteSave } = useHeldSaves(sampleParams.valid);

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
            onSave={() => {
              noteSave();
              handleSave(() => (config.rawHTML?.trim() ? null : "html"));
            }}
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
          />
        }
        dataSettings={
          <DataSettings
            selectedDataSource={dataSourceType}
            onDataSourceChange={setDataSourceType}
            sources={sources}
            error={schema.error}
            errorDetail={schema.errorDetail}
            hasSampleParams={config.sampleParams !== undefined}
            sampleParams={sampleParams}
          />
        }
        dataError={schema.error}
        heldSaves={heldSaves}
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
          dataFailed: schema.error !== null,
          dataPending: schema.pending,
          insertSlots: insertTarget.slots,
          onInsertHtml: insertTarget.insert,
          onRefreshPreview: refreshPreview,
          rendering,
        })}
        activeTab={activeTab}
        onTabChange={handleTabChange}
      />
      {discardDialog}
    </>
  );
}
