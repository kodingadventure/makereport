import {
  Box,
  Button,
  type ButtonProps,
  Container,
  Group,
  Text,
  type TextProps,
} from "@mantine/core";
import { IconFileText, IconPlus } from "@tabler/icons-react";
import { CSSProperties, MouseEventHandler, ReactNode, useMemo, useRef, useState } from "react";
import "./app.css";
import CreateReportWizard from "./components/create-report-wizard";
import { useLabels } from "./i18n/labels";
import { useHostEvents } from "./host/host-events";
import { PartsContext, usePart, type Part } from "./host/parts";
import DesignerPage from "./pages/raw-editor";
import ReportList from "./pages/report-list";
import type { LeaveGuard } from "./pages/use-discard-guard";
import { Template } from "./types";

type Page = "list" | "editor" | "create";
type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface AppProps {
  templateId?: string | null;
  onSave?: (template: Template) => void;
  title?: string | null | (TextProps & { children?: ReactNode });
  icon?: ReactNode | null;
  newReportButton?: HostButton;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  saveButton?: HostButton;
  defaultPanelsCollapsed?: boolean | { left?: boolean; right?: boolean };
  styles?: Partial<Record<Part, CSSProperties>> | null;
  classNames?: Partial<Record<Part, string>> | null;
}

interface AppHeaderProps {
  title: AppProps["title"];
  icon: AppProps["icon"];
  newReportButton: AppProps["newReportButton"];
  onCreateNew: () => void;
}

function AppHeader({ title, icon, newReportButton, onCreateNew }: AppHeaderProps) {
  const { t } = useLabels();
  const part = usePart("header", {
    className: "header-area",
    style: { borderBottom: "1px solid var(--mantine-color-default-border)" },
  });
  const titleProps: TextProps & { children?: ReactNode } = {
    fw: 700,
    size: "lg",
    children: t("app.title"),
    ...(typeof title === "string" ? { children: title } : title),
  };

  const newReportButtonProps: ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> } = {
    onClick: onCreateNew,
    leftSection: <IconPlus size={18} />,
    children: t("app.newReport"),
    ...newReportButton,
  };

  if (icon === null && (title === null || title === "") && newReportButton === false) return null;

  return (
    <Box className={part.className} style={part.style} h={60} p="md">
      <Group justify="space-between" h="100%">
        <Group>
          {icon !== null && (icon ?? <IconFileText size={28} />)}
          {title !== null && title !== "" && <Text {...titleProps} />}
        </Group>
        {newReportButton !== false && <Button {...newReportButtonProps} />}
      </Group>
    </Box>
  );
}

function AppContent({
  templateId = null,
  onSave,
  title,
  icon,
  newReportButton,
  backButton,
  downloadPdfButton,
  saveButton,
  defaultPanelsCollapsed,
}: AppProps) {
  const hostEvents = useHostEvents();
  const root = usePart("root", { className: "app-container" });
  const editorArea = usePart("editorArea", { className: "editor-area" });
  const [currentPage, setCurrentPage] = useState<Page>(templateId ? "editor" : "list");
  const [selectedTemplateId, setSelectedTemplateId] = useState<string | null>(templateId);

  // Set by the editor while it is open.
  const leaveGuard = useRef<LeaveGuard | null>(null);

  const handleCreateNew = () => {
    const openWizard = () => {
      setSelectedTemplateId(null);
      setCurrentPage("create");
      hostEvents.templateChange(null);
    };
    if (leaveGuard.current) leaveGuard.current(openWizard);
    else openWizard();
  };

  const handleOpenTemplate = (template: Template) => {
    setSelectedTemplateId(template.id);
    setCurrentPage("editor");
    hostEvents.templateChange(template.id);
  };

  const handleBackToList = () => {
    setCurrentPage("list");
    setSelectedTemplateId(null);
    hostEvents.templateChange(null);
  };

  // Back inside the editor: the host may take over via makereport:close
  // (preventDefault); otherwise return to the internal list.
  const handleEditorBack = () => {
    if (hostEvents.requestClose()) return;
    handleBackToList();
  };

  return (
    <Container className={root.className} style={root.style} fluid>
      <AppHeader
        title={title}
        icon={icon}
        newReportButton={newReportButton}
        onCreateNew={handleCreateNew}
      />

      <Box className={editorArea.className} style={editorArea.style}>
        {currentPage === "list" && (
          <ReportList onSelect={handleOpenTemplate} onCreate={handleCreateNew} />
        )}
        {currentPage === "editor" && selectedTemplateId && (
          <DesignerPage
            templateId={selectedTemplateId}
            onBack={handleEditorBack}
            backButton={backButton}
            downloadPdfButton={downloadPdfButton}
            saveButton={saveButton}
            defaultPanelsCollapsed={defaultPanelsCollapsed}
            onSaved={onSave}
            leaveGuardRef={leaveGuard}
          />
        )}
        {currentPage === "create" && (
          <CreateReportWizard
            onBack={handleBackToList}
            onCreated={handleOpenTemplate}
            onSaved={onSave}
          />
        )}
      </Box>
    </Container>
  );
}

function App({ styles, classNames, ...props }: AppProps) {
  const partsValue = useMemo(() => ({ styles, classNames }), [styles, classNames]);
  return (
    <PartsContext.Provider value={partsValue}>
      <AppContent {...props} />
    </PartsContext.Provider>
  );
}

export default App;
