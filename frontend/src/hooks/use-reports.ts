import { useCallback, useRef, useState } from "react";
import { useApi } from "../api/api-context";
import { previewRequest } from "../api/client";
import { useHostEvents } from "../host/host-events";
import { useStableT } from "../i18n/labels";
import { apiErrorMessage, apiErrorMessageAsync } from "../utils/api-errors";
import { saveBlob } from "../utils/save-blob";
import {
  CreateTemplateRequest,
  DataSourceConfig,
  Field,
  ReportConfig,
  SchemaNode,
  Template,
  UpdateTemplateRequest,
} from "../types";

export function flattenSchemaToFields(schema: SchemaNode[]): Field[] {
  const prefix = "rows.[0].";
  const fields: Field[] = [];
  const walk = (nodes: SchemaNode[]) => {
    for (const n of nodes) {
      if (["object", "array"].includes(n.type)) {
        if (n.children?.length) {
          walk(n.children);
        }
        continue;
      }
      let name = n.path;
      if (name.startsWith(prefix + ".")) {
        name = name.slice(prefix.length + 1);
      } else if (name.startsWith(prefix)) {
        name = name.slice(prefix.length);
      }
      fields.push({
        name,
        type: n.type === "number" ? "float" : n.type === "null" ? "string" : n.type,
        label: name,
      });
    }
  };
  walk(schema);
  return fields;
}

export const useTemplates = () => {
  const api = useApi();
  const t = useStableT();
  const [templates, setTemplates] = useState<Template[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listTemplates = useCallback(
    async (skip = 0, limit = 50) => {
      try {
        setLoading(true);
        setError(null);
        const result = await api.listTemplates(skip, limit);
        setTemplates(result.data ?? []);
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
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listDataSources = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await api.listDataSources();
      setSources(result ?? []);
      return result;
    } catch (err) {
      setError(apiErrorMessage(err, t, "errors.loadDataSources"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api, t]);

  const discoverFields = useCallback(
    async (type: string): Promise<Field[]> => {
      const result = await api.testDataSource(type, { limit: 5 });
      if (!result.schemaTree || result.schemaTree.length === 0) return [];
      return flattenSchemaToFields(result.schemaTree);
    },
    [api],
  );

  const discoverSchema = useCallback(
    async (type: string): Promise<SchemaNode[]> => {
      const result = await api.testDataSource(type, { limit: 5 });
      return result.schemaTree ?? [];
    },
    [api],
  );

  return { sources, loading, error, listDataSources, discoverFields, discoverSchema };
};

export const useRender = () => {
  const api = useApi();
  const t = useStableT();
  const hostEvents = useHostEvents();
  const [previewHtml, setPreviewHtml] = useState<string | null>(null);
  const [unresolvedFields, setUnresolvedFields] = useState<string[]>([]);
  const [blockedUrls, setBlockedUrls] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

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
        setError(null);
        const result = await api.renderPreview(previewRequest(config, dataSource));
        if (isStale()) return result;
        setPreviewHtml(result.html);
        setUnresolvedFields(result.unresolvedFields ?? []);
        setBlockedUrls(result.blockedUrls ?? []);
        return result;
      } catch (err) {
        if (!isStale()) setError(apiErrorMessage(err, t, "errors.renderPreview"));
        throw err;
      } finally {
        if (!isStale()) setLoading(false);
      }
    },
    [api, t],
  );

  const clearError = useCallback(() => setError(null), []);

  const downloadPDF = useCallback(
    async (
      config: ReportConfig,
      dataSource: DataSourceConfig | null | undefined,
      filename: string,
    ) => {
      try {
        setLoading(true);
        setError(null);
        const blob = await api.renderPDF(previewRequest(config, dataSource));
        if (hostEvents.downloadPdf(blob, filename)) return;
        saveBlob(blob, filename);
      } catch (err) {
        setError(await apiErrorMessageAsync(err, t, "errors.generatePdf"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, hostEvents, t],
  );

  return {
    previewHtml,
    unresolvedFields,
    blockedUrls,
    loading,
    error,
    clearError,
    preview,
    downloadPDF,
  };
};
