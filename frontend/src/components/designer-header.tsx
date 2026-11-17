import { Button, type ButtonProps, Group, Text } from "@mantine/core";
import { IconArrowLeft, IconDownload } from "@tabler/icons-react";
import type { MouseEventHandler } from "react";

type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface DesignerHeaderProps {
  title: string;
  saving: boolean;
  rendering: boolean;
  onBack: () => void;
  onGeneratePDF: () => void;
  onSave: () => void;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
}

export default function DesignerHeader({
  title,
  saving,
  rendering,
  onBack,
  onGeneratePDF,
  onSave,
  backButton,
  downloadPdfButton,
}: DesignerHeaderProps) {
  return (
    <Group justify="space-between">
      <Group>
        {backButton !== false && (
          <Button
            {...{
              variant: "light",
              leftSection: <IconArrowLeft size={18} />,
              children: "Back",
              onClick: onBack,
              ...backButton,
            }}
          />
        )}
        <Text fw={700}>{title}</Text>
      </Group>
      <Group>
        {downloadPdfButton !== false && (
          <Button
            {...{
              variant: "light",
              leftSection: <IconDownload size={18} />,
              children: "Download PDF",
              onClick: onGeneratePDF,
              ...downloadPdfButton,
            }}
            loading={rendering}
          />
        )}
        <Button onClick={onSave} loading={saving}>
          Save Report
        </Button>
      </Group>
    </Group>
  );
}
