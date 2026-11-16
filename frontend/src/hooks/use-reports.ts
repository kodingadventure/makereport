import axios from "axios";
import { useCallback, useRef, useState } from "react";
import { useApi } from "../api/api-context";
import { previewRequest } from "../api/client";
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

function errorMessage(err: unknown, fallback: string): string {
  if (err && typeof err === "object" && "response" in err) {
    const response = (err as { response?: { data?: { error?: string } } }).response;
    if (response?.data?.error) return response.data.error;
  }
  return err instanceof Error ? err.message : fallback;
}

// renderPDF requests responseType: "blob", so a non-2xx JSON error body (e.g.
// WeasyPrint missing) arrives as a Blob, not parsed JSON — errorMessage()
// alone can never see it and falls back to a generic axios status message.
// Read the blob's text and surface the server's actual error instead.
export async function pdfErrorMessage(err: unknown, fallback: string): Promise<string> {
  if (axios.isAxiosError(err) && err.response?.data instanceof Blob) {
    try {
      const { error } = JSON.parse(await err.response.data.text());
      if (typeof error === "string") return error;
    } catch {
      // Not JSON — fall through to the generic message below.
    }
  }
  return errorMessage(err, fallback);
}

export const useTemplates = () => {
  const api = useApi();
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
        setError(errorMessage(err, "Failed to load templates"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  const getTemplate = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        return await api.getTemplate(id);
      } catch (err) {
        setError(errorMessage(err, "Failed to load template"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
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
        setError(errorMessage(err, "Failed to create template"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  const updateTemplate = useCallback(
    async (id: string, data: UpdateTemplateRequest) => {
      try {
        setLoading(true);
        setError(null);
        const updated = await api.updateTemplate(id, data);
        setTemplates((prev) => prev.map((t) => (t.id === id ? updated : t)));
        return updated;
      } catch (err) {
        setError(errorMessage(err, "Failed to update template"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  const deleteTemplate = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        await api.deleteTemplate(id);
        setTemplates((prev) => prev.filter((t) => t.id !== id));
      } catch (err) {
        setError(errorMessage(err, "Failed to delete template"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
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
      setError(errorMessage(err, "Failed to load data sources"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api]);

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
        if (!isStale()) setError(errorMessage(err, "Failed to render preview"));
        throw err;
      } finally {
        if (!isStale()) setLoading(false);
      }
    },
    [api],
  );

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
        const url = URL.createObjectURL(blob);
        const link = document.createElement("a");
        link.href = url;
        link.download = filename;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        URL.revokeObjectURL(url);
      } catch (err) {
        setError(await pdfErrorMessage(err, "Failed to generate PDF"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  return { previewHtml, unresolvedFields, blockedUrls, loading, error, preview, downloadPDF };
};
