// Domain types mirroring the Go API (models.go in the repo root). Keep JSON
// field names in sync with the Go tags.

export interface PageSettings {
  size?: string; // A3 | A4 | A5 | Letter | Legal | Custom
  orientation?: string; // portrait | landscape
  margin?: string; // CSS shorthand, e.g. "20mm 15mm"
  width?: string; // only for size=Custom
  height?: string; // only for size=Custom
}

export interface DocumentFontSettings {
  fontId?: string;
  fontSize?: string;
  fontWeight?: string;
  fontStyle?: string;
  textDecoration?: string;
  color?: string;
}

export interface LayoutConfig {
  page?: PageSettings;
  font?: DocumentFontSettings;
  // CSS margin shorthand setting the header/footer's margin as an absolute
  // distance from the physical page edge (e.g. "0" is flush against the
  // page edge, a value equal to the page margin reproduces the default).
  // Empty/undefined means inherit the page margin.
  headerMargin?: string;
  footerMargin?: string;
  // When true the template drops makereport's built-in CSS for tables, .row,
  // .column, .section, .field and hr, so it can style everything itself.
  // Absent means the built-in styles stay on.
  disableBuiltInStyles?: boolean;
}

export interface ReportConfig {
  rawHTML?: string;
  rawCSS?: string;
  rawHeaderHTML?: string;
  rawFooterHTML?: string;
  layout: LayoutConfig;
  // Data source parameters only the designer sends: to read fields, preview and
  // download a PDF. Absent when there are none.
  sampleParams?: Record<string, unknown>;
}

export interface SchemaNode {
  path: string;
  type: string; // object | array | string | number | boolean | null
  children?: SchemaNode[];
}

export interface DataSourceConfig {
  type: string;
  staticParams: Record<string, unknown>;
}

export type ParamType = "text" | "number" | "boolean";

// A parameter a data source says it reads.
export interface DataSourceParam {
  name: string;
  type: ParamType;
}

// Declared parameters by data source name; a source that declares none is absent.
export type DeclaredParams = Record<string, DataSourceParam[]>;

export interface DataSourceList {
  names: string[];
  params: DeclaredParams;
}

export interface Template {
  id: string;
  name: string;
  description: string;
  // Optional, human-chosen, stable identifier a consumer app can hardcode to
  // always resolve this template. Empty string is valid and non-unique; a
  // non-empty slug must be unique across all templates.
  slug: string;
  dataSource: DataSourceConfig;
  config: ReportConfig;
  createdAt: string;
  updatedAt: string;
}

export interface CreateTemplateRequest {
  name: string;
  description: string;
  slug?: string;
  dataSource: DataSourceConfig;
  config: ReportConfig;
}

export interface UpdateTemplateRequest {
  name?: string;
  description?: string;
  slug?: string;
  dataSource?: DataSourceConfig;
  config?: ReportConfig;
}

export interface TestDataSourceResponse {
  success: boolean;
  sampleData: Record<string, unknown>[] | Record<string, unknown>;
  schemaTree: SchemaNode[];
  error?: string;
}

export interface RenderRequest {
  config: ReportConfig;
  data?: unknown;
  dataSource?: DataSourceConfig;
}

export interface PreviewResponse {
  html: string;
  unresolvedFields?: string[];
  blockedUrls?: string[];
  error?: string;
}

export interface ValidateExpressionResponse {
  valid: boolean;
  error?: string;
}

export interface Asset {
  id: string;
  name: string;
  mimeType: string;
  size: number;
  width?: number;
  height?: number;
}

export interface Font {
  id: string;
  family: string;
  regular?: string;
  // CSS font-weight range (e.g. "100 900") when `regular` is a variable font
  // file — lets font-weight:600 etc. use the font's own interpolated weight
  // instead of a synthesized bold. Absent for a static face.
  regularWeightRange?: string;
  bold?: string;
  italic?: string;
  // Mirrors regularWeightRange for the italic face.
  italicWeightRange?: string;
  boldItalic?: string;
}

export function emptyConfig(): ReportConfig {
  return {
    rawHTML: "",
    rawCSS: "",
    rawHeaderHTML: "",
    rawFooterHTML: "",
    layout: {
      page: { size: "A4", orientation: "portrait", margin: "20mm 15mm" },
    },
  };
}
