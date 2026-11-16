import { Alert, Button, Group, Select, Skeleton, Stack, Table, Title } from "@mantine/core";
import { IconPlus } from "@tabler/icons-react";
import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api, FETCH_ALL_LIMIT } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { StatusBadge } from "../components/status-badge";
import { formatCurrency, formatDate } from "../format";
import { useAsync } from "../hooks/use-async";
import { STATUS_OPTIONS } from "../status-options";
import type { Invoice } from "../types";

type SortKey = "number" | "company_name" | "date" | "due_date" | "status" | "total";
type SortDirection = "asc" | "desc";

const statusFilterOptions = [{ value: "all", label: "All statuses" }, ...STATUS_OPTIONS];

const columns: { key: SortKey; label: string }[] = [
  { key: "number", label: "Number" },
  { key: "company_name", label: "Company" },
  { key: "date", label: "Date" },
  { key: "due_date", label: "Due date" },
  { key: "status", label: "Status" },
  { key: "total", label: "Total" },
];

function sortInvoices(items: Invoice[], key: SortKey, direction: SortDirection): Invoice[] {
  const sign = direction === "asc" ? 1 : -1;
  return [...items].sort((a, b) => {
    const aValue = a[key] ?? "";
    const bValue = b[key] ?? "";
    if (aValue < bValue) return -1 * sign;
    if (aValue > bValue) return 1 * sign;
    return 0;
  });
}

export function InvoicesPage() {
  const navigate = useNavigate();
  const { data, loading, error } = useAsync(() => api.listInvoices({ limit: FETCH_ALL_LIMIT }), []);
  const [statusFilter, setStatusFilter] = useState("all");
  const [sortKey, setSortKey] = useState<SortKey>("date");
  const [sortDirection, setSortDirection] = useState<SortDirection>("desc");

  const rows = useMemo(() => {
    const items = data?.items ?? [];
    const filtered =
      statusFilter === "all" ? items : items.filter((i) => i.status === statusFilter);
    return sortInvoices(filtered, sortKey, sortDirection);
  }, [data, statusFilter, sortKey, sortDirection]);

  const toggleSort = (key: SortKey) => {
    if (key === sortKey) {
      setSortDirection((direction) => (direction === "asc" ? "desc" : "asc"));
    } else {
      setSortKey(key);
      setSortDirection("asc");
    }
  };

  return (
    <Stack gap="md">
      <Group justify="space-between">
        <Title order={2}>Invoices</Title>
        <Button leftSection={<IconPlus size={16} />} onClick={() => navigate("/invoices/new")}>
          New Invoice
        </Button>
      </Group>

      <Select
        label="Filter by status"
        data={statusFilterOptions}
        value={statusFilter}
        onChange={(value) => setStatusFilter(value ?? "all")}
        w={220}
      />

      {error && <Alert color="red">Failed to load invoices: {error.message}</Alert>}

      {loading && <Skeleton height={300} />}

      {!loading && !error && rows.length === 0 && <EmptyState message="No invoices found." />}

      {!loading && !error && rows.length > 0 && (
        <Table highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              {columns.map((col) => (
                <Table.Th
                  key={col.key}
                  onClick={() => toggleSort(col.key)}
                  style={{ cursor: "pointer" }}
                >
                  {col.label}
                  {sortKey === col.key ? (sortDirection === "asc" ? " ↑" : " ↓") : ""}
                </Table.Th>
              ))}
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((invoice) => (
              <Table.Tr
                key={invoice.id}
                onClick={() => navigate(`/invoices/${invoice.id}`)}
                style={{ cursor: "pointer" }}
              >
                <Table.Td>{invoice.number}</Table.Td>
                <Table.Td>{invoice.company_name}</Table.Td>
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
    </Stack>
  );
}
