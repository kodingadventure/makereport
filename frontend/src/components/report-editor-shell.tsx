import { Accordion, Alert, Box, Card, Group, Loader, Stack, Tabs, Text } from "@mantine/core";
import { IconAlertCircle } from "@tabler/icons-react";
import type { ReactNode } from "react";
import { useState } from "react";
import CollapsiblePanel from "./collapsible-panel";
import classes from "./report-editor-shell.module.css";

interface TabDefinition {
  value: string;
  label: string;
  icon: ReactNode;
  panel: ReactNode;
}

interface ReportEditorShellProps {
  loading: boolean;
  error: string | null;
  renderError?: string | null;
  onCloseError: () => void;
  header: ReactNode;
  reportSettings: ReactNode;
  pageSettings: ReactNode;
  fieldsPanel: ReactNode;
  tabs: TabDefinition[];
  activeTab: string | null;
  onTabChange: (tab: string | null) => void;
}

export default function ReportEditorShell({
  loading,
  error,
  renderError,
  onCloseError,
  header,
  reportSettings,
  pageSettings,
  fieldsPanel,
  tabs,
  activeTab,
  onTabChange,
}: ReportEditorShellProps) {
  const [leftCollapsed, setLeftCollapsed] = useState(false);
  const [rightCollapsed, setRightCollapsed] = useState(false);

  if (loading) {
    return (
      <Card>
        <Stack align="center" gap="md">
          <Loader />
          <Text>Loading report...</Text>
        </Stack>
      </Card>
    );
  }

  return (
    <Stack gap="md">
      {(error || renderError) && (
        <Alert
          icon={<IconAlertCircle />}
          color="red"
          title="Error"
          withCloseButton
          onClose={onCloseError}
        >
          {error || renderError}
        </Alert>
      )}

      {header}

      <Group align="flex-start" gap="md" wrap="nowrap">
        <CollapsiblePanel
          title="Report Details"
          side="left"
          collapsed={leftCollapsed}
          onToggle={() => setLeftCollapsed((v) => !v)}
        >
          <Accordion
            className={classes.accordion}
            variant="separated"
            defaultValue={["report-settings", "page-settings"]}
            multiple
          >
            <Accordion.Item value="report-settings">
              <Accordion.Control>Report Settings</Accordion.Control>
              <Accordion.Panel>{reportSettings}</Accordion.Panel>
            </Accordion.Item>
            <Accordion.Item value="page-settings">
              <Accordion.Control>Page Settings</Accordion.Control>
              <Accordion.Panel>{pageSettings}</Accordion.Panel>
            </Accordion.Item>
          </Accordion>
        </CollapsiblePanel>

        <Box style={{ flex: 1, minWidth: 0 }}>
          <Tabs value={activeTab} onChange={onTabChange}>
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
          title="Available Fields"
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
