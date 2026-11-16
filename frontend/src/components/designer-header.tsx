import { Button, Group, Text } from "@mantine/core";
import { IconArrowLeft, IconDownload, IconEye } from "@tabler/icons-react";

interface DesignerHeaderProps {
  title: string;
  saving: boolean;
  rendering: boolean;
  onBack: () => void;
  onPreview: () => void;
  onGeneratePDF: () => void;
  onSave: () => void;
}

export default function DesignerHeader({
  title,
  saving,
  rendering,
  onBack,
  onPreview,
  onGeneratePDF,
  onSave,
}: DesignerHeaderProps) {
  return (
    <Group justify="space-between">
      <Group>
        <Button variant="light" leftSection={<IconArrowLeft size={18} />} onClick={onBack}>
          Back
        </Button>
        <Text fw={700}>{title}</Text>
      </Group>
      <Group>
        <Button
          variant="light"
          onClick={onPreview}
          loading={rendering}
          leftSection={<IconEye size={18} />}
        >
          Preview
        </Button>
        <Button
          variant="light"
          onClick={onGeneratePDF}
          loading={rendering}
          leftSection={<IconDownload size={18} />}
        >
          Download PDF
        </Button>
        <Button onClick={onSave} loading={saving}>
          Save Report
        </Button>
      </Group>
    </Group>
  );
}
