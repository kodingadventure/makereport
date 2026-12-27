import { useCallback, useEffect, useMemo, useState } from "react";
import { useEditorPreview } from "./use-editor-preview";
import { useTemplates } from "./use-reports";
import { useStableT, type LabelsApi } from "../i18n/labels";
import {
  DataSourceConfig,
  ReportConfig,
  Template,
  UpdateTemplateRequest,
  emptyConfig,
} from "../types";
import { apiErrorMessage, slugConflictMessage } from "../utils/api-errors";
import { useSavedSnapshot } from "./use-saved-snapshot";

interface UseTemplateEditorOptions {
  templateId: string;
  defaultTab: string;
  onSaved?: (template: Template) => void;
}

// Merges a loaded template's config over the defaults. Every saved layout
// field is kept as-is; only `page` gets a default, since an older template
// may have been saved without one.
export function mergeTemplateConfig(template: Template): ReportConfig {
  return {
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
}

interface SaveResult {
  template?: Template;
  slugError?: string;
  error?: string;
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
  beforeSave?: () => string | null,
): Promise<SaveResult> {
  if (!params.name.trim()) {
    return { error: t("wizard.nameRequired") };
  }
  if (beforeSave) {
    const validationError = beforeSave();
    if (validationError) {
      return { error: validationError };
    }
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

// The editor cannot edit static params, so the data source as last loaded or
// saved keeps them for as long as the same type is selected.
function useStoredDataSource(type: string | null) {
  const [storedSource, setStoredSource] = useState<DataSourceConfig | null>(null);
  const dataSource = useMemo<DataSourceConfig | null>(() => {
    if (!type) return null;
    const stored = storedSource?.type === type ? storedSource.staticParams : null;
    return { type, staticParams: stored ?? {} };
  }, [type, storedSource]);
  return { dataSource, setStoredSource };
}

export function useTemplateEditor({ templateId, defaultTab, onSaved }: UseTemplateEditorOptions) {
  const t = useStableT();
  const { getTemplate, updateTemplate } = useTemplates();
  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [slug, setSlug] = useState("");
  const [slugError, setSlugError] = useState<string | null>(null);
  const [dataSourceType, setDataSourceType] = useState<string | null>(null);
  const { dataSource, setStoredSource } = useStoredDataSource(dataSourceType);
  const [hasSaved, setHasSaved] = useState(false);
  const [config, setConfig] = useState<ReportConfig>(emptyConfig());
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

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
      setDataSourceType(loadedType);
      setStoredSource(template.dataSource);
      setHasSaved(false);
      setConfig(loadedConfig);
      markSaved({
        name: template.name,
        description: template.description,
        slug: template.slug,
        dataSourceType: loadedType,
        config: loadedConfig,
      });
    },
    [markSaved, setStoredSource],
  );

  useEffect(() => {
    const load = async () => {
      try {
        setLoading(true);
        applyLoadedTemplate(await getTemplate(templateId));
      } catch (err) {
        setError(err instanceof Error ? err.message : t("errors.loadTemplate"));
      } finally {
        setLoading(false);
      }
    };
    load();
  }, [templateId, getTemplate, applyLoadedTemplate, t]);

  const handleSave = useCallback(
    async (beforeSave?: () => string | null) => {
      setSaving(true);
      setError(null);
      setSlugError(null);
      const result = await executeSave(
        { name, description, slug, dataSource, config, templateId },
        updateTemplate,
        t,
        beforeSave,
      );
      if (result.template) {
        // Snapshot what was sent, not the latest state: edits typed while the
        // request was in flight still count as unsaved.
        markSaved({ name, description, slug, dataSourceType, config });
        setStoredSource(dataSource);
        setHasSaved(true);
        onSaved?.(result.template);
      }
      if (result.slugError) setSlugError(result.slugError);
      if (result.error) setError(result.error);
      setSaving(false);
    },
    [
      name,
      description,
      slug,
      dataSource,
      dataSourceType,
      config,
      templateId,
      updateTemplate,
      markSaved,
      setStoredSource,
      onSaved,
      t,
    ],
  );

  const previewApi = useEditorPreview({ defaultTab, name, config, dataSource });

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
    setError,
    dataSource,
    dirty,
    hasSaved,
    savedName,
    handleSave,
    ...previewApi,
  };
}
