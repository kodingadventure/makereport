import axios, { type AxiosInstance } from "axios";
import type {
  Company,
  CompanyDetail,
  CreateInvoiceInput,
  Invoice,
  InvoiceListResult,
  Payment,
  RenderRequest,
  Template,
  TemplateListResult,
  UpdateInvoiceInput,
} from "../types";

// The example API has no server-side "all rows" or per-company filter, so pages
// that need every invoice (dashboard totals, per-company invoice counts)
// fetch up to this many and derive numbers client-side. Fine at example scale;
// would need a real aggregate/filter endpoint past a few thousand invoices.
export const FETCH_ALL_LIMIT = 1000;

export class ExampleAPI {
  private client: AxiosInstance;

  constructor(baseURL = "/api") {
    this.client = axios.create({
      baseURL,
      headers: { "Content-Type": "application/json" },
    });
  }

  async listCompanies(): Promise<Company[]> {
    const response = await this.client.get<Company[]>("/companies");
    return response.data;
  }

  async getCompany(id: number | string): Promise<CompanyDetail> {
    const response = await this.client.get<CompanyDetail>(`/companies/${id}`);
    return response.data;
  }

  async listInvoices(params?: { skip?: number; limit?: number }): Promise<InvoiceListResult> {
    const response = await this.client.get<InvoiceListResult>("/invoices", { params });
    return response.data;
  }

  async listInvoicesByCompany(companyId: number | string): Promise<Invoice[]> {
    const { items } = await this.listInvoices({ limit: FETCH_ALL_LIMIT });
    return items.filter((invoice) => String(invoice.company_id) === String(companyId));
  }

  async getInvoice(id: number | string): Promise<Invoice> {
    const response = await this.client.get<Invoice>(`/invoices/${id}`);
    return response.data;
  }

  async createInvoice(input: CreateInvoiceInput): Promise<Invoice> {
    const response = await this.client.post<Invoice>("/invoices", input);
    return response.data;
  }

  async updateInvoice(id: number | string, input: UpdateInvoiceInput): Promise<Invoice> {
    const response = await this.client.put<Invoice>(`/invoices/${id}`, input);
    return response.data;
  }

  async deleteInvoice(id: number | string): Promise<void> {
    await this.client.delete(`/invoices/${id}`);
  }

  async listPayments(): Promise<Payment[]> {
    const response = await this.client.get<Payment[]>("/payments");
    return response.data;
  }

  // Templates and rendering live under the makereport designer's own API
  // (mounted at /designer/api by fiberadapter.RegisterRoutes in example/main.go), not
  // this app's /api prefix, so these bypass the shared axios instance's
  // baseURL.
  async listTemplates(): Promise<TemplateListResult> {
    const response = await axios.get<TemplateListResult>("/designer/api/templates");
    return response.data;
  }

  async getTemplate(id: string): Promise<Template> {
    const response = await axios.get<Template>(`/designer/api/templates/${id}`);
    return response.data;
  }

  async renderPreview(request: RenderRequest): Promise<string> {
    const response = await axios.post<{ html: string }>("/designer/api/render/preview", request);
    return response.data.html;
  }

  async renderPdf(request: RenderRequest): Promise<Blob> {
    const response = await axios.post("/designer/api/render/pdf", request, {
      responseType: "blob",
    });
    return response.data;
  }

  async renderPreviewBySlug(slug: string, staticParams?: Record<string, unknown>): Promise<string> {
    const response = await axios.post<{ html: string }>(
      `/designer/api/render/preview-by-slug/${slug}`,
      { staticParams },
    );
    return response.data.html;
  }

  async renderPdfBySlug(slug: string, staticParams?: Record<string, unknown>): Promise<Blob> {
    const response = await axios.post(
      `/designer/api/render/pdf-by-slug/${slug}`,
      { staticParams },
      { responseType: "blob" },
    );
    return response.data;
  }
}

export const api = new ExampleAPI();
