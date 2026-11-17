import { useCallback, useEffect, useMemo, useState } from "react";
import { useRender, useTemplates } from "./use-reports";
import { useStableT, type LabelsApi } from "../i18n/labels";
import {
  DataSourceConfig,
  ReportConfig,
  Template,
  UpdateTemplateRequest,
  emptyConfig,
} from "../types";
import { apiErrorMessage, slugConflictMessage } from "../utils/api-errors";

interface UseTemplateEditorOptions {
  templateId: string;
  defaultTab: string;
  onSaved?: (template: Template) => void;
}

// Merges a loaded template's config over the defaults, filling in
// layout sub-fields individually since a template may only have partially
// saved them (e.g. an older template created before `font` existed).
function mergeTemplateConfig(template: Template): ReportConfig {
  return {
    ...emptyConfig(),
    ...template.config,
    layout: {
      page: template.config.layout?.page ?? {
        size: "A4",
        orientation: "portrait",
        margin: "20mm 15mm",
      },
      font: template.config.layout?.font,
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

export function useTemplateEditor({ templateId, defaultTab, onSaved }: UseTemplateEditorOptions) {
  const t = useStableT();
  const { getTemplate, updateTemplate } = useTemplates();
  const {
    previewHtml,
    unresolvedFields,
    blockedUrls,
    preview,
    downloadPDF,
    loading: rendering,
    error: renderError,
  } = useRender();

  const [name, setName] = useState("");
  const [description, setDescription] = useState("");
  const [slug, setSlug] = useState("");
  const [slugError, setSlugError] = useState<string | null>(null);
  const [dataSourceType, setDataSourceType] = useState<string | null>(null);
  const [config, setConfig] = useState<ReportConfig>(emptyConfig());
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<string | null>(defaultTab);

  const applyLoadedTemplate = useCallback((template: Template) => {
    setName(template.name);
    setDescription(template.description);
    setSlug(template.slug);
    setDataSourceType(template.dataSource.type || null);
    setConfig(mergeTemplateConfig(template));
  }, []);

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

  const dataSource = useMemo<DataSourceConfig | null>(
    () => (dataSourceType ? { type: dataSourceType, staticParams: {} } : null),
    [dataSourceType],
  );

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
      if (result.template) onSaved?.(result.template);
      if (result.slugError) setSlugError(result.slugError);
      if (result.error) setError(result.error);
      setSaving(false);
    },
    [name, description, slug, dataSource, config, templateId, updateTemplate, onSaved, t],
  );

  const handlePreview = useCallback(async () => {
    try {
      await preview(config, dataSource);
      setActiveTab("preview");
    } catch {
      // error state handled by useRender
    }
  }, [config, dataSource, preview]);

  // Auto-render whenever the user switches into the Preview tab, so it never
  // shows stale or empty output from before the switch.
  const handleTabChange = useCallback(
    (tab: string | null) => {
      setActiveTab(tab);
      if (tab === "preview") {
        preview(config, dataSource).catch(() => {
          // error state handled by useRender
        });
      }
    },
    [config, dataSource, preview],
  );

  const handleGeneratePDF = useCallback(async () => {
    try {
      await downloadPDF(config, dataSource, `${name || "report"}.pdf`);
    } catch {
      // error state handled by useRender
    }
  }, [config, dataSource, name, downloadPDF]);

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
    activeTab,
    setActiveTab,
    handleTabChange,
    dataSource,
    previewHtml,
    unresolvedFields,
    blockedUrls,
    rendering,
    renderError,
    handleSave,
    handlePreview,
    handleGeneratePDF,
  };
}
