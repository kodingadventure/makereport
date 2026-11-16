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
import DesignerPage from "./pages/raw-editor";
import ReportList from "./pages/report-list";
import { Template } from "./types";

type Page = "list" | "editor" | "create";
type Part = "root" | "header" | "editorArea";

interface AppProps {
  templateId?: string | null;
  onSave?: (template: Template) => void;
  title?: string | null | (TextProps & { children?: ReactNode });
  icon?: ReactNode | null;
  newReportButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
  styles?: Partial<Record<Part, CSSProperties>> | null;
  classNames?: Partial<Record<Part, string>> | null;
}

const cx = (...names: (string | undefined)[]) => names.filter(Boolean).join(" ");

function App({
  templateId = null,
  onSave,
  title,
  icon,
  newReportButton,
  styles,
  classNames,
}: AppProps) {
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

  const titleProps: TextProps & { children?: ReactNode } = {
    fw: 700,
    size: "lg",
    children: "Goweasy Designer",
    ...(typeof title === "string" ? { children: title } : title),
  };

  const newReportButtonProps: ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> } = {
    onClick: handleCreateNew,
    leftSection: <IconPlus size={18} />,
    children: "New Report",
    ...newReportButton,
  };

  return (
    <Container
      className={cx("app-container", classNames?.root ?? undefined)}
      style={styles?.root}
      fluid
    >
      <Box
        className={cx("header-area", classNames?.header ?? undefined)}
        style={{ borderBottom: "1px solid #e9ecef", ...styles?.header }}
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
            onBack={handleBackToList}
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
