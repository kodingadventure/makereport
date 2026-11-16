import { Alert, Skeleton, Stack, Table, Title } from "@mantine/core";
import { useNavigate } from "react-router-dom";
import { api, FETCH_ALL_LIMIT } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { useAsync } from "../hooks/use-async";
import type { Company } from "../types";

interface CompanyRow extends Company {
  invoiceCount: number;
}

async function loadCompanyRows(): Promise<CompanyRow[]> {
  const [companies, { items: invoices }] = await Promise.all([
    api.listCompanies(),
    api.listInvoices({ limit: FETCH_ALL_LIMIT }),
  ]);

  const counts = new Map<number, number>();
  for (const invoice of invoices) {
    counts.set(invoice.company_id, (counts.get(invoice.company_id) ?? 0) + 1);
  }

  return companies.map((company) => ({ ...company, invoiceCount: counts.get(company.id) ?? 0 }));
}

export function CompaniesPage() {
  const navigate = useNavigate();
  const { data: rows, loading, error } = useAsync(loadCompanyRows, []);

  return (
    <Stack gap="md">
      <Title order={2}>Companies</Title>

      {error && <Alert color="red">Failed to load companies: {error.message}</Alert>}

      {loading && <Skeleton height={200} />}

      {!loading && !error && rows && rows.length === 0 && (
        <EmptyState message="No companies yet." />
      )}

      {!loading && !error && rows && rows.length > 0 && (
        <Table highlightOnHover>
          <Table.Thead>
            <Table.Tr>
              <Table.Th>Name</Table.Th>
              <Table.Th>Email</Table.Th>
              <Table.Th>Phone</Table.Th>
              <Table.Th>Invoices</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>
            {rows.map((company) => (
              <Table.Tr
                key={company.id}
                onClick={() => navigate(`/companies/${company.id}`)}
                style={{ cursor: "pointer" }}
              >
                <Table.Td>{company.name}</Table.Td>
                <Table.Td>{company.email}</Table.Td>
                <Table.Td>{company.phone}</Table.Td>
                <Table.Td>{company.invoiceCount}</Table.Td>
              </Table.Tr>
            ))}
          </Table.Tbody>
        </Table>
      )}
    </Stack>
  );
}
