import { useCallback, useState } from "react";
import { useRender } from "./use-reports";
import type { DataSourceConfig, ReportConfig } from "../types";

interface UseEditorPreviewOptions {
  defaultTab: string;
  name: string;
  config: ReportConfig;
  dataSource: DataSourceConfig | null;
}

// Tab selection plus the preview and PDF actions that render the editor's
// current config.
export function useEditorPreview({
  defaultTab,
  name,
  config,
  dataSource,
}: UseEditorPreviewOptions) {
  const {
    previewHtml,
    unresolvedFields,
    blockedUrls,
    previewFailed,
    preview,
    downloadPDF,
    loading: rendering,
    error: renderError,
    clearError: clearRenderError,
  } = useRender();
  const [activeTab, setActiveTab] = useState<string | null>(defaultTab);

  const handlePreview = useCallback(async () => {
    try {
      await preview(config, dataSource);
      setActiveTab("preview");
    } catch {
      // error state handled by useRender
    }
  }, [config, dataSource, preview]);

  // Auto-render whenever the user switches into the Preview tab, so it never
  // shows stale or empty output from before the switch.
  const handleTabChange = useCallback(
    (tab: string | null) => {
      setActiveTab(tab);
      if (tab === "preview") {
        preview(config, dataSource).catch(() => {
          // error state handled by useRender
        });
      }
    },
    [config, dataSource, preview],
  );

  const handleGeneratePDF = useCallback(async () => {
    try {
      await downloadPDF(config, dataSource, `${name || "report"}.pdf`);
    } catch {
      // error state handled by useRender
    }
  }, [config, dataSource, name, downloadPDF]);

  return {
    previewHtml,
    unresolvedFields,
    blockedUrls,
    previewFailed,
    rendering,
    renderError,
    clearRenderError,
    activeTab,
    setActiveTab,
    handleTabChange,
    handlePreview,
    handleGeneratePDF,
  };
}
