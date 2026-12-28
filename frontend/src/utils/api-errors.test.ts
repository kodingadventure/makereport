import { describe, expect, it } from "vitest";
import { makeReportLabelsEn } from "../../embed/makereport-designer-labels";
import { apiErrorMessage, apiErrorMessageAsync, slugConflictMessage } from "./api-errors";

const t = (key: keyof typeof makeReportLabelsEn, vars?: Record<string, string | number>) =>
  makeReportLabelsEn[key].replace(/\{(\w+)\}/g, (m, n: string) =>
    vars && n in vars ? `${vars[n]}` : m,
  );

const axiosError = (status: number, data: unknown) => ({
  isAxiosError: true,
  response: { status, data },
});

describe("apiErrorMessage", () => {
  it("translates a known code with params", () => {
    const err = axiosError(409, {
      error: "slug already in use: a",
      code: "slug-in-use",
      params: { slug: "a" },
    });
    expect(apiErrorMessage(err, t, "errors.saveTemplate")).toBe("slug already in use: a");
  });

  it("picks the -detail variant only when params.detail is present", () => {
    const plain = axiosError(500, { error: "Fetch failed", code: "data-source-fetch-failed" });
    const detailed = axiosError(500, {
      error: "Fetch failed: boom",
      code: "data-source-fetch-failed",
      params: { detail: "boom" },
    });
    expect(apiErrorMessage(plain, t, "errors.renderPreview")).toBe(
      "The data could not be fetched. The server log has the reason.",
    );
    expect(apiErrorMessage(detailed, t, "errors.renderPreview")).toBe("Fetch failed: boom");
  });

  it("shows the raw error for an unknown code", () => {
    const err = axiosError(400, { error: "custom message", code: "from-the-future" });
    expect(apiErrorMessage(err, t, "errors.saveTemplate")).toBe("custom message");
  });

  it("shows the raw error when there is no code (consumer PublicError)", () => {
    const err = axiosError(400, { error: "customer 42 not found" });
    expect(apiErrorMessage(err, t, "errors.saveTemplate")).toBe("customer 42 not found");
  });

  it("falls back without a body", () => {
    expect(apiErrorMessage("boom", t, "errors.saveTemplate")).toBe("Failed to save template");
    expect(apiErrorMessage(new Error("network down"), t, "errors.saveTemplate")).toBe(
      "network down",
    );
  });
});

describe("apiErrorMessageAsync", () => {
  it("reads a Blob body and translates its code", async () => {
    const blob = new Blob([JSON.stringify({ error: "x", code: "template-not-found" })]);
    const msg = await apiErrorMessageAsync(axiosError(404, blob), t, "errors.generatePdf");
    expect(msg).toBe("Template not found");
  });

  it("falls back when the Blob is not JSON", async () => {
    const blob = new Blob(["<html>"]);
    const msg = await apiErrorMessageAsync(axiosError(500, blob), t, "errors.generatePdf");
    expect(msg).toBe("Failed to generate PDF");
  });
});

describe("slugConflictMessage", () => {
  it("uses the translated code on 409 and ignores other statuses", () => {
    const conflict = axiosError(409, { error: "x", code: "slug-in-use", params: { slug: "inv" } });
    expect(slugConflictMessage(conflict, t)).toBe("slug already in use: inv");
    expect(slugConflictMessage(axiosError(400, {}), t)).toBeNull();
  });
});
