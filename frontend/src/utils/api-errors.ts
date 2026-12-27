import axios from "axios";
import {
  makeReportLabelsEn,
  type MakeReportLabelKey,
} from "../../embed/makereport-designer-labels";
import type { LabelsApi } from "../i18n/labels";

interface ErrorBody {
  error?: string;
  code?: string;
  params?: Record<string, string>;
}

type T = LabelsApi["t"];

function asBody(data: unknown): ErrorBody | null {
  return data && typeof data === "object" ? (data as ErrorBody) : null;
}

function responseBody(err: unknown): ErrorBody | null {
  if (err && typeof err === "object" && "response" in err) {
    return asBody((err as { response?: { data?: unknown } }).response?.data);
  }
  return null;
}

// blobBody reads a JSON error body that arrived as a Blob (responseType: "blob").
async function blobBody(err: unknown): Promise<ErrorBody | null> {
  if (axios.isAxiosError(err) && err.response?.data instanceof Blob) {
    try {
      return asBody(JSON.parse(await err.response.data.text()));
    } catch {
      // Not JSON — no body.
    }
  }
  return null;
}

// codeKey returns the dictionary key for a server error code, or null for a
// code this designer does not know (a consumer error, or a newer server).
function codeKey(body: ErrorBody): MakeReportLabelKey | null {
  if (typeof body.code !== "string") return null;
  const code = body.code;
  // request-failed carries only a status number; the server's own text
  // ("Bad Request") reads better in English, so it is shown as-is.
  if (code === "request-failed") return null;
  const detail = typeof body.params?.detail === "string" && body.params.detail !== "";
  const candidates = detail ? [`error.${code}-detail`, `error.${code}`] : [`error.${code}`];
  const key = candidates.find((k) => k in makeReportLabelsEn);
  return key ? (key as MakeReportLabelKey) : null;
}

function bodyMessage(body: ErrorBody | null, t: T): string | null {
  if (!body) return null;
  const key = codeKey(body);
  if (key) return t(key, body.params);
  return typeof body.error === "string" && body.error ? body.error : null;
}

function finalMessage(err: unknown, t: T, fallbackKey: MakeReportLabelKey): string {
  return err instanceof Error ? err.message : t(fallbackKey);
}

/** Translates a server error by its `code`, else shows the server's `error` text. */
export function apiErrorMessage(err: unknown, t: T, fallbackKey: MakeReportLabelKey): string {
  return bodyMessage(responseBody(err), t) ?? finalMessage(err, t, fallbackKey);
}

/** Like apiErrorMessage, but also reads a JSON error body that arrived as a Blob. */
export async function apiErrorMessageAsync(
  err: unknown,
  t: T,
  fallbackKey: MakeReportLabelKey,
): Promise<string> {
  const body = (await blobBody(err)) ?? responseBody(err);
  return bodyMessage(body, t) ?? finalMessage(err, t, fallbackKey);
}

// slugConflictMessage extracts the server's error message from a 409 slug
// conflict response, or null when err isn't one — lets callers route slug
// uniqueness failures to an inline field error instead of a generic banner.
export function slugConflictMessage(err: unknown, t: T): string | null {
  if (axios.isAxiosError(err) && err.response?.status === 409) {
    return apiErrorMessage(err, t, "errors.slugInUse");
  }
  return null;
}
