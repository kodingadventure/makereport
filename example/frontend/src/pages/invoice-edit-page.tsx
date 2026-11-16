import { Alert, Skeleton, Stack, Title } from "@mantine/core";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import { InvoiceForm } from "../components/invoice-form";
import { useAsync } from "../hooks/use-async";

export function InvoiceEditPage() {
  const { id } = useParams<{ id: string }>();
  const { data: invoice, loading, error } = useAsync(() => api.getInvoice(id!), [id]);

  return (
    <Stack gap="md">
      <Title order={2}>Edit Invoice{invoice ? ` — ${invoice.number}` : ""}</Title>
      {error && <Alert color="red">Failed to load invoice: {error.message}</Alert>}
      {loading && <Skeleton height={400} />}
      {!loading && !error && invoice && <InvoiceForm invoice={invoice} />}
    </Stack>
  );
}
