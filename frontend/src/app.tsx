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
import { CSSProperties, MouseEventHandler, ReactNode, useState } from "react";
import "./app.css";
import CreateReportWizard from "./components/create-report-wizard";
import { useHostEvents } from "./host/host-events";
import DesignerPage from "./pages/raw-editor";
import ReportList from "./pages/report-list";
import { Template } from "./types";

type Page = "list" | "editor" | "create";
type Part = "root" | "header" | "editorArea";
type HostButton = false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });

interface AppProps {
  templateId?: string | null;
  onSave?: (template: Template) => void;
  title?: string | null | (TextProps & { children?: ReactNode });
  icon?: ReactNode | null;
  newReportButton?: HostButton;
  backButton?: HostButton;
  downloadPdfButton?: HostButton;
  styles?: Partial<Record<Part, CSSProperties>> | null;
  classNames?: Partial<Record<Part, string>> | null;
}

const cx = (...names: (string | undefined)[]) => names.filter(Boolean).join(" ");

interface AppHeaderProps {
  title: AppProps["title"];
  icon: AppProps["icon"];
  newReportButton: AppProps["newReportButton"];
  onCreateNew: () => void;
  className?: string;
  style?: CSSProperties;
}

function AppHeader({
  title,
  icon,
  newReportButton,
  onCreateNew,
  className,
  style,
}: AppHeaderProps) {
  const titleProps: TextProps & { children?: ReactNode } = {
    fw: 700,
    size: "lg",
    children: "Goweasy Designer",
    ...(typeof title === "string" ? { children: title } : title),
  };

  const newReportButtonProps: ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> } = {
    onClick: onCreateNew,
    leftSection: <IconPlus size={18} />,
    children: "New Report",
    ...newReportButton,
  };

  if (icon === null && (title === null || title === "") && newReportButton === false) return null;

  return (
    <Box
      className={cx("header-area", className)}
      style={{ borderBottom: "1px solid var(--mantine-color-default-border)", ...style }}
      h={60}
      p="md"
    >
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

function App({
  templateId = null,
  onSave,
  title,
  icon,
  newReportButton,
  backButton,
  downloadPdfButton,
  styles,
  classNames,
}: AppProps) {
  const hostEvents = useHostEvents();
  const [currentPage, setCurrentPage] = useState<Page>(templateId ? "editor" : "list");
  const [selectedTemplateId, setSelectedTemplateId] = useState<string | null>(templateId);

  const handleCreateNew = () => {
    setSelectedTemplateId(null);
    setCurrentPage("create");
  };

  const handleOpenTemplate = (template: Template) => {
    setSelectedTemplateId(template.id);
    setCurrentPage("editor");
  };

  const handleBackToList = () => {
    setCurrentPage("list");
    setSelectedTemplateId(null);
  };

  // Back inside the editor: the host may take over via goweasy:close
  // (preventDefault); otherwise return to the internal list.
  const handleEditorBack = () => {
    if (hostEvents.requestClose()) return;
    handleBackToList();
  };

  return (
    <Container
      className={cx("app-container", classNames?.root ?? undefined)}
      style={styles?.root}
      fluid
    >
      <AppHeader
        title={title}
        icon={icon}
        newReportButton={newReportButton}
        onCreateNew={handleCreateNew}
        className={classNames?.header ?? undefined}
        style={styles?.header}
      />

      <Box
        className={cx("editor-area", classNames?.editorArea ?? undefined)}
        style={styles?.editorArea}
        p="md"
      >
        {currentPage === "list" && (
          <ReportList onSelect={handleOpenTemplate} onCreate={handleCreateNew} />
        )}
        {currentPage === "editor" && selectedTemplateId && (
          <DesignerPage
            templateId={selectedTemplateId}
            onBack={handleEditorBack}
            backButton={backButton}
            downloadPdfButton={downloadPdfButton}
            onSaved={onSave}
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

export default App;
