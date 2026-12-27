import { ActionIcon, Box, Group, Stack, Text, Tooltip } from "@mantine/core";
import { IconChevronLeft, IconChevronRight } from "@tabler/icons-react";
import type { ReactNode } from "react";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";

interface CollapsiblePanelProps {
  title: string;
  side: "left" | "right";
  collapsed: boolean;
  onToggle: () => void;
  width?: number;
  children: ReactNode;
}

// left panel points its "expand" chevron rightward (toward center) and vice
// versa, so the arrow always reads as "open toward the main content".
const COLLAPSE_ICON = {
  left: { expanded: IconChevronLeft, collapsed: IconChevronRight },
  right: { expanded: IconChevronRight, collapsed: IconChevronLeft },
};

export default function CollapsiblePanel({
  title,
  side,
  collapsed,
  onToggle,
  width = 300,
  children,
}: CollapsiblePanelProps) {
  const { t } = useLabels();
  const part = usePart(side === "left" ? "sidePanelLeft" : "sidePanelRight");
  const icons = COLLAPSE_ICON[side];
  const Icon = collapsed ? icons.collapsed : icons.expanded;
  // Margin on the side facing the main content; the panel owns its own gap.
  const margin = side === "left" ? "marginInlineEnd" : "marginInlineStart";
  const tooltipPosition = side === "left" ? "right" : "left";

  if (collapsed) {
    return (
      <Box
        className={part.className}
        data-collapsed="true"
        // Host style first: the collapsed strip layout must win so the panel
        // can always be reopened. Host CSS variables in part.style land on this
        // same element, so the var() reads below pick them up.
        style={{
          ...part.style,
          width: "var(--makereport-panel-rail-width, 40px)",
          [margin]: "var(--makereport-panel-rail-gap, var(--mantine-spacing-md))",
          flexShrink: 0,
          display: "flex",
          flexDirection: "column",
          alignItems: "center",
          paddingTop: 4,
        }}
      >
        <Tooltip label={t("editor.showPanel", { title })} position={tooltipPosition}>
          <ActionIcon
            variant="default"
            onClick={onToggle}
            aria-label={t("editor.showPanel", { title })}
          >
            <Icon size={16} />
          </ActionIcon>
        </Tooltip>
      </Box>
    );
  }

  return (
    <Box
      className={part.className}
      data-collapsed="false"
      style={{
        width,
        flexShrink: 0,
        [margin]: "var(--mantine-spacing-md)",
        ...part.style,
      }}
    >
      <Group justify="space-between" mb="xs" px={4}>
        <Text fw={600} size="sm" c="dimmed" tt="uppercase">
          {title}
        </Text>
        <Tooltip label={t("editor.hidePanel", { title })} position={tooltipPosition}>
          <ActionIcon
            variant="subtle"
            onClick={onToggle}
            aria-label={t("editor.hidePanel", { title })}
          >
            <Icon size={16} />
          </ActionIcon>
        </Tooltip>
      </Group>
      <Stack gap="md">{children}</Stack>
    </Box>
  );
}
