export interface Company {
  id: number;
  name: string;
  email: string;
  address: string;
  phone: string;
  tax_id: string;
  created_at: string;
  updated_at: string;
}

export interface CompanyDetail extends Company {
  invoice_count: number;
}

export type InvoiceStatus = "draft" | "sent" | "paid" | "overdue";

export interface InvoiceLine {
  id: number;
  invoice_id: number;
  description: string;
  quantity: number;
  unit_price: number;
  amount: number;
}

export interface Payment {
  id: number;
  invoice_id: number;
  invoice_number?: string;
  date: string;
  amount: number;
  method: string;
  reference: string;
  created_at: string;
}

export interface Invoice {
  id: number;
  company_id: number;
  company_name?: string;
  number: string;
  date: string;
  due_date: string;
  status: InvoiceStatus;
  subtotal: number;
  tax_rate: number;
  tax_amount: number;
  total: number;
  notes: string;
  created_at: string;
  updated_at: string;
  lines?: InvoiceLine[];
  payments?: Payment[];
}

export interface InvoiceListResult {
  total: number;
  items: Invoice[];
}

export interface InvoiceLineInput {
  description: string;
  quantity: number;
  unit_price: number;
}

export interface CreateInvoiceInput {
  company_id: number;
  date: string;
  due_date: string;
  notes: string;
  lines: InvoiceLineInput[];
}

export interface UpdateInvoiceInput extends CreateInvoiceInput {
  number: string;
  status: InvoiceStatus;
}

export interface DataSourceConfig {
  type: string;
  staticParams?: Record<string, unknown>;
}

export interface Template {
  id: string;
  name: string;
  description: string;
  slug: string;
  dataSource: DataSourceConfig;
  config: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
}

export interface TemplateListResult {
  data: Template[];
  skip: number;
  limit: number;
}

// Body for makereport's render endpoints — config and dataSource are passed
// through opaquely, never interpreted by the example app.
export interface RenderRequest {
  config: Record<string, unknown>;
  dataSource: DataSourceConfig;
}
