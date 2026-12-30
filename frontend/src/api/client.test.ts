import { beforeEach, describe, expect, it, vi } from "vitest";

const mocks = vi.hoisted(() => ({
  post: vi.fn(),
  get: vi.fn(),
  put: vi.fn(),
  delete: vi.fn(),
  requestInterceptor: null as ((config: { headers: Record<string, string> }) => unknown) | null,
}));

vi.mock("axios", () => ({
  default: {
    create: () => ({
      ...mocks,
      interceptors: {
        request: {
          use: (fn: (config: { headers: Record<string, string> }) => unknown) => {
            mocks.requestInterceptor = fn;
          },
        },
      },
    }),
  },
}));

import { MakeReportAPI, apiBaseURLFor, previewRequest } from "./client";
import { emptyConfig } from "../types";

describe("MakeReportAPI", () => {
  const api = new MakeReportAPI();

  beforeEach(() => {
    mocks.post.mockReset();
    mocks.get.mockReset();
    mocks.put.mockReset();
    mocks.delete.mockReset();
  });

  it("lists data sources of a server that sends no parameters", async () => {
    mocks.get.mockResolvedValue({ data: { data: ["users", "orders"] } });

    const sources = await api.listDataSources();

    expect(mocks.get).toHaveBeenCalledWith("/data-sources");
    expect(sources).toEqual({ names: ["users", "orders"], params: {} });
  });

  it("lists the declared parameters with the data sources", async () => {
    const params = { orders: [{ name: "id", type: "number" }] };
    mocks.get.mockResolvedValue({ data: { data: ["orders"], params } });

    expect(await api.listDataSources()).toEqual({ names: ["orders"], params });
  });

  it("tests a data source and returns schema tree", async () => {
    mocks.post.mockResolvedValue({
      data: {
        success: true,
        sampleData: [{ id: 1, name: "John" }],
        schemaTree: [
          {
            path: "rows",
            type: "array",
            children: [
              { path: "rows.[0].id", type: "number" },
              { path: "rows.[0].name", type: "string" },
            ],
          },
        ],
      },
    });

    const result = await api.testDataSource("users", { limit: 5 });

    expect(mocks.post).toHaveBeenCalledWith("/data-sources/users/test-fetch", {
      params: { limit: 5 },
    });
    expect(result.success).toBe(true);
    expect(result.schemaTree).toHaveLength(1);
    expect(result.schemaTree[0].path).toBe("rows");
    expect(result.schemaTree[0].children).toHaveLength(2);
  });

  it("posts render preview requests with inline config", async () => {
    mocks.post.mockResolvedValue({ data: { html: "<html></html>" } });
    const config = emptyConfig();

    const result = await api.renderPreview({ config });

    expect(mocks.post).toHaveBeenCalledWith("/render/preview", { config });
    expect(result.html).toBe("<html></html>");
  });

  it("requests PDF as blob", async () => {
    mocks.post.mockResolvedValue({ data: new Blob(["%PDF"]) });
    const config = emptyConfig();

    await api.renderPDF({ config });

    expect(mocks.post).toHaveBeenCalledWith("/render/pdf", { config }, { responseType: "blob" });
  });

  it("validates expressions", async () => {
    mocks.post.mockResolvedValue({ data: { valid: false, error: "parse error" } });

    const result = await api.validateExpression("{{broken");

    expect(mocks.post).toHaveBeenCalledWith("/render/validate-expression", {
      expression: "{{broken",
    });
    expect(result.valid).toBe(false);
    expect(result.error).toBe("parse error");
  });

  it("deletes templates by id", async () => {
    mocks.delete.mockResolvedValue({});

    await api.deleteTemplate("abc");

    expect(mocks.delete).toHaveBeenCalledWith("/templates/abc");
  });

  it("lists fonts by unwrapping the data envelope", async () => {
    mocks.get.mockResolvedValue({ data: { data: [{ id: "1", family: "Lato" }] } });

    const fonts = await api.listFonts();

    expect(mocks.get).toHaveBeenCalledWith("/fonts");
    expect(fonts).toEqual([{ id: "1", family: "Lato" }]);
  });

  it("triggers a font directory rescan with no body", async () => {
    mocks.post.mockResolvedValue({});

    await api.rescanFonts();

    expect(mocks.post).toHaveBeenCalledWith("/fonts/rescan");
  });
});

describe("auth header provider", () => {
  type Interceptor = NonNullable<typeof mocks.requestInterceptor>;

  // Builds a client and captures the request interceptor it registered.
  function newClient(): { client: MakeReportAPI; intercept: Interceptor } {
    const client = new MakeReportAPI();
    return { client, intercept: mocks.requestInterceptor as Interceptor };
  }

  it("passes headers through unchanged when no provider is set", () => {
    const { intercept } = newClient();
    const config = { headers: {} };

    const result = intercept(config) as typeof config;

    expect(result.headers).toEqual({});
  });

  it("merges the provider's headers into the request, preserving existing ones", () => {
    const { client, intercept } = newClient();
    client.setAuthHeaderProvider(() => ({ Authorization: "Bearer test-token" }));
    const config = { headers: { "Content-Type": "application/json" } };

    const result = intercept(config) as typeof config;

    expect(result.headers).toEqual({
      "Content-Type": "application/json",
      Authorization: "Bearer test-token",
    });
  });

  it("leaves headers unchanged when the provider returns undefined or null", () => {
    const { client, intercept } = newClient();
    client.setAuthHeaderProvider(() => undefined);
    const config = { headers: {} };

    const result = intercept(config) as typeof config;

    expect(result.headers).toEqual({});
  });

  it("swallows a throwing provider and logs the error, leaving headers unchanged", () => {
    const errorSpy = vi.spyOn(console, "error").mockImplementation(() => {});
    const { client, intercept } = newClient();
    client.setAuthHeaderProvider(() => {
      throw new Error("boom");
    });
    const config = { headers: {} };

    const result = intercept(config) as typeof config;

    expect(result.headers).toEqual({});
    expect(errorSpy).toHaveBeenCalledTimes(1);
    errorSpy.mockRestore();
  });

  it("scopes each provider to its own client", () => {
    const a = newClient();
    const b = newClient();
    a.client.setAuthHeaderProvider(() => ({ Authorization: "A" }));
    b.client.setAuthHeaderProvider(() => ({ Authorization: "B" }));

    const resultA = a.intercept({ headers: {} }) as { headers: Record<string, string> };
    const resultB = b.intercept({ headers: {} }) as { headers: Record<string, string> };

    expect(resultA.headers.Authorization).toBe("A");
    expect(resultB.headers.Authorization).toBe("B");
  });

  it("clears the provider when set to null", () => {
    const { client, intercept } = newClient();
    client.setAuthHeaderProvider(() => ({ Authorization: "A" }));
    client.setAuthHeaderProvider(null);

    const result = intercept({ headers: {} }) as { headers: Record<string, string> };

    expect(result.headers).toEqual({});
  });
});

describe("apiBaseURLFor", () => {
  it("appends /api to a mount path", () => {
    expect(apiBaseURLFor("/designer")).toBe("/designer/api");
    expect(apiBaseURLFor("/designer/")).toBe("/designer/api");
    expect(apiBaseURLFor("")).toBe("/api");
    expect(apiBaseURLFor("/")).toBe("/api");
  });
});

describe("previewRequest", () => {
  it("includes dataSource only when a type is set", () => {
    const config = emptyConfig();

    expect(previewRequest(config, null).dataSource).toBeUndefined();
    expect(previewRequest(config, { type: "", staticParams: {} }).dataSource).toBeUndefined();
    expect(previewRequest(config, { type: "users", staticParams: {} }).dataSource).toEqual({
      type: "users",
      staticParams: {},
    });
  });
});
