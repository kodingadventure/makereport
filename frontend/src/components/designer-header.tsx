import { Button, type ButtonProps, Group, Text } from "@mantine/core";
import { IconArrowLeft, IconDownload } from "@tabler/icons-react";
import type { MouseEventHandler } from "react";
import { useLabels } from "../i18n/labels";

type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface DesignerHeaderProps {
  title: string;
  saving: boolean;
  rendering: boolean;
  dirty: boolean;
  hasSaved: boolean;
  onBack: () => void;
  onGeneratePDF: () => void;
  onSave: () => void;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  saveButton?: HostButton;
}

export default function DesignerHeader({
  title,
  saving,
  rendering,
  dirty,
  hasSaved,
  onBack,
  onGeneratePDF,
  onSave,
  backButton,
  downloadPdfButton,
  saveButton,
}: DesignerHeaderProps) {
  const { t } = useLabels();
  // A host that hides or replaces Save owns saving, so the built-in state
  // would never leave "Unsaved changes".
  const showSaveState = saveButton !== false && !saveButton?.onClick;
  const saveState = dirty ? t("header.unsaved") : hasSaved ? t("header.saved") : "";
  return (
    <Group justify="space-between">
      <Group>
        {backButton !== false && (
          <Button
            {...{
              variant: "light",
              leftSection: <IconArrowLeft size={18} />,
              children: t("header.back"),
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
              children: t("header.downloadPdf"),
              onClick: onGeneratePDF,
              ...downloadPdfButton,
            }}
            loading={rendering}
          />
        )}
        {/* The empty status stays for screen readers, without a gap of its own. */}
        <Group gap={saveState ? "md" : 0}>
          {showSaveState && (
            <Text size="sm" c="dimmed" role="status">
              {saveState}
            </Text>
          )}
          {saveButton !== false && (
            <Button
              {...{
                children: t("header.saveReport"),
                onClick: onSave,
                ...saveButton,
              }}
              loading={saving}
            />
          )}
        </Group>
      </Group>
    </Group>
  );
}
