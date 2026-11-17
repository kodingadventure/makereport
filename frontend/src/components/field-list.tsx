import { Badge, Code, Group, Paper, Stack, Text } from "@mantine/core";
import { Field } from "../types";
import { useLabels } from "../i18n/labels";

interface FieldListProps {
  fields: Field[];
}

export default function FieldList({ fields }: FieldListProps) {
  const { t } = useLabels();
  if (fields.length === 0) return null;

  return (
    <div>
      <Text fw={600} mb="xs" size="sm">
        {t("settings.availableFields")}
      </Text>
      <Stack gap={4}>
        {fields.map((field) => (
          <Paper key={field.name} p="xs" bg="var(--mantine-color-default)" radius="xs">
            <Group justify="space-between">
              <Text size="sm" fw={500}>
                {field.label}
              </Text>
              <Badge size="xs">{field.type}</Badge>
            </Group>
            <Code>{`{{${field.name}}}`}</Code>
          </Paper>
        ))}
      </Stack>
    </div>
  );
}
