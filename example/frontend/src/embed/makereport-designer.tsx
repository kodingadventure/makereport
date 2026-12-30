import { useLayoutEffect, useRef, useState } from "react";
import type { MouseEventHandler, ReactNode } from "react";
import type {
  ButtonProps,
  MantineColorScheme,
  MantineThemeOverride,
  TextProps,
} from "@mantine/core";
import type {
  MakeReportDesignerClassNames,
  MakeReportDesignerProps,
  MakeReportSavedTemplate,
  MakeReportDesignerStyles,
  MakeReportPdfDownload,
  MakeReportDirtyChange,
  MakeReportTemplateChange,
} from "./makereport-designer-elements";
import type { MakeReportLabels } from "./makereport-designer-labels";

export type {
  MakeReportDesignerClassNames,
  MakeReportDesignerCssVars,
  MakeReportDesignerPart,
  MakeReportDesignerProps,
  MakeReportSavedTemplate,
  MakeReportDesignerStyles,
  MakeReportPdfDownload,
  MakeReportDirtyChange,
  MakeReportTemplateChange,
} from "./makereport-designer-elements";
export { makeReportLabelsEn } from "./makereport-designer-labels";
export type { MakeReportLabelKey, MakeReportLabels } from "./makereport-designer-labels";

function isPlainObject(v: unknown): v is Record<string, unknown> {
  if (typeof v !== "object" || v === null) return false;
  const proto = Object.getPrototypeOf(v);
  return proto === Object.prototype || proto === null;
}

function structurallyEqual(a: unknown, b: unknown): boolean {
  if (Object.is(a, b)) return true;
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((v, i) => structurallyEqual(v, b[i]));
  }
  if (isPlainObject(a) && isPlainObject(b)) {
    const ka = Object.keys(a);
    const kb = Object.keys(b);
    return ka.length === kb.length && ka.every((k) => k in b && structurallyEqual(a[k], b[k]));
  }
  return false;
}

/** Returns the previous reference while the new value is structurally equal. */
function useStructuralMemo<T>(value: T): T {
  const [held, setHeld] = useState(value);
  if (structurallyEqual(held, value)) return held;
  setHeld(value);
  return value;
}

/**
 * Requires a static `<script src="{basePath}/widget.js">` tag added once to
 * the consumer's own HTML shell (e.g. index.html) — this registers
 * `<makereport-designer>` globally, the same way any other web-component
 * library is loaded. The browser auto-upgrades the element once the script
 * runs, so no dynamic script injection or ready-state gating is needed here.
 */
export function MakeReportDesigner({
  templateId,
  basePath,
  onSave,
  onClose,
  onDownloadPdf,
  onDirtyChange,
  onTemplateChange,
  getAuthHeaders,
  theme: themeProp,
  colorScheme,
  locale,
  labels: labelsProp,
  title,
  icon,
  newReportButton,
  backButton,
  downloadPdfButton,
  saveButton,
  defaultPanelsCollapsed,
  styles: stylesProp,
  classNames: classNamesProp,
  className,
  style,
}: MakeReportDesignerProps) {
  const theme = useStructuralMemo(themeProp);
  const labels = useStructuralMemo(labelsProp);
  const styles = useStructuralMemo(stylesProp);
  const classNames = useStructuralMemo(classNamesProp);
  const elRef = useRef<
    HTMLElement & {
      authHeaderProvider?: MakeReportDesignerProps["getAuthHeaders"] | null;
      theme?: MantineThemeOverride | null;
      colorScheme?: MantineColorScheme | null;
      locale?: string | null;
      labels?: Partial<MakeReportLabels> | null;
      headerTitle?: string | null | (TextProps & { children?: ReactNode });
      icon?: ReactNode | null;
      newReportButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      backButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      downloadPdfButton?:
        false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      saveButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      defaultPanelsCollapsed?: MakeReportDesignerProps["defaultPanelsCollapsed"];
      styles?: MakeReportDesignerStyles | null;
      classNames?: MakeReportDesignerClassNames | null;
    }
  >(null);

  // Layout effects, not effects: the element renders itself soon after it is
  // inserted, and its first requests already need these properties.
  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.authHeaderProvider = getAuthHeaders ?? null;
  }, [getAuthHeaders]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.theme = theme ?? null;
  }, [theme]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.colorScheme = colorScheme ?? null;
  }, [colorScheme]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.locale = locale ?? null;
  }, [locale]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.labels = labels ?? null;
  }, [labels]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    // Custom element property is `headerTitle`, not `title` — that name is
    // reserved by the native `HTMLElement.title` (tooltip text).
    el.headerTitle = title;
  }, [title]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.icon = icon;
  }, [icon]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.newReportButton = newReportButton;
    el.backButton = backButton;
    el.downloadPdfButton = downloadPdfButton;
    el.saveButton = saveButton;
  }, [newReportButton, backButton, downloadPdfButton, saveButton]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.defaultPanelsCollapsed = defaultPanelsCollapsed;
  }, [defaultPanelsCollapsed]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.styles = styles ?? null;
  }, [styles]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.classNames = classNames ?? null;
  }, [classNames]);

  useLayoutEffect(() => {
    const el = elRef.current;
    if (!el) return;
    const handleSave = (e: Event) => onSave?.((e as CustomEvent<MakeReportSavedTemplate>).detail);
    const handleClose = (e: Event) => {
      if (!onClose) return;
      e.preventDefault();
      onClose();
    };
    const handleDownloadPdf = (e: Event) => {
      if (!onDownloadPdf) return;
      e.preventDefault();
      const { blob, filename } = (e as CustomEvent<MakeReportPdfDownload>).detail;
      onDownloadPdf(blob, filename);
    };
    const handleDirtyChange = (e: Event) =>
      onDirtyChange?.((e as CustomEvent<MakeReportDirtyChange>).detail.dirty);
    const handleTemplateChange = (e: Event) =>
      onTemplateChange?.((e as CustomEvent<MakeReportTemplateChange>).detail.templateId);
    el.addEventListener("makereport:template-change", handleTemplateChange);
    el.addEventListener("makereport:dirty-change", handleDirtyChange);
    el.addEventListener("makereport:save", handleSave);
    el.addEventListener("makereport:close", handleClose);
    el.addEventListener("makereport:download-pdf", handleDownloadPdf);
    return () => {
      el.removeEventListener("makereport:template-change", handleTemplateChange);
      el.removeEventListener("makereport:dirty-change", handleDirtyChange);
      el.removeEventListener("makereport:save", handleSave);
      el.removeEventListener("makereport:close", handleClose);
      el.removeEventListener("makereport:download-pdf", handleDownloadPdf);
    };
  }, [onSave, onClose, onDownloadPdf, onDirtyChange, onTemplateChange]);

  return (
    <makereport-designer
      ref={elRef}
      {...{ "template-id": templateId ?? undefined, "base-path": basePath ?? undefined }}
      className={className}
      style={style}
    />
  );
}
