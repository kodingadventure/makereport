import { Stack, Title } from "@mantine/core";
import { InvoiceForm } from "../components/invoice-form";

export function InvoiceNewPage() {
  return (
    <Stack gap="md">
      <Title order={2}>New Invoice</Title>
      <InvoiceForm />
    </Stack>
  );
}
