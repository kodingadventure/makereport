import { Button, Group, Select, Stack, Textarea } from "@mantine/core";
import { DateInput } from "@mantine/dates";
import { useForm, type UseFormReturnType } from "@mantine/form";
import { notifications } from "@mantine/notifications";
import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { errorMessage } from "../format";
import { useAsync } from "../hooks/use-async";
import { STATUS_OPTIONS } from "../status-options";
import type { Invoice } from "../types";
import type { InvoiceFormValues, LineFormValues } from "./invoice-form-types";
import { LineItemsTable } from "./invoice-line-items-table";

const emptyLine: LineFormValues = { description: "", quantity: 1, unit_price: 0 };

function toFormValues(invoice?: Invoice): InvoiceFormValues {
  if (!invoice) {
    return {
      company_id: null,
      date: null,
      due_date: null,
      status: "draft",
      notes: "",
      lines: [{ ...emptyLine }],
    };
  }
  return {
    company_id: invoice.company_id,
    date: invoice.date,
    due_date: invoice.due_date,
    status: invoice.status,
    notes: invoice.notes,
    lines:
      invoice.lines && invoice.lines.length > 0
        ? invoice.lines.map((line) => ({
            description: line.description,
            quantity: line.quantity,
            unit_price: line.unit_price,
          }))
        : [{ ...emptyLine }],
  };
}

function validateDueDate(value: string | null, values: InvoiceFormValues): string | null {
  if (!value) return "Due date is required";
  if (values.date && value < values.date) {
    return "Due date must be on or after the invoice date";
  }
  return null;
}

const invoiceValidation = {
  company_id: (value: number | null) => (value ? null : "Company is required"),
  date: (value: string | null) => (value ? null : "Date is required"),
  due_date: validateDueDate,
  lines: {
    description: (value: string) => (value.trim() ? null : "Description is required"),
    quantity: (value: number) => (value > 0 ? null : "Quantity must be positive"),
    unit_price: (value: number) => (value >= 0 ? null : "Unit price must be positive"),
  },
};

function InvoiceHeaderFields({
  form,
  isEdit,
  companies,
}: {
  form: UseFormReturnType<InvoiceFormValues>;
  isEdit: boolean;
  companies: Array<{ id: number; name: string }> | null;
}) {
  return (
    <>
      <Group grow align="flex-start">
        <Select
          label="Company"
          placeholder="Select a company"
          data={(companies ?? []).map((company) => ({
            value: String(company.id),
            label: company.name,
          }))}
          value={form.values.company_id !== null ? String(form.values.company_id) : null}
          onChange={(value) => form.setFieldValue("company_id", value ? Number(value) : null)}
          error={form.errors.company_id}
          searchable
          required
        />
        {isEdit && (
          <Select label="Status" data={STATUS_OPTIONS} {...form.getInputProps("status")} />
        )}
      </Group>

      <Group grow align="flex-start">
        <DateInput
          label="Date"
          value={form.values.date}
          onChange={(value) => form.setFieldValue("date", value)}
          error={form.errors.date}
          required
        />
        <DateInput
          label="Due date"
          value={form.values.due_date}
          onChange={(value) => form.setFieldValue("due_date", value)}
          error={form.errors.due_date}
          required
        />
      </Group>
    </>
  );
}

async function submitInvoice(
  values: InvoiceFormValues,
  invoice: Invoice | undefined,
  navigate: (path: string) => void,
): Promise<void> {
  const payload = {
    company_id: values.company_id!,
    date: values.date!,
    due_date: values.due_date!,
    notes: values.notes,
    lines: values.lines.map((line) => ({
      description: line.description,
      quantity: line.quantity,
      unit_price: line.unit_price,
    })),
  };

  if (invoice) {
    await api.updateInvoice(invoice.id, {
      ...payload,
      number: invoice.number,
      status: values.status,
    });
    notifications.show({
      title: "Invoice updated",
      message: `${invoice.number} was updated.`,
      color: "teal",
    });
  } else {
    const created = await api.createInvoice(payload);
    notifications.show({
      title: "Invoice created",
      message: `${created.number} was created.`,
      color: "teal",
    });
  }
  navigate("/invoices");
}

export function InvoiceForm({ invoice }: { invoice?: Invoice }) {
  const isEdit = Boolean(invoice);
  const navigate = useNavigate();
  const [submitting, setSubmitting] = useState(false);
  const { data: companies } = useAsync(() => api.listCompanies(), []);

  const form = useForm<InvoiceFormValues>({
    initialValues: toFormValues(invoice),
    validate: invoiceValidation,
  });

  const handleSubmit = form.onSubmit(async (values) => {
    setSubmitting(true);
    try {
      await submitInvoice(values, invoice, navigate);
    } catch (err) {
      notifications.show({
        title: isEdit ? "Failed to update invoice" : "Failed to create invoice",
        message: errorMessage(err),
        color: "red",
      });
    } finally {
      setSubmitting(false);
    }
  });

  return (
    <form onSubmit={handleSubmit}>
      <Stack gap="md">
        <InvoiceHeaderFields form={form} isEdit={isEdit} companies={companies} />

        <LineItemsTable form={form} />

        <Textarea label="Notes" minRows={3} {...form.getInputProps("notes")} />

        <Group justify="flex-end">
          <Button variant="default" type="button" onClick={() => navigate(-1)}>
            Cancel
          </Button>
          <Button type="submit" loading={submitting}>
            {isEdit ? "Save changes" : "Create invoice"}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
