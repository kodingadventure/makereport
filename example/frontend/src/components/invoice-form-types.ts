import type { InvoiceStatus } from "../types";

export interface LineFormValues {
  description: string;
  quantity: number;
  unit_price: number;
}

export interface InvoiceFormValues {
  company_id: number | null;
  date: string | null;
  due_date: string | null;
  status: InvoiceStatus;
  notes: string;
  lines: LineFormValues[];
}
