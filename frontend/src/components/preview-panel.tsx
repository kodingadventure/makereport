import { Alert, Button, Card, Group, List, Stack, Text } from "@mantine/core";
import { IconAlertTriangle, IconRefresh } from "@tabler/icons-react";
import { useState } from "react";
import { usePart } from "../host/parts";

interface PreviewPanelProps {
  previewHtml: string | null;
  unresolvedFields?: string[];
  blockedUrls?: string[];
  onRefresh?: () => void;
  refreshing?: boolean;
}

// Renders the server-produced HTML inside a sandboxed iframe. The sandbox
// attribute (no allow-scripts, no allow-same-origin) isolates template content
// from the designer app — never use dangerouslySetInnerHTML for previews.
export default function PreviewPanel({
  previewHtml,
  unresolvedFields = [],
  blockedUrls = [],
  onRefresh,
  refreshing,
}: PreviewPanelProps) {
  // Each dismissal remembers the list it applied to, so a fresh preview render
  // (a new list) re-shows the warning even if the author dismissed the last one.
  const [dismissedFor, setDismissedFor] = useState<string[] | null>(null);
  const [blockedDismissedFor, setBlockedDismissedFor] = useState<string[] | null>(null);
  const part = usePart("previewPanel");
  const dismissed = dismissedFor === unresolvedFields;
  const blockedDismissed = blockedDismissedFor === blockedUrls;

  const refreshRow = onRefresh && (
    <Group justify="flex-end">
      <Button
        variant="light"
        size="xs"
        leftSection={<IconRefresh size={14} />}
        onClick={onRefresh}
        loading={refreshing}
      >
        Refresh
      </Button>
    </Group>
  );

  if (!previewHtml) {
    return (
      <Stack gap="md" className={part.className} style={part.style}>
        {refreshRow}
        <Card withBorder p="md">
          <Text c="dimmed" ta="center" py="xl">
            Click Refresh to render the preview
          </Text>
        </Card>
      </Stack>
    );
  }

  return (
    <Stack gap="md" className={part.className} style={part.style}>
      {refreshRow}
      {unresolvedFields.length > 0 && !dismissed && (
        <Alert
          icon={<IconAlertTriangle />}
          color="yellow"
          title="Some fields resolved to nothing"
          withCloseButton
          onClose={() => setDismissedFor(unresolvedFields)}
        >
          <Text size="sm" mb="xs">
            These template fields have no matching data — check for a typo or a renamed data source
            field:
          </Text>
          <List size="sm">
            {unresolvedFields.map((path) => (
              <List.Item key={path}>
                <code>{path}</code>
              </List.Item>
            ))}
          </List>
        </Alert>
      )}

      {blockedUrls.length > 0 && !blockedDismissed && (
        <Alert
          icon={<IconAlertTriangle />}
          color="yellow"
          title="Some images, fonts or stylesheets were blocked"
          withCloseButton
          onClose={() => setBlockedDismissedFor(blockedUrls)}
        >
          <Text size="sm" mb="xs">
            These URLs are not on the allowed hosts list (Goweasy.SetAllowedHosts):
          </Text>
          <List size="sm">
            {blockedUrls.map((url) => (
              <List.Item key={url}>
                <code>{url}</code>
              </List.Item>
            ))}
          </List>
        </Alert>
      )}

      <Card withBorder p="md">
        <iframe className="preview-frame" title="Report preview" sandbox="" srcDoc={previewHtml} />
      </Card>
    </Stack>
  );
}
