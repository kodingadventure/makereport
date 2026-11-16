import { Badge, Button, Card, Group, Loader, Stack, Text } from "@mantine/core";
import { IconRefresh } from "@tabler/icons-react";
import { useEffect } from "react";
import { useFonts } from "../hooks/use-fonts";
import { Font } from "../types";

const FACE_LABELS: { key: "regular" | "bold" | "italic" | "boldItalic"; label: string }[] = [
  { key: "regular", label: "Regular" },
  { key: "bold", label: "Bold" },
  { key: "italic", label: "Italic" },
  { key: "boldItalic", label: "Bold Italic" },
];

function presentFaces(font: Font): string {
  return FACE_LABELS.filter((slot) => Boolean(font[slot.key]))
    .map((slot) => slot.label)
    .join(", ");
}

interface RegisteredFontsListProps {
  fonts: Font[];
  loading: boolean;
}

function RegisteredFontsList({ fonts, loading }: RegisteredFontsListProps) {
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
        No fonts registered — drop font files into the configured directory and hit Refresh.
      </Text>
    );
  }
  return (
    <>
      {fonts.map((font) => (
        <Group key={font.id} justify="space-between">
          <Text size="sm">{font.family}</Text>
          <Badge size="xs" variant="light">
            {presentFaces(font)}
          </Badge>
        </Group>
      ))}
    </>
  );
}

export default function FontsPanel() {
  const { fonts, loading, error, listFonts, rescanFonts } = useFonts();

  useEffect(() => {
    listFonts().catch(() => {});
  }, [listFonts]);

  const handleRefresh = () => {
    rescanFonts().catch(() => {});
  };

  return (
    <Card withBorder p="md">
      <Stack gap="md">
        <Group justify="space-between">
          <Text fw={600} size="sm">
            Fonts
          </Text>
          <Button
            size="compact-xs"
            variant="light"
            leftSection={loading ? <Loader size={12} /> : <IconRefresh size={14} />}
            disabled={loading}
            onClick={handleRefresh}
          >
            {loading ? "Refreshing..." : "Refresh"}
          </Button>
        </Group>

        <Text size="xs" c="dimmed">
          Fonts are registered by the host app from a configured directory — drop font files there
          and hit Refresh to pick up changes.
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
