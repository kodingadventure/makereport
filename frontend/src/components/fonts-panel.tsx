import { Badge, Button, Card, Group, Loader, Stack, Text } from "@mantine/core";
import { IconRefresh } from "@tabler/icons-react";
import { useEffect } from "react";
import { useFonts } from "../hooks/use-fonts";
import { useLabels, type LabelsApi } from "../i18n/labels";
import type { MakeReportLabelKey } from "../../embed/makereport-designer-labels";
import { Font } from "../types";

const FACE_LABELS: {
  key: "regular" | "bold" | "italic" | "boldItalic";
  label: MakeReportLabelKey;
}[] = [
  { key: "regular", label: "fonts.faceRegular" },
  { key: "bold", label: "fonts.faceBold" },
  { key: "italic", label: "fonts.faceItalic" },
  { key: "boldItalic", label: "fonts.faceBoldItalic" },
];

function presentFaces(font: Font, t: LabelsApi["t"]): string {
  return FACE_LABELS.filter((slot) => Boolean(font[slot.key]))
    .map((slot) => t(slot.label))
    .join(", ");
}

interface RegisteredFontsListProps {
  fonts: Font[];
  loading: boolean;
}

function RegisteredFontsList({ fonts, loading }: RegisteredFontsListProps) {
  const { t } = useLabels();
  if (loading && fonts.length === 0) {
    return (
      <Group justify="center">
        <Loader size="sm" />
      </Group>
    );
  }
  if (fonts.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t("fonts.empty")}
      </Text>
    );
  }
  return (
    <>
      {fonts.map((font) => (
        <Group key={font.id} justify="space-between">
          <Text size="sm">{font.family}</Text>
          <Badge size="xs" variant="light">
            {presentFaces(font, t)}
          </Badge>
        </Group>
      ))}
    </>
  );
}

interface FontsPanelProps {
  // Whether this panel's tab is the one shown.
  active: boolean;
}

export default function FontsPanel({ active }: FontsPanelProps) {
  const { t } = useLabels();
  const { fonts, loading, error, listFonts, rescanFonts } = useFonts();

  useEffect(() => {
    if (active) listFonts().catch(() => {});
  }, [active, listFonts]);

  const handleRefresh = () => {
    rescanFonts().catch(() => {});
  };

  return (
    <Card withBorder p="md">
      <Stack gap="md">
        <Group justify="space-between">
          <Text fw={600} size="sm">
            {t("fonts.title")}
          </Text>
          <Button
            size="compact-xs"
            variant="light"
            leftSection={loading ? <Loader size={12} /> : <IconRefresh size={14} />}
            disabled={loading}
            onClick={handleRefresh}
          >
            {loading ? t("fonts.refreshing") : t("fonts.refresh")}
          </Button>
        </Group>

        <Text size="xs" c="dimmed">
          {t("fonts.intro")}
        </Text>

        {error && (
          <Text size="sm" c="red">
            {error}
          </Text>
        )}

        <Stack gap="xs">
          <RegisteredFontsList fonts={fonts} loading={loading} />
        </Stack>
      </Stack>
    </Card>
  );
}
