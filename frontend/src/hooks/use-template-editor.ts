import {
  useCallback,
  useEffect,
  useMemo,
  useState,
  type Dispatch,
  type SetStateAction,
} from "react";
import { useEditorPreview } from "./use-editor-preview";
import { useTemplates } from "./use-reports";
import { useStableT, type LabelsApi } from "../i18n/labels";
import {
  DataSourceConfig,
  DeclaredParams,
  ReportConfig,
  Template,
  UpdateTemplateRequest,
  emptyConfig,
} from "../types";
import { apiErrorMessage, slugConflictMessage } from "../utils/api-errors";
import { useSampleParams } from "./use-sample-params";
import { useSavedSnapshot } from "./use-saved-snapshot";

const NO_PARAMS: Record<string, unknown> = {};

interface UseTemplateEditorOptions {
  templateId: string;
  defaultTab: string;
  declaredParams?: DeclaredParams;
  onSaved?: (template: Template) => void;
}

// Sets the sample parameters. None at all is stored as absent, so that it
// compares equal to a template saved without the field.
export function withSampleParams(
  config: ReportConfig,
  sampleParams: ReportConfig["sampleParams"],
): ReportConfig {
  const filled = sampleParams && Object.keys(sampleParams).length > 0;
  return { ...config, sampleParams: filled ? sampleParams : undefined };
}

// Merges a loaded template's config over the defaults. Every saved layout
// field is kept as-is; only `page` gets a default, since an older template
// may have been saved without one.
export function mergeTemplateConfig(template: Template): ReportConfig {
  const merged: ReportConfig = {
    ...emptyConfig(),
    ...template.config,
    layout: {
      ...template.config.layout,
      page: template.config.layout?.page ?? {
        size: "A4",
        orientation: "portrait",
        margin: "20mm 15mm",
      },
    },
  };
  return withSampleParams(merged, template.config.sampleParams);
}

type StoredSource = DataSourceConfig & Pick<ReportConfig, "sampleParams">;

// The required field a refused Save asked for.
type MissingField = "name" | "html" | "sampleParams";

const MISSING_FIELD_LABELS = {
  name: "wizard.nameRequired",
  html: "editor.htmlRequired",
  sampleParams: "editor.sampleParamsInvalid",
} as const;

// The editor's error message. A load or save failure stays until it is closed
// or the next Save; a field message also goes, for good, once its field is
// filled or fixed.
function useEditorError(name: string, config: ReportConfig, sampleParamsValid: boolean) {
  const t = useStableT();
  const [failure, setFailure] = useState<string | null>(null);
  const [missing, setMissing] = useState<MissingField | null>(null);
  const filled = {
    name: name.trim(),
    html: config.rawHTML?.trim(),
    sampleParams: sampleParamsValid,
  };
  if (missing && filled[missing]) setMissing(null);
  const clearError = useCallback(() => {
    setFailure(null);
    setMissing(null);
  }, []);
  const showSaveError = useCallback((result: SaveResult) => {
    if (result.error) setFailure(result.error);
    if (result.missing) setMissing(result.missing);
  }, []);
  const error = failure ?? (missing && t(MISSING_FIELD_LABELS[missing]));
  return { error, setFailure, showSaveError, clearError };
}

interface SaveResult {
  template?: Template;
  slugError?: string;
  error?: string;
  missing?: MissingField;
}

async function executeSave(
  params: {
    name: string;
    description: string;
    slug: string;
    dataSource: DataSourceConfig | null;
    config: ReportConfig;
    templateId: string;
  },
  updateTemplate: (id: string, data: UpdateTemplateRequest) => Promise<Template>,
  t: LabelsApi["t"],
  beforeSave?: () => MissingField | null,
): Promise<SaveResult> {
  const missing = params.name.trim() ? beforeSave?.() : "name";
  if (missing) {
    return { missing };
  }
  try {
    const template = await updateTemplate(params.templateId, {
      name: params.name,
      description: params.description,
      slug: params.slug,
      dataSource: params.dataSource ?? { type: "", staticParams: {} },
      config: params.config,
    });
    return { template };
  } catch (err) {
    const conflict = slugConflictMessage(err, t);
    if (conflict) {
      return { slugError: conflict };
    }
    return { error: apiErrorMessage(err, t, "errors.saveTemplate") };
  }
}

// The selected data source and the params that go with it. The editor cannot
// edit static params, so the data source as last loaded or saved keeps them,
// and its sample params, for when the same type is selected again.
function useDataSourceSelection(
  config: ReportConfig,
  setConfig: Dispatch<SetStateAction<ReportConfig>>,
  resetSampleDraft: (params: ReportConfig["sampleParams"], source: string | null) => void,
) {
  const [type, setType] = useState<string | null>(null);
  const [stored, setStored] = useState<StoredSource | null>(null);
  // What Save sends: static params only, never the sample params.
  const dataSource = useMemo<DataSourceConfig | null>(() => {
    if (!type) return null;
    const staticParams = stored?.type === type ? stored.staticParams : null;
    return { type, staticParams: staticParams ?? {} };
  }, [type, stored]);
  // What the designer fetches with: a sample param wins over a static one.
  const effectiveSource = useMemo<DataSourceConfig | null>(
    () =>
      dataSource && {
        type: dataSource.type,
        staticParams: { ...dataSource.staticParams, ...config.sampleParams },
      },
    [dataSource, config.sampleParams],
  );

  const selectType = useCallback(
    (next: string | null) => {
      if (next === type) return;
      setType(next);
      const sampleParams = stored?.type === next ? stored?.sampleParams : undefined;
      setConfig((current) => withSampleParams(current, sampleParams));
      resetSampleDraft(sampleParams, next);
    },
    [type, stored, setConfig, resetSampleDraft],
  );
  const load = useCallback(
    (source: DataSourceConfig, sampleParams: StoredSource["sampleParams"]) => {
      setType(source.type || null);
      setStored({ ...source, sampleParams });
    },
    [],
  );

  return { type, selectType, dataSource, effectiveSource, load, setStored };
}

export function useTemplateEditor({
  templateId,
  defaultTab,
  declaredParams,
  onSaved,
}: UseTemplateEditorOptions) {
  const t = useStableT();
  const { getTemplate, updateTemplate } = useTemplates();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [slug, setSlug] = useState("");
  const [slugError, setSlugError] = useState<string | null>(null);
  const [hasSaved, setHasSaved] = useState(false);
  const [config, setConfig] = useState<ReportConfig>(emptyConfig());
  const sampleParams = useSampleParams(
    (params) => setConfig((current) => withSampleParams(current, params)),
    declaredParams,
  );
  const resetSampleDraft = sampleParams.reset;
  const {
    type: dataSourceType,
    selectType: setDataSourceType,
    dataSource,
    effectiveSource,
    load: loadDataSource,
    setStored: setStoredSource,
  } = useDataSourceSelection(config, setConfig, resetSampleDraft);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const { error, setFailure, showSaveError, clearError } = useEditorError(
    name,
    config,
    sampleParams.valid,
  );

  const { dirty, savedName, markSaved } = useSavedSnapshot({
    name,
    description,
    slug,
    dataSourceType,
    config,
  });

  const applyLoadedTemplate = useCallback(
    (template: Template) => {
      // Snapshot the exact values that go into state, so an untouched editor
      // always compares equal to it.
      const loadedType = template.dataSource.type || null;
      const loadedConfig = mergeTemplateConfig(template);
      setName(template.name);
      setDescription(template.description);
      setSlug(template.slug);
      loadDataSource(template.dataSource, loadedConfig.sampleParams);
      setHasSaved(false);
      setConfig(loadedConfig);
      resetSampleDraft(loadedConfig.sampleParams, loadedType);
      markSaved({
        name: template.name,
        description: template.description,
        slug: template.slug,
        dataSourceType: loadedType,
        config: loadedConfig,
      });
    },
    [markSaved, loadDataSource, resetSampleDraft],
  );

  useEffect(() => {
    const load = async () => {
      try {
        setLoading(true);
        applyLoadedTemplate(await getTemplate(templateId));
      } catch (err) {
        setFailure(apiErrorMessage(err, t, "errors.loadTemplate"));
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [templateId, getTemplate, applyLoadedTemplate, setFailure, t]);

  const handleSave = useCallback(
    async (beforeSave?: () => MissingField | null) => {
      setSaving(true);
      clearError();
      setSlugError(null);
      const result = await executeSave(
        { name, description, slug, dataSource, config, templateId },
        updateTemplate,
        t,
        () => beforeSave?.() ?? (sampleParams.check() ? null : "sampleParams"),
      );
      if (result.template) {
        // Snapshot what was sent, not the latest state: edits typed while the
        // request was in flight still count as unsaved.
        markSaved({ name, description, slug, dataSourceType, config });
        setStoredSource(dataSource && { ...dataSource, sampleParams: config.sampleParams });
        setHasSaved(true);
        onSaved?.(result.template);
      }
      if (result.slugError) setSlugError(result.slugError);
      showSaveError(result);
      setSaving(false);
    },
    [
      name,
      description,
      slug,
      dataSource,
      dataSourceType,
      config,
      sampleParams,
      templateId,
      updateTemplate,
      markSaved,
      setStoredSource,
      onSaved,
      clearError,
      showSaveError,
      t,
    ],
  );

  const previewApi = useEditorPreview({
    defaultTab,
    name,
    config,
    dataSource: effectiveSource,
  });

  return {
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
    setSaving,
    error,
    clearError,
    dataSource,
    sourceParams: effectiveSource?.staticParams ?? NO_PARAMS,
    sampleParams,
    // A wrong draft is not in `config` yet, but leaving would still lose it.
    dirty: dirty || !sampleParams.valid,
    hasSaved,
    savedName,
    handleSave,
    ...previewApi,
  };
}
