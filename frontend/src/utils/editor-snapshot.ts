import type { ReportConfig } from "../types";

export interface EditorSnapshot {
  name: string;
  description: string;
  slug: string;
  dataSourceType: string | null;
  config: ReportConfig;
}

function normalize(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(normalize);
  if (value !== null && typeof value === "object") {
    const out: Record<string, unknown> = {};
    for (const key of Object.keys(value).sort()) {
      const item = (value as Record<string, unknown>)[key];
      if (item !== undefined) out[key] = normalize(item);
    }
    return out;
  }
  return value;
}

/** Stable string for equality: object keys sorted, undefined values dropped. */
export function contentKey(value: unknown): string {
  return JSON.stringify(normalize(value));
}

export function snapshotKey(snapshot: EditorSnapshot): string {
  return contentKey(snapshot);
}
