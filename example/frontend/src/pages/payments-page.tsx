import { Alert, Skeleton, Stack, Table, Title } from "@mantine/core";
import { api } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { formatCurrency, formatDate } from "../format";
import { useAsync } from "../hooks/use-async";

export function PaymentsPage() {
  const { data: payments, loading, error } = useAsync(() => api.listPayments(), []);

  return (
    <Stack gap="md">
      <Title order={2}>Payments</Title>

      {error && <Alert color="red">Failed to load payments: {error.message}</Alert>}

      {loading && <Skeleton height={200} />}

      {!loading && !error && payments && payments.length === 0 && (
        <EmptyState message="No payments recorded yet." />
      )}

      {!loading && !error && payments && payments.length > 0 && (
        <Table highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Date</Table.Th>
              <Table.Th>Invoice</Table.Th>
              <Table.Th>Amount</Table.Th>
              <Table.Th>Method</Table.Th>
              <Table.Th>Reference</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {payments.map((payment) => (
              <Table.Tr key={payment.id}>
                <Table.Td>{formatDate(payment.date)}</Table.Td>
                <Table.Td>{payment.invoice_number}</Table.Td>
                <Table.Td>{formatCurrency(payment.amount)}</Table.Td>
                <Table.Td>{payment.method}</Table.Td>
                <Table.Td>{payment.reference}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}
