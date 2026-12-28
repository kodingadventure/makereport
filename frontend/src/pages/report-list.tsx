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
import { useEffect, useState } from "react";
import ConfirmDialog from "../components/confirm-dialog";
import { useTemplates } from "../hooks/use-reports";
import { useLabels } from "../i18n/labels";
import { Template } from "../types";

interface ReportListProps {
  onSelect: (_template: Template) => void;
  onCreate: () => void;
}

export default function ReportList({ onSelect, onCreate }: ReportListProps) {
  const {
    templates,
    loading,
    error,
    listTemplates,
    hasMore,
    loadingMore,
    loadMoreError,
    loadMore,
    deleteTemplate,
  } = useTemplates();
  const { t, formatDate } = useLabels();

  useEffect(() => {
    listTemplates().catch(() => {});
  }, [listTemplates]);

  const [pendingDelete, setPendingDelete] = useState<Template | null>(null);

  const handleConfirmDelete = async () => {
    const target = pendingDelete;
    if (!target) return;
    // Close first: deleteTemplate sets `loading`, which swaps the table for a
    // loader and would unmount the dialog mid-flight.
    setPendingDelete(null);
    try {
      await deleteTemplate(target.id);
    } catch {
      // Error is handled by the template hook
    }
  };

  if (loading) {
    return (
      <Center>
        <Stack align="center" gap="md">
          <Loader />
          <Text>{t("list.loading")}</Text>
        </Stack>
      </Center>
    );
  }

  if (error) {
    return (
      <Card withBorder p="lg" bg="var(--mantine-color-red-0)">
        <Stack gap="md">
          <Text fw={700} c="red">
            {t("list.errorTitle")}
          </Text>
          <Text size="sm">{error}</Text>
          <Button onClick={() => listTemplates()}>{t("list.tryAgain")}</Button>
        </Stack>
      </Card>
    );
  }

  if (templates.length === 0 && !hasMore) {
    return (
      <Card withBorder p="lg">
        <Stack align="center" gap="md">
          <Text c="dimmed">{t("list.empty")}</Text>
          <Button onClick={onCreate}>{t("list.createFirst")}</Button>
        </Stack>
      </Card>
    );
  }

  return (
    <Stack gap="md">
      <Table striped highlightOnHover>
        <Table.Thead>
          <Table.Tr>
            <Table.Th>{t("list.colName")}</Table.Th>
            <Table.Th>{t("list.colDescription")}</Table.Th>
            <Table.Th>{t("list.colDataSource")}</Table.Th>
            <Table.Th>{t("list.colCreated")}</Table.Th>
            <Table.Th>{t("list.colActions")}</Table.Th>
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
              <Table.Td>{formatDate(template.createdAt)}</Table.Td>
              <Table.Td>
                <Group gap="xs" justify="flex-end" wrap="nowrap">
                  <ActionIcon
                    variant="light"
                    color="blue"
                    onClick={() => onSelect(template)}
                    title={t("list.edit")}
                  >
                    <IconEdit size={18} />
                  </ActionIcon>
                  <ActionIcon
                    variant="light"
                    color="red"
                    onClick={() => setPendingDelete(template)}
                    title={t("list.delete")}
                  >
                    <IconTrash size={18} />
                  </ActionIcon>
                </Group>
              </Table.Td>
            </Table.Tr>
          ))}
        </Table.Tbody>
      </Table>
      {loadMoreError && (
        <Text size="sm" c="red" role="alert">
          {loadMoreError}
        </Text>
      )}
      {hasMore && (
        <Center>
          <Button variant="light" onClick={loadMore} loading={loadingMore}>
            {t("list.showMore")}
          </Button>
        </Center>
      )}
      <ConfirmDialog
        opened={pendingDelete !== null}
        title={t("list.deleteTitle", { name: pendingDelete?.name ?? "" })}
        message={t("list.confirmDelete")}
        confirmLabel={t("list.delete")}
        cancelLabel={t("list.cancel")}
        onConfirm={handleConfirmDelete}
        onCancel={() => setPendingDelete(null)}
      />
    </Stack>
  );
}
