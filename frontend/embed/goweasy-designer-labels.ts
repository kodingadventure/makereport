/**
 * The <goweasy-designer> label contract.
 *
 * `goweasyLabelsEn` is the built-in English dictionary: the fallback for every
 * key, and the template to copy when translating. Type your own translation as
 * `GoWeasyLabels` to get a compile error for every missing key, or as
 * `Partial<GoWeasyLabels>` to override only some keys.
 *
 * Rules for consumers:
 * - Keys are additive: new keys may be added in later releases, existing keys
 *   are never renamed. A key missing from your dictionary falls back to English.
 * - `{name}` placeholders are interpolated at runtime and must not be
 *   translated or removed; keep them verbatim inside your translated text.
 */
export const goweasyLabelsEn = {
  "app.title": "Goweasy Designer",
  "app.newReport": "New Report",
  "header.back": "Back",
  "header.downloadPdf": "Download PDF",
  "header.saveReport": "Save Report",
} as const;

export type GoWeasyLabelKey = keyof typeof goweasyLabelsEn;

/** A complete dictionary. Type your own translation as this to get a compile error for every missing key. */
export type GoWeasyLabels = Record<GoWeasyLabelKey, string>;
