import { useCallback, useRef, useState } from "react";
import { useApi } from "../api/api-context";
import { previewRequest } from "../api/client";
import { useHostEvents } from "../host/host-events";
import { useStableT } from "../i18n/labels";
import { apiErrorMessage, apiErrorMessageAsync } from "../utils/api-errors";
import { contentKey } from "../utils/editor-snapshot";
import { saveBlob } from "../utils/save-blob";
import {
  CreateTemplateRequest,
  DataSourceConfig,
  DeclaredParams,
  ReportConfig,
  SchemaNode,
  Template,
  UpdateTemplateRequest,
} from "../types";

export const TEMPLATE_PAGE_SIZE = 50;

export const useTemplates = () => {
  const api = useApi();
  const t = useStableT();
  const [templates, setTemplates] = useState<Template[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // The server sends no total, so a full page means there may be another one.
  const [hasMore, setHasMore] = useState(false);
  const [loadingMore, setLoadingMore] = useState(false);
  const [loadMoreError, setLoadMoreError] = useState<string | null>(null);

  const listTemplates = useCallback(
    async (skip = 0, limit = TEMPLATE_PAGE_SIZE) => {
      try {
        setLoading(true);
        setError(null);
        setLoadMoreError(null);
        const result = await api.listTemplates(skip, limit);
        setTemplates(result.data ?? []);
        setHasMore((result.data?.length ?? 0) >= limit);
        return result;
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.loadTemplates"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  // Appends the next page. Has its own loading and error state, so the rows
  // already shown stay on screen.
  const loadMore = useCallback(async () => {
    try {
      setLoadingMore(true);
      setLoadMoreError(null);
      const result = await api.listTemplates(templates.length, TEMPLATE_PAGE_SIZE);
      const page = result.data ?? [];
      setTemplates((prev) => {
        const shown = new Set(prev.map((tpl) => tpl.id));
        return [...prev, ...page.filter((tpl) => !shown.has(tpl.id))];
      });
      setHasMore(page.length >= TEMPLATE_PAGE_SIZE);
    } catch (err) {
      setLoadMoreError(apiErrorMessage(err, t, "errors.loadTemplates"));
    } finally {
      setLoadingMore(false);
    }
  }, [api, t, templates.length]);

  const getTemplate = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        return await api.getTemplate(id);
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.loadTemplate"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  const createTemplate = useCallback(
    async (data: CreateTemplateRequest) => {
      try {
        setLoading(true);
        setError(null);
        const template = await api.createTemplate(data);
        setTemplates((prev) => [template, ...prev]);
        return template;
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.createTemplate"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  const updateTemplate = useCallback(
    async (id: string, data: UpdateTemplateRequest) => {
      try {
        setLoading(true);
        setError(null);
        const updated = await api.updateTemplate(id, data);
        setTemplates((prev) => prev.map((tpl) => (tpl.id === id ? updated : tpl)));
        return updated;
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.updateTemplate"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  const deleteTemplate = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        await api.deleteTemplate(id);
        setTemplates((prev) => prev.filter((tpl) => tpl.id !== id));
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.deleteTemplate"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  return {
    templates,
    loading,
    error,
    listTemplates,
    hasMore,
    loadingMore,
    loadMoreError,
    loadMore,
    getTemplate,
    createTemplate,
    updateTemplate,
    deleteTemplate,
  };
};

export const useDataSources = () => {
  const api = useApi();
  const t = useStableT();
  const [sources, setSources] = useState<string[]>([]);
  const [declaredParams, setDeclaredParams] = useState<DeclaredParams>({});
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listDataSources = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await api.listDataSources();
      setSources(result.names ?? []);
      setDeclaredParams(result.params);
      return result;
    } catch (err) {
      setError(apiErrorMessage(err, t, "errors.loadDataSources"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api, t]);

  const discoverSchema = useCallback(
    async (type: string, params: Record<string, unknown>): Promise<SchemaNode[]> => {
      const result = await api.testDataSource(type, { limit: 5, ...params });
      return result.schemaTree ?? [];
    },
    [api],
  );

  return { sources, declaredParams, loading, error, listDataSources, discoverSchema };
};

export const useRender = () => {
  const api = useApi();
  const t = useStableT();
  const hostEvents = useHostEvents();
  const [previewHtml, setPreviewHtml] = useState<string | null>(null);
  const [unresolvedFields, setUnresolvedFields] = useState<string[]>([]);
  const [blockedUrls, setBlockedUrls] = useState<string[]>([]);
  // True while the last preview failed.
  const [previewFailed, setPreviewFailed] = useState(false);
  const [loading, setLoading] = useState(false);
  // Kept apart: a failed PDF download must always be told, while the editor may
  // explain a failed preview elsewhere. `sourceKey` is the data source and
  // params that preview was rendered with.
  const [previewError, setPreviewError] = useState<{ message: string; sourceKey: string } | null>(
    null,
  );
  const [pdfError, setPdfError] = useState<string | null>(null);

  const clearError = useCallback(() => {
    setPreviewError(null);
    setPdfError(null);
  }, []);

  // The Preview tab auto-renders on every tab switch, and the header
  // Refresh button renders on demand — both share this one preview() with no
  // request cancellation, so overlapping calls are routine (switch tabs,
  // then hit Refresh before the first response lands). Without this guard, a
  // slower, earlier request can resolve after a faster, later one and
  // silently clobber it with stale (sometimes blank) HTML.
  const requestIdRef = useRef(0);

  const preview = useCallback(
    async (config: ReportConfig, dataSource?: DataSourceConfig | null) => {
      const requestId = ++requestIdRef.current;
      const isStale = () => requestId !== requestIdRef.current;
      try {
        setLoading(true);
        clearError();
        const result = await api.renderPreview(previewRequest(config, dataSource));
        if (isStale()) return result;
        setPreviewHtml(result.html);
        setUnresolvedFields(result.unresolvedFields ?? []);
        setBlockedUrls(result.blockedUrls ?? []);
        setPreviewFailed(false);
        return result;
      } catch (err) {
        if (!isStale()) {
          setPreviewError({
            message: apiErrorMessage(err, t, "errors.renderPreview"),
            sourceKey: contentKey(dataSource ?? null),
          });
          // An older preview must not pass for the current template.
          setPreviewHtml(null);
          setUnresolvedFields([]);
          setBlockedUrls([]);
          setPreviewFailed(true);
        }
        throw err;
      } finally {
        if (!isStale()) setLoading(false);
      }
    },
    [api, t, clearError],
  );

  const downloadPDF = useCallback(
    async (
      config: ReportConfig,
      dataSource: DataSourceConfig | null | undefined,
      filename: string,
    ) => {
      try {
        setLoading(true);
        clearError();
        const blob = await api.renderPDF(previewRequest(config, dataSource));
        if (hostEvents.downloadPdf(blob, filename)) return;
        saveBlob(blob, filename);
      } catch (err) {
        setPdfError(await apiErrorMessageAsync(err, t, "errors.generatePdf"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, hostEvents, t, clearError],
  );

  return {
    previewHtml,
    unresolvedFields,
    blockedUrls,
    previewFailed,
    loading,
    previewError,
    pdfError,
    clearError,
    preview,
    downloadPDF,
  };
};
