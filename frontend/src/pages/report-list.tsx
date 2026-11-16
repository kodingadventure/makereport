import {
  ActionIcon,
  Badge,
  Button,
  Card,
  Center,
  Group,
  Loader,
  Stack,
  Table,
  Text,
} from "@mantine/core";
import { IconEdit, IconTrash } from "@tabler/icons-react";
import { useEffect } from "react";
import { useTemplates } from "../hooks/use-reports";
import { Template } from "../types";

interface ReportListProps {
  onSelect: (_template: Template) => void;
  onCreate: () => void;
}

export default function ReportList({ onSelect, onCreate }: ReportListProps) {
  const { templates, loading, error, listTemplates, deleteTemplate } = useTemplates();

  useEffect(() => {
    listTemplates(0, 50).catch(() => {});
  }, [listTemplates]);

  const handleDelete = async (id: string) => {
    if (window.confirm("Are you sure you want to delete this report?")) {
      try {
        await deleteTemplate(id);
      } catch {
        // Error is handled by the template hook
      }
    }
  };

  if (loading) {
    return (
      <Center>
        <Stack align="center" gap="md">
          <Loader />
          <Text>Loading reports...</Text>
        </Stack>
      </Center>
    );
  }

  if (error) {
    return (
      <Card withBorder p="lg" bg="var(--mantine-color-red-0)">
        <Stack gap="md">
          <Text fw={700} c="red">
            Error Loading Reports
          </Text>
          <Text size="sm">{error}</Text>
          <Button onClick={() => listTemplates(0, 50)}>Try Again</Button>
        </Stack>
      </Card>
    );
  }

  if (templates.length === 0) {
    return (
      <Card withBorder p="lg">
        <Stack align="center" gap="md">
          <Text c="dimmed">No reports found</Text>
          <Button onClick={onCreate}>Create your first report</Button>
        </Stack>
      </Card>
    );
  }

  return (
    <Stack gap="md">
      <Table striped highlightOnHover>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>Name</Table.Th>
            <Table.Th>Description</Table.Th>
            <Table.Th>Data Source</Table.Th>
            <Table.Th>Created</Table.Th>
            <Table.Th>Actions</Table.Th>
          </Table.Tr>
        </Table.Thead>
        <Table.Tbody>
          {templates.map((template: Template) => (
            <Table.Tr key={template.id}>
              <Table.Td fw={500}>{template.name}</Table.Td>
              <Table.Td>{template.description || "-"}</Table.Td>
              <Table.Td>
                {template.dataSource.type ? (
                  <Badge size="sm" variant="light">
                    {template.dataSource.type}
                  </Badge>
                ) : (
                  "-"
                )}
              </Table.Td>
              <Table.Td>{new Date(template.createdAt).toLocaleDateString()}</Table.Td>
              <Table.Td>
                <Group gap="xs" justify="flex-end">
                  <ActionIcon
                    variant="light"
                    color="blue"
                    onClick={() => onSelect(template)}
                    title="Edit"
                  >
                    <IconEdit size={18} />
                  </ActionIcon>
                  <ActionIcon
                    variant="light"
                    color="red"
                    onClick={() => handleDelete(template.id)}
                    title="Delete"
                  >
                    <IconTrash size={18} />
                  </ActionIcon>
                </Group>
              </Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
    </Stack>
  );
}
