import { Alert, Card, Group, Skeleton, Stack, Table, Text, Title } from "@mantine/core";
import { useParams } from "react-router-dom";
import { api } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { StatusBadge } from "../components/status-badge";
import { formatCurrency, formatDate } from "../format";
import { useAsync } from "../hooks/use-async";
import type { CompanyDetail, Invoice } from "../types";

interface CompanyDetailData {
  company: CompanyDetail;
  invoices: Invoice[];
}

export function CompanyDetailPage() {
  const { id } = useParams<{ id: string }>();

  const { data, loading, error } = useAsync<CompanyDetailData>(async () => {
    const [company, invoices] = await Promise.all([
      api.getCompany(id!),
      api.listInvoicesByCompany(id!),
    ]);
    return { company, invoices };
  }, [id]);

  return (
    <Stack gap="md">
      <Title order={2}>{data?.company.name ?? "Company"}</Title>

      {error && <Alert color="red">Failed to load company: {error.message}</Alert>}

      {loading && <Skeleton height={300} />}

      {!loading && !error && data && (
        <>
          <Card withBorder radius="md" padding="lg">
            <Stack gap="xs">
              <Group justify="space-between">
                <Text fw={500}>Email</Text>
                <Text>{data.company.email}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={500}>Phone</Text>
                <Text>{data.company.phone}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={500}>Address</Text>
                <Text>{data.company.address}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={500}>Tax ID</Text>
                <Text>{data.company.tax_id}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={500}>Invoices</Text>
                <Text>{data.company.invoice_count}</Text>
              </Group>
            </Stack>
          </Card>

          <Title order={3}>Invoices</Title>
          {data.invoices.length === 0 && <EmptyState message="No invoices for this company." />}
          {data.invoices.length > 0 && (
            <Table highlightOnHover>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Number</Table.Th>
                  <Table.Th>Date</Table.Th>
                  <Table.Th>Due Date</Table.Th>
                  <Table.Th>Status</Table.Th>
                  <Table.Th>Total</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {data.invoices.map((invoice) => (
                  <Table.Tr key={invoice.id}>
                    <Table.Td>{invoice.number}</Table.Td>
                    <Table.Td>{formatDate(invoice.date)}</Table.Td>
                    <Table.Td>{formatDate(invoice.due_date)}</Table.Td>
                    <Table.Td>
                      <StatusBadge status={invoice.status} />
                    </Table.Td>
                    <Table.Td>{formatCurrency(invoice.total)}</Table.Td>
                  </Table.Tr>
                ))}
              </Table.Tbody>
            </Table>
          )}
        </>
      )}
    </Stack>
  );
}
