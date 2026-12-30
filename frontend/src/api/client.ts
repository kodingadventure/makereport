import axios, { AxiosInstance } from "axios";
import {
  Asset,
  CreateTemplateRequest,
  DataSourceConfig,
  DataSourceList,
  DeclaredParams,
  Font,
  PreviewResponse,
  RenderRequest,
  ReportConfig,
  Template,
  TestDataSourceResponse,
  UpdateTemplateRequest,
  ValidateExpressionResponse,
} from "../types";

declare global {
  interface Window {
    // Injected into index.html at serve time by embed.go,
    // carrying whatever mount path the consumer passed to
    // Engine.SetBasePath. The frontend is built once with a root asset
    // base, so this is the only way it learns its mount path at runtime.
    __MAKEREPORT_BASE_PATH__?: string;
  }
}

// defaultAPIBaseURL derives the API root from the base path the Go server
// injected into index.html (see embed.go), keeping it in sync
// with wherever the SPA itself is mounted (Engine.SetBasePath) without
// hardcoding a second absolute "/api" path that would break under a
// non-root mount. Falls back to Vite's BASE_URL for the dev server, which
// serves index.html directly and never injects the global.
function defaultAPIBaseURL(): string {
  return apiBaseURLFor(window.__MAKEREPORT_BASE_PATH__ ?? import.meta.env.BASE_URL ?? "/");
}

// apiBaseURLFor maps a mount path (what Engine.SetBasePath was given) to
// the API root under it. The widget uses it for its per-instance `base-path`.
export function apiBaseURLFor(basePath: string): string {
  return basePath.endsWith("/") ? `${basePath}api` : `${basePath}/api`;
}

export type AuthHeaderProvider = () => Record<string, string> | undefined | null;

export class MakeReportAPI {
  private client: AxiosInstance;
  private authHeaderProvider: AuthHeaderProvider | null = null;

  constructor(baseURL = defaultAPIBaseURL()) {
    this.client = axios.create({
      baseURL,
      headers: { "Content-Type": "application/json" },
    });

    this.client.interceptors.request.use((config) => {
      let extra: Record<string, string> | undefined | null;
      try {
        extra = this.authHeaderProvider?.();
      } catch (err) {
        console.error(
          "[makereport] authHeaderProvider threw; sending request without extra auth headers",
          err,
        );
      }
      if (extra) {
        config.headers = config.headers ?? {};
        Object.assign(config.headers, extra);
      }
      return config;
    });
  }

  // Lets a host app inject auth headers on every request this client makes.
  // Called fresh per request, not cached, so a rotated/refreshed token is
  // picked up on the very next call. Pass null to clear.
  setAuthHeaderProvider(provider: AuthHeaderProvider | null): void {
    this.authHeaderProvider = provider;
  }

  // Templates
  async createTemplate(data: CreateTemplateRequest): Promise<Template> {
    const response = await this.client.post<Template>("/templates", data);
    return response.data;
  }

  async getTemplate(id: string): Promise<Template> {
    const response = await this.client.get<Template>(`/templates/${id}`);
    return response.data;
  }

  async updateTemplate(id: string, data: UpdateTemplateRequest): Promise<Template> {
    const response = await this.client.put<Template>(`/templates/${id}`, data);
    return response.data;
  }

  async deleteTemplate(id: string): Promise<void> {
    await this.client.delete(`/templates/${id}`);
  }

  async listTemplates(
    skip = 0,
    limit = 50,
  ): Promise<{ data: Template[]; skip: number; limit: number }> {
    const response = await this.client.get("/templates", {
      params: { skip, limit },
    });
    return response.data;
  }

  // Data sources
  async listDataSources(): Promise<DataSourceList> {
    const response = await this.client.get<{ data: string[]; params?: DeclaredParams }>(
      "/data-sources",
    );
    // A server older than declared parameters sends no `params`.
    return { names: response.data.data, params: response.data.params ?? {} };
  }

  async testDataSource(
    type: string,
    params: Record<string, unknown>,
  ): Promise<TestDataSourceResponse> {
    const response = await this.client.post<TestDataSourceResponse>(
      `/data-sources/${type}/test-fetch`,
      { params },
    );
    return response.data;
  }

  // Rendering — config and data are sent inline
  async renderPreview(request: RenderRequest): Promise<PreviewResponse> {
    const response = await this.client.post<PreviewResponse>("/render/preview", request);
    return response.data;
  }

  async renderPDF(request: RenderRequest): Promise<Blob> {
    const response = await this.client.post("/render/pdf", request, {
      responseType: "blob",
    });
    return response.data;
  }

  async validateExpression(expression: string): Promise<ValidateExpressionResponse> {
    const response = await this.client.post<ValidateExpressionResponse>(
      "/render/validate-expression",
      { expression },
    );
    return response.data;
  }

  // Assets
  async listAssets(skip = 0, limit = 50): Promise<{ data: Asset[]; skip: number; limit: number }> {
    const response = await this.client.get("/assets", { params: { skip, limit } });
    return response.data;
  }

  async uploadAsset(id: string, file: File): Promise<Asset> {
    const formData = new FormData();
    formData.append("id", id);
    formData.append("file", file);
    const response = await this.client.post<Asset>("/assets", formData, {
      headers: { "Content-Type": "multipart/form-data" },
    });
    return response.data;
  }

  async deleteAsset(id: string): Promise<void> {
    await this.client.delete(`/assets/${id}`);
  }

  assetContentUrl(id: string): string {
    return `${this.client.defaults.baseURL}/assets/${id}/content`;
  }

  // Fonts — registered by scanning a filesystem directory configured in Go
  // code (LocalAssetStorage.SetFontDirectory), never via HTTP upload (ADR 0003).
  async listFonts(): Promise<Font[]> {
    const response = await this.client.get<{ data: Font[] }>("/fonts");
    return response.data.data;
  }

  async rescanFonts(): Promise<void> {
    await this.client.post("/fonts/rescan");
  }
}

export function previewRequest(
  config: ReportConfig,
  dataSource?: DataSourceConfig | null,
): RenderRequest {
  const request: RenderRequest = { config };
  if (dataSource && dataSource.type) {
    request.dataSource = dataSource;
  }
  return request;
}

export const api = new MakeReportAPI();
