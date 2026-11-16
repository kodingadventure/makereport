import { Alert, Card, Group, SimpleGrid, Skeleton, Stack, Table, Text, Title } from "@mantine/core";
import { IconAlertTriangle, IconCash, IconReceipt2 } from "@tabler/icons-react";
import { Link } from "react-router-dom";
import { api, FETCH_ALL_LIMIT } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { StatusBadge } from "../components/status-badge";
import { formatCurrency, formatDate } from "../format";
import { useAsync } from "../hooks/use-async";
import type { Invoice } from "../types";

interface DashboardSummary {
  totalInvoices: number;
  totalRevenue: number;
  overdueCount: number;
  recentInvoices: Invoice[];
}

async function loadSummary(): Promise<DashboardSummary> {
  const { total, items } = await api.listInvoices({ limit: FETCH_ALL_LIMIT });

  const totalRevenue = items
    .filter((invoice) => invoice.status === "paid")
    .reduce((sum, invoice) => sum + invoice.total, 0);
  const overdueCount = items.filter((invoice) => invoice.status === "overdue").length;
  const recentInvoices = [...items].sort((a, b) => b.date.localeCompare(a.date)).slice(0, 5);

  return { totalInvoices: total, totalRevenue, overdueCount, recentInvoices };
}

function StatCard({
  icon: Icon,
  label,
  value,
  color,
}: {
  icon: typeof IconReceipt2;
  label: string;
  value: string;
  color: string;
}) {
  return (
    <Card withBorder radius="md" padding="lg">
      <Group justify="space-between">
        <Stack gap={0}>
          <Text c="dimmed" size="sm">
            {label}
          </Text>
          <Text fw={700} size="xl">
            {value}
          </Text>
        </Stack>
        <Icon size={32} color={`var(--mantine-color-${color}-6)`} />
      </Group>
    </Card>
  );
}

export function DashboardPage() {
  const { data, loading, error } = useAsync(loadSummary, []);

  return (
    <Stack gap="md">
      <Title order={2}>Dashboard</Title>

      {error && <Alert color="red">Failed to load dashboard: {error.message}</Alert>}

      {loading && <Skeleton height={120} />}

      {!loading && !error && data && (
        <>
          <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }}>
            <StatCard
              icon={IconReceipt2}
              label="Total Invoices"
              value={String(data.totalInvoices)}
              color="blue"
            />
            <StatCard
              icon={IconCash}
              label="Total Revenue (paid)"
              value={formatCurrency(data.totalRevenue)}
              color="green"
            />
            <StatCard
              icon={IconAlertTriangle}
              label="Overdue Invoices"
              value={String(data.overdueCount)}
              color="red"
            />
          </SimpleGrid>

          <Title order={3}>Recent Invoices</Title>
          {data.recentInvoices.length === 0 && <EmptyState message="No invoices yet." />}
          {data.recentInvoices.length > 0 && (
            <Table highlightOnHover>
              <Table.Thead>
                <Table.Tr>
                  <Table.Th>Number</Table.Th>
                  <Table.Th>Company</Table.Th>
                  <Table.Th>Date</Table.Th>
                  <Table.Th>Status</Table.Th>
                  <Table.Th>Total</Table.Th>
                </Table.Tr>
              </Table.Thead>
              <Table.Tbody>
                {data.recentInvoices.map((invoice) => (
                  <Table.Tr key={invoice.id}>
                    <Table.Td>
                      <Link to={`/invoices/${invoice.id}`}>{invoice.number}</Link>
                    </Table.Td>
                    <Table.Td>{invoice.company_name}</Table.Td>
                    <Table.Td>{formatDate(invoice.date)}</Table.Td>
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
