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
  "list.confirmDelete": "Are you sure you want to delete this report?",
  "list.loading": "Loading reports...",
  "list.errorTitle": "Error Loading Reports",
  "list.tryAgain": "Try Again",
  "list.empty": "No reports found",
  "list.createFirst": "Create your first report",
  "list.colName": "Name",
  "list.colDescription": "Description",
  "list.colDataSource": "Data Source",
  "list.colCreated": "Created",
  "list.colActions": "Actions",
  "list.edit": "Edit",
  "list.delete": "Delete",
  "wizard.error": "Error",
  "wizard.back": "Back",
  "wizard.title": "Create New Report",
  "wizard.detailsTitle": "Report Details",
  "wizard.intro": "Design your report using a free-form Handlebars HTML template.",
  "wizard.nameLabel": "Report Name",
  "wizard.namePlaceholder": "e.g., Monthly Sales Report",
  "wizard.descriptionLabel": "Description",
  "wizard.descriptionPlaceholder": "Describe what this report is for",
  "wizard.slugLabel": "Slug",
  "wizard.slugDescription":
    "Stable identifier a consumer app can hardcode to always resolve this template. Optional.",
  "wizard.slugPlaceholder": "e.g., invoice-default",
  "wizard.dataSourceLabel": "Data Source",
  "wizard.dataSourcePlaceholder": "Select a data source (optional)",
  "wizard.submit": "Create — Open Designer",
  "wizard.nameRequired": "Report name is required",
  "wizard.createFailed": "Failed to create report",
} as const;

export type GoWeasyLabelKey = keyof typeof goweasyLabelsEn;

/** A complete dictionary. Type your own translation as this to get a compile error for every missing key. */
export type GoWeasyLabels = Record<GoWeasyLabelKey, string>;
