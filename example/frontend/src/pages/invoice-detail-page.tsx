import {
  Alert,
  Button,
  Card,
  Group,
  Modal,
  Skeleton,
  Stack,
  Table,
  Text,
  Title,
} from "@mantine/core";
import { notifications } from "@mantine/notifications";
import { IconEdit, IconPrinter, IconTrash } from "@tabler/icons-react";
import { useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { PrintInvoiceModal } from "../components/print-invoice-modal";
import { StatusBadge } from "../components/status-badge";
import { errorMessage, formatCurrency, formatDate } from "../format";
import { useAsync } from "../hooks/use-async";
import type { Invoice } from "../types";

function InvoiceHeaderCard({ invoice }: { invoice: Invoice }) {
  return (
    <Card withBorder radius="md" padding="lg">
      <Group grow align="flex-start">
        <Stack gap={4}>
          <Text c="dimmed" size="sm">
            Company
          </Text>
          <Text fw={500}>{invoice.company_name}</Text>
        </Stack>
        <Stack gap={4}>
          <Text c="dimmed" size="sm">
            Date
          </Text>
          <Text fw={500}>{formatDate(invoice.date)}</Text>
        </Stack>
        <Stack gap={4}>
          <Text c="dimmed" size="sm">
            Due date
          </Text>
          <Text fw={500}>{formatDate(invoice.due_date)}</Text>
        </Stack>
      </Group>
      {invoice.notes && (
        <Stack gap={4} mt="md">
          <Text c="dimmed" size="sm">
            Notes
          </Text>
          <Text>{invoice.notes}</Text>
        </Stack>
      )}
    </Card>
  );
}

function LineItemsSection({ invoice }: { invoice: Invoice }) {
  if (!invoice.lines || invoice.lines.length === 0) {
    return <EmptyState message="No line items." />;
  }
  return (
    <Table>
      <Table.Thead>
        <Table.Tr>
          <Table.Th>Description</Table.Th>
          <Table.Th>Qty</Table.Th>
          <Table.Th>Unit price</Table.Th>
          <Table.Th>Amount</Table.Th>
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {invoice.lines.map((line) => (
          <Table.Tr key={line.id}>
            <Table.Td>{line.description}</Table.Td>
            <Table.Td>{line.quantity}</Table.Td>
            <Table.Td>{formatCurrency(line.unit_price)}</Table.Td>
            <Table.Td>{formatCurrency(line.amount)}</Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  );
}

function PaymentsSection({ invoice }: { invoice: Invoice }) {
  if (!invoice.payments || invoice.payments.length === 0) {
    return <EmptyState message="No payments recorded." />;
  }
  return (
    <Table>
      <Table.Thead>
        <Table.Tr>
          <Table.Th>Date</Table.Th>
          <Table.Th>Amount</Table.Th>
          <Table.Th>Method</Table.Th>
          <Table.Th>Reference</Table.Th>
        </Table.Tr>
      </Table.Thead>
      <Table.Tbody>
        {invoice.payments.map((payment) => (
          <Table.Tr key={payment.id}>
            <Table.Td>{formatDate(payment.date)}</Table.Td>
            <Table.Td>{formatCurrency(payment.amount)}</Table.Td>
            <Table.Td>{payment.method}</Table.Td>
            <Table.Td>{payment.reference}</Table.Td>
          </Table.Tr>
        ))}
      </Table.Tbody>
    </Table>
  );
}

function InvoiceTotals({ invoice }: { invoice: Invoice }) {
  return (
    <Group justify="flex-end">
      <Stack gap={4} align="flex-end">
        <Text>Subtotal: {formatCurrency(invoice.subtotal)}</Text>
        <Text>
          Tax ({(invoice.tax_rate * 100).toFixed(0)}%): {formatCurrency(invoice.tax_amount)}
        </Text>
        <Text fw={700} size="lg">
          Total: {formatCurrency(invoice.total)}
        </Text>
      </Stack>
    </Group>
  );
}

export function InvoiceDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: invoice, loading, error } = useAsync(() => api.getInvoice(id!), [id]);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [printOpen, setPrintOpen] = useState(false);

  const handleDelete = async () => {
    if (!invoice) return;
    setDeleting(true);
    try {
      await api.deleteInvoice(invoice.id);
      notifications.show({
        title: "Invoice deleted",
        message: `${invoice.number} was deleted.`,
        color: "teal",
      });
      navigate("/invoices");
    } catch (err) {
      notifications.show({
        title: "Failed to delete invoice",
        message: errorMessage(err),
        color: "red",
      });
      setDeleting(false);
      setDeleteOpen(false);
    }
  };

  return (
    <Stack gap="md">
      {error && <Alert color="red">Failed to load invoice: {error.message}</Alert>}
      {loading && <Skeleton height={400} />}

      {!loading && !error && invoice && (
        <>
          <Group justify="space-between">
            <Group>
              <Title order={2}>{invoice.number}</Title>
              <StatusBadge status={invoice.status} />
            </Group>
            <Group>
              <Button
                variant="default"
                leftSection={<IconPrinter size={16} />}
                onClick={() => setPrintOpen(true)}
              >
                Print
              </Button>
              <Button
                variant="default"
                leftSection={<IconEdit size={16} />}
                onClick={() => navigate(`/invoices/${invoice.id}/edit`)}
              >
                Edit
              </Button>
              <Button
                color="red"
                variant="light"
                leftSection={<IconTrash size={16} />}
                onClick={() => setDeleteOpen(true)}
              >
                Delete
              </Button>
            </Group>
          </Group>

          <InvoiceHeaderCard invoice={invoice} />

          <Title order={3}>Line items</Title>
          <LineItemsSection invoice={invoice} />
          <InvoiceTotals invoice={invoice} />

          <Title order={3}>Payments</Title>
          <PaymentsSection invoice={invoice} />

          <Modal opened={deleteOpen} onClose={() => setDeleteOpen(false)} title="Delete invoice">
            <Stack>
              <Text>
                Are you sure you want to delete invoice {invoice.number}? This cannot be undone.
              </Text>
              <Group justify="flex-end">
                <Button variant="default" onClick={() => setDeleteOpen(false)}>
                  Cancel
                </Button>
                <Button color="red" onClick={handleDelete} loading={deleting}>
                  Delete
                </Button>
              </Group>
            </Stack>
          </Modal>

          <PrintInvoiceModal
            opened={printOpen}
            onClose={() => setPrintOpen(false)}
            invoiceId={invoice.id}
            invoiceNumber={invoice.number}
          />
        </>
      )}
    </Stack>
  );
}
