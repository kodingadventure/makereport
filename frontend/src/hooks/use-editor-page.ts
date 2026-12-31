import { useEffect } from "react";
import { useDataSources } from "./use-reports";
import { useTemplateEditor } from "./use-template-editor";
import type { Template } from "../types";

export function useEditorPage(
  templateId: string,
  defaultTab: string,
  onSaved?: (template: Template) => void,
) {
  const { sources, declaredParams, listDataSources, discoverSchema } = useDataSources();
  const editor = useTemplateEditor({ templateId, defaultTab, declaredParams, onSaved });

  useEffect(() => {
    listDataSources().catch(() => {});
  }, [listDataSources]);

  return { sources, listDataSources, discoverSchema, ...editor };
}
