import {
  Alert,
  Button,
  Card,
  Group,
  SimpleGrid,
  Skeleton,
  Stack,
  Text,
  Title,
} from "@mantine/core";
import { Link } from "react-router-dom";
import { api } from "../api/client";
import { EmptyState } from "../components/empty-state";
import { useAsync } from "../hooks/use-async";

export function TemplatesPage() {
  const { data, loading, error } = useAsync(() => api.listTemplates(), []);
  const templates = data?.data ?? [];

  return (
    <Stack gap="md">
      <Title order={2}>Templates</Title>

      {error && <Alert color="red">Failed to load templates: {error.message}</Alert>}

      {loading && <Skeleton height={200} />}

      {!loading && !error && templates.length === 0 && <EmptyState message="No templates yet." />}

      {!loading && !error && templates.length > 0 && (
        <SimpleGrid cols={{ base: 1, sm: 2, lg: 3 }}>
          {templates.map((template) => (
            <Card key={template.id} withBorder radius="md" padding="lg">
              <Stack gap="xs" h="100%">
                <Text fw={600}>{template.name}</Text>
                <Text c="dimmed" size="sm" lineClamp={3}>
                  {template.description || "No description"}
                </Text>
                <Text size="sm">Data source: {template.dataSource?.type || "none"}</Text>
                <Group mt="auto" justify="flex-end">
                  <Button
                    component={Link}
                    to={`/templates/designer/${template.id}`}
                    state={{ from: "/templates" }}
                    variant="light"
                  >
                    Open in Designer
                  </Button>
                </Group>
              </Stack>
            </Card>
          ))}
        </SimpleGrid>
      )}
    </Stack>
  );
}
