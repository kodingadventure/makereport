import { Accordion, Alert, Box, Card, Group, Loader, Stack, Tabs, Text } from "@mantine/core";
import { IconAlertCircle } from "@tabler/icons-react";
import type { ReactNode } from "react";
import { useState } from "react";
import { usePart } from "../host/parts";
import { useLabels } from "../i18n/labels";
import CollapsiblePanel from "./collapsible-panel";
import classes from "./report-editor-shell.module.css";

interface TabDefinition {
  value: string;
  label: string;
  icon: ReactNode;
  panel: ReactNode;
}

type DefaultPanelsCollapsed = boolean | { left?: boolean; right?: boolean };

function resolveCollapsed(value: DefaultPanelsCollapsed | undefined): {
  left: boolean;
  right: boolean;
} {
  if (typeof value === "object" && value !== null) {
    return { left: value.left === true, right: value.right === true };
  }
  return { left: value === true, right: value === true };
}

const DATA_SECTION = "data-settings";
const SECTIONS = ["report-settings", DATA_SECTION, "page-settings"];

// Which settings sections are unfolded. Kept above the side panel, which
// unmounts its content when closed. Data Settings unfolds when something new
// goes wrong in it, and can be folded again after that.
function useOpenSections(dataError: string | null, heldSaves: number) {
  const [open, setOpen] = useState(SECTIONS);
  const [seen, setSeen] = useState({ dataError, heldSaves });
  if (seen.dataError !== dataError || seen.heldSaves !== heldSaves) {
    setSeen({ dataError, heldSaves });
    const failed = dataError !== null && dataError !== seen.dataError;
    if ((failed || heldSaves !== seen.heldSaves) && !open.includes(DATA_SECTION)) {
      setOpen([...open, DATA_SECTION]);
    }
  }
  return [open, setOpen] as const;
}

interface ReportEditorShellProps {
  defaultPanelsCollapsed?: DefaultPanelsCollapsed;
  loading: boolean;
  error: string | null;
  renderError?: string | null;
  onCloseError: () => void;
  header: ReactNode;
  reportSettings: ReactNode;
  dataSettings: ReactNode;
  // What went wrong while reading the data, shown in `dataSettings`.
  dataError?: string | null;
  // How many Saves something in `dataSettings` has held back.
  heldSaves?: number;
  pageSettings: ReactNode;
  fieldsPanel: ReactNode;
  tabs: TabDefinition[];
  activeTab: string | null;
  onTabChange: (tab: string | null) => void;
}

export default function ReportEditorShell({ loading, ...props }: ReportEditorShellProps) {
  const { t } = useLabels();
  if (loading) {
    return (
      <Card>
        <Stack align="center" gap="md">
          <Loader />
          <Text>{t("editor.loading")}</Text>
        </Stack>
      </Card>
    );
  }

  // The layout (and its panel state) mounts only once the report has loaded,
  // so `defaultPanelsCollapsed` is read after the host had a chance to set it
  // — the custom element renders before a React wrapper's effects run.
  return <EditorLayout {...props} />;
}

function EditorLayout({
  defaultPanelsCollapsed,
  error,
  renderError,
  onCloseError,
  header,
  reportSettings,
  dataSettings,
  dataError = null,
  heldSaves = 0,
  pageSettings,
  fieldsPanel,
  tabs,
  activeTab,
  onTabChange,
}: Omit<ReportEditorShellProps, "loading">) {
  // Initial state only: later changes to the prop do not move an open editor.
  const [leftCollapsed, setLeftCollapsed] = useState(
    () => resolveCollapsed(defaultPanelsCollapsed).left,
  );
  const [rightCollapsed, setRightCollapsed] = useState(
    () => resolveCollapsed(defaultPanelsCollapsed).right,
  );
  const [openSections, setOpenSections] = useOpenSections(dataError, heldSaves);
  const { t } = useLabels();
  const tabsPart = usePart("tabs");

  return (
    <Stack gap="md">
      {(error || renderError) && (
        <Alert
          icon={<IconAlertCircle />}
          color="red"
          title={t("editor.error")}
          withCloseButton
          onClose={onCloseError}
        >
          {error || renderError}
        </Alert>
      )}

      {header}

      <Group align="flex-start" gap={0} wrap="nowrap">
        <CollapsiblePanel
          title={t("editor.reportDetails")}
          side="left"
          collapsed={leftCollapsed}
          onToggle={() => setLeftCollapsed((v) => !v)}
        >
          <Accordion
            className={classes.accordion}
            variant="separated"
            value={openSections}
            onChange={setOpenSections}
            multiple
          >
            <Accordion.Item value="report-settings">
              <Accordion.Control>{t("editor.reportSettings")}</Accordion.Control>
              <Accordion.Panel>{reportSettings}</Accordion.Panel>
            </Accordion.Item>
            <Accordion.Item value={DATA_SECTION}>
              <Accordion.Control>{t("editor.dataSettings")}</Accordion.Control>
              <Accordion.Panel>{dataSettings}</Accordion.Panel>
            </Accordion.Item>
            <Accordion.Item value="page-settings">
              <Accordion.Control>{t("editor.pageSettings")}</Accordion.Control>
              <Accordion.Panel>{pageSettings}</Accordion.Panel>
            </Accordion.Item>
          </Accordion>
        </CollapsiblePanel>

        <Box style={{ flex: 1, minWidth: 0 }}>
          {/* Hidden panels stay mounted: the default mode tears down their
              effects, which destroys the CodeMirror views and undo history. */}
          <Tabs
            value={activeTab}
            onChange={onTabChange}
            keepMountedMode="display-none"
            className={tabsPart.className}
            style={tabsPart.style}
          >
            <Tabs.List>
              {tabs.map((tab) => (
                <Tabs.Tab key={tab.value} value={tab.value} leftSection={tab.icon}>
                  {tab.label}
                </Tabs.Tab>
              ))}
            </Tabs.List>

            {tabs.map((tab) => (
              <Tabs.Panel key={tab.value} value={tab.value} pt="md">
                {tab.panel}
              </Tabs.Panel>
            ))}
          </Tabs>
        </Box>

        <CollapsiblePanel
          title={t("editor.availableFields")}
          side="right"
          collapsed={rightCollapsed}
          onToggle={() => setRightCollapsed((v) => !v)}
        >
          {fieldsPanel}
        </CollapsiblePanel>
      </Group>
    </Stack>
  );
}
