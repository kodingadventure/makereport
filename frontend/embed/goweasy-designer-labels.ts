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
  "editor.loading": "Loading report...",
  "editor.error": "Error",
  "editor.reportDetails": "Report Details",
  "editor.reportSettings": "Report Settings",
  "editor.pageSettings": "Page Settings",
  "editor.availableFields": "Available Fields",
  "editor.showPanel": "Show {title}",
  "editor.hidePanel": "Hide {title}",
  "editor.rawTitle": "Raw Template — {name}",
  "editor.htmlRequired": "HTML template is required",
  "editor.tabHtmlTemplate": "HTML Template",
  "editor.tabHeaderFooter": "Header & Footer",
  "editor.tabAssets": "Assets",
  "editor.tabFonts": "Fonts",
  "editor.tabPreview": "Preview",
  "editor.htmlTemplateLabel": "HTML Template (Handlebars syntax)",
  "editor.cssStylesLabel": "CSS Styles (Optional)",
  "editor.help": "Help",
  "editor.format": "Format",
  "editor.headerTemplateLabel": "Header Template (Handlebars syntax, optional)",
  "editor.footerTemplateLabel": "Footer Template (Handlebars syntax, optional)",
  "editor.headerMarginSwitch": "Custom header margin (default: matches page margin)",
  "editor.footerMarginSwitch": "Custom footer margin (default: matches page margin)",
  "editor.headerMarginLabel": "Header Margin",
  "editor.footerMarginLabel": "Footer Margin",
  "editor.marginHint":
    "Page margin is {pageMargin}. Values below are absolute distances from the page edge — 0 is flush against it, {pageMargin} reproduces this default.",
  "editor.headerOverflowWarning":
    "Header padding leaves little room for content and may overlap the page body. Consider increasing the page's top margin.",
  "editor.footerOverflowWarning":
    "Footer padding leaves little room for content and may overlap the page body. Consider increasing the page's bottom margin.",
  "preview.refresh": "Refresh",
  "preview.empty": "Click Refresh to render the preview",
  "preview.unresolvedTitle": "Some fields resolved to nothing",
  "preview.unresolvedHint":
    "These template fields have no matching data — check for a typo or a renamed data source field:",
  "preview.blockedTitle": "Some images, fonts or stylesheets were blocked",
  "preview.blockedHint": "These URLs are not on the allowed hosts list (Goweasy.SetAllowedHosts):",
  "preview.frameTitle": "Report preview",
  "settings.reportName": "Report Name",
  "settings.reportNamePlaceholder": "e.g., Monthly Sales Report",
  "settings.description": "Description",
  "settings.descriptionPlaceholder": "Describe what this report is for",
  "settings.slug": "Slug",
  "settings.slugDescription":
    "Stable identifier a consumer app can hardcode to always resolve this template. Optional.",
  "settings.slugPlaceholder": "e.g., invoice-default",
  "settings.dataSource": "Data Source",
  "settings.dataSourcePlaceholder": "Select a data source",
  "settings.pageSize": "Page Size",
  "settings.pageSizeCustom": "Custom",
  "settings.width": "Width",
  "settings.widthPlaceholder": "e.g., 100mm",
  "settings.height": "Height",
  "settings.heightPlaceholder": "e.g., 150mm",
  "settings.orientation": "Orientation",
  "settings.portrait": "Portrait",
  "settings.landscape": "Landscape",
  "settings.margin": "Margin",
  "settings.marginTop": "Top",
  "settings.marginRight": "Right",
  "settings.marginBottom": "Bottom",
  "settings.marginLeft": "Left",
  "settings.unit": "Unit",
  "settings.unlockSides": "Unlock sides",
  "settings.lockSides": "Lock sides equal",
  "settings.toggleUniformMargin": "Toggle uniform margin",
  "settings.availableFields": "Available Fields:",
  "assets.title": "Assets",
  "assets.uploadImage": "Upload image",
  "assets.empty": "No assets yet — upload an image to get started.",
  "assets.idLabel": "Asset ID",
  "assets.idDescription": 'Used to reference this asset in templates, e.g. {{asset "logo"}}',
  "assets.idPlaceholder": "company-logo",
  "assets.idInvalid": "Lowercase letters, numbers, and hyphens only (e.g. company-logo)",
  "assets.upload": "Upload",
  "assets.cancel": "Cancel",
  "assets.insert": "Insert",
  "assets.confirmDelete": "Are you sure you want to delete this asset?",
  "fonts.title": "Fonts",
  "fonts.refresh": "Refresh",
  "fonts.refreshing": "Refreshing...",
  "fonts.intro":
    "Fonts are registered by the host app from a configured directory — drop font files there and hit Refresh to pick up changes.",
  "fonts.empty":
    "No fonts registered — drop font files into the configured directory and hit Refresh.",
  "fonts.faceRegular": "Regular",
  "fonts.faceBold": "Bold",
  "fonts.faceItalic": "Italic",
  "fonts.faceBoldItalic": "Bold Italic",
} as const;

export type GoWeasyLabelKey = keyof typeof goweasyLabelsEn;

/** A complete dictionary. Type your own translation as this to get a compile error for every missing key. */
export type GoWeasyLabels = Record<GoWeasyLabelKey, string>;
