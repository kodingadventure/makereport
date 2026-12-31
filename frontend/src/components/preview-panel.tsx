import { Alert, Button, Card, Group, List, Loader, Stack, Text } from "@mantine/core";
import { IconAlertTriangle, IconRefresh } from "@tabler/icons-react";
import { useState } from "react";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";
import type { PageSettings } from "../types";
import PreviewPaper from "./preview-paper";

interface PreviewPanelProps {
  previewHtml: string | null;
  page?: PageSettings;
  css?: string;
  unresolvedFields?: string[];
  blockedUrls?: string[];
  failed?: boolean;
  // Whether the data itself cannot be read, or is still being read.
  dataFailed?: boolean;
  dataPending?: boolean;
  emptyTemplate?: boolean;
  hasPageNumbers?: boolean;
  onRefresh?: () => void;
  refreshing?: boolean;
}

// Stands where the frame would be: the reason there is none, or a spinner while
// that is not known yet.
function Notice({ undecided, message }: { undecided?: boolean; message: string }) {
  if (undecided) {
    return (
      <Group justify="center" py="xl">
        <Loader size="sm" />
      </Group>
    );
  }
  return (
    <Text c="dimmed" ta="center" py="xl">
      {message}
    </Text>
  );
}

// Renders the server-produced HTML inside a sandboxed iframe. The sandbox
// attribute (no allow-scripts, no allow-same-origin) isolates template content
// from the designer app — never use dangerouslySetInnerHTML for previews.
export default function PreviewPanel({
  previewHtml,
  page,
  css,
  unresolvedFields = [],
  blockedUrls = [],
  failed,
  dataFailed,
  dataPending,
  emptyTemplate,
  hasPageNumbers,
  onRefresh,
  refreshing,
}: PreviewPanelProps) {
  const { t } = useLabels();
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
        {t("preview.refresh")}
      </Button>
    </Group>
  );

  // A failure cannot be blamed on anything while the data is still being read.
  const undecided = failed && dataPending && !dataFailed;

  // Why there is no frame to show, the most pressing reason first.
  const notice = failed
    ? dataFailed
      ? "preview.dataFailed"
      : "preview.failed"
    : emptyTemplate
      ? "preview.emptyTemplate"
      : !previewHtml
        ? "preview.empty"
        : null;

  if (notice || !previewHtml) {
    return (
      <Stack gap="md" className={part.className} style={part.style}>
        {refreshRow}
        <Card withBorder p="md">
          <Notice undecided={undecided} message={t(notice ?? "preview.empty")} />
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
          title={t("preview.unresolvedTitle")}
          withCloseButton
          onClose={() => setDismissedFor(unresolvedFields)}
        >
          <Text size="sm" mb="xs">
            {t("preview.unresolvedHint")}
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
          title={t("preview.blockedTitle")}
          withCloseButton
          onClose={() => setBlockedDismissedFor(blockedUrls)}
        >
          <Text size="sm" mb="xs">
            {t("preview.blockedHint")}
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
        {hasPageNumbers && (
          <Text c="dimmed" size="xs" mb="xs">
            {t("preview.pageNumberHint")}
          </Text>
        )}
        <PreviewPaper page={page} css={css}>
          <iframe
            className="preview-frame"
            title={t("preview.frameTitle")}
            sandbox=""
            srcDoc={previewHtml}
          />
        </PreviewPaper>
      </Card>
    </Stack>
  );
}
