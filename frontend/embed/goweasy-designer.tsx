import { useEffect, useRef, useState } from "react";
import type { MouseEventHandler, ReactNode } from "react";
import type {
  ButtonProps,
  MantineColorScheme,
  MantineThemeOverride,
  TextProps,
} from "@mantine/core";
import type {
  GoWeasyDesignerClassNames,
  GoWeasyDesignerProps,
  GoWeasySavedTemplate,
  GoWeasyDesignerStyles,
  GoWeasyPdfDownload,
  GoWeasyDirtyChange,
} from "./goweasy-designer-elements";
import type { GoWeasyLabels } from "./goweasy-designer-labels";

export type {
  GoWeasyDesignerClassNames,
  GoWeasyDesignerCssVars,
  GoWeasyDesignerPart,
  GoWeasyDesignerProps,
  GoWeasySavedTemplate,
  GoWeasyDesignerStyles,
  GoWeasyPdfDownload,
  GoWeasyDirtyChange,
} from "./goweasy-designer-elements";
export { goweasyLabelsEn } from "./goweasy-designer-labels";
export type { GoWeasyLabelKey, GoWeasyLabels } from "./goweasy-designer-labels";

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
 * `<goweasy-designer>` globally, the same way any other web-component
 * library is loaded. The browser auto-upgrades the element once the script
 * runs, so no dynamic script injection or ready-state gating is needed here.
 */
export function GoWeasyDesigner({
  templateId,
  basePath,
  onSave,
  onClose,
  onDownloadPdf,
  onDirtyChange,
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
}: GoWeasyDesignerProps) {
  const theme = useStructuralMemo(themeProp);
  const labels = useStructuralMemo(labelsProp);
  const styles = useStructuralMemo(stylesProp);
  const classNames = useStructuralMemo(classNamesProp);
  const elRef = useRef<
    HTMLElement & {
      authHeaderProvider?: GoWeasyDesignerProps["getAuthHeaders"] | null;
      theme?: MantineThemeOverride | null;
      colorScheme?: MantineColorScheme | null;
      locale?: string | null;
      labels?: Partial<GoWeasyLabels> | null;
      headerTitle?: string | null | (TextProps & { children?: ReactNode });
      icon?: ReactNode | null;
      newReportButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      backButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      downloadPdfButton?:
        false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      saveButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
      defaultPanelsCollapsed?: GoWeasyDesignerProps["defaultPanelsCollapsed"];
      styles?: GoWeasyDesignerStyles | null;
      classNames?: GoWeasyDesignerClassNames | null;
    }
  >(null);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.authHeaderProvider = getAuthHeaders ?? null;
  }, [getAuthHeaders]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.theme = theme ?? null;
  }, [theme]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.colorScheme = colorScheme ?? null;
  }, [colorScheme]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.locale = locale ?? null;
  }, [locale]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.labels = labels ?? null;
  }, [labels]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    // Custom element property is `headerTitle`, not `title` — that name is
    // reserved by the native `HTMLElement.title` (tooltip text).
    el.headerTitle = title;
  }, [title]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.icon = icon;
  }, [icon]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.newReportButton = newReportButton;
    el.backButton = backButton;
    el.downloadPdfButton = downloadPdfButton;
    el.saveButton = saveButton;
  }, [newReportButton, backButton, downloadPdfButton, saveButton]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.defaultPanelsCollapsed = defaultPanelsCollapsed;
  }, [defaultPanelsCollapsed]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.styles = styles ?? null;
  }, [styles]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    el.classNames = classNames ?? null;
  }, [classNames]);

  useEffect(() => {
    const el = elRef.current;
    if (!el) return;
    const handleSave = (e: Event) => onSave?.((e as CustomEvent<GoWeasySavedTemplate>).detail);
    const handleClose = (e: Event) => {
      if (!onClose) return;
      e.preventDefault();
      onClose();
    };
    const handleDownloadPdf = (e: Event) => {
      if (!onDownloadPdf) return;
      e.preventDefault();
      const { blob, filename } = (e as CustomEvent<GoWeasyPdfDownload>).detail;
      onDownloadPdf(blob, filename);
    };
    const handleDirtyChange = (e: Event) =>
      onDirtyChange?.((e as CustomEvent<GoWeasyDirtyChange>).detail.dirty);
    el.addEventListener("goweasy:dirty-change", handleDirtyChange);
    el.addEventListener("goweasy:save", handleSave);
    el.addEventListener("goweasy:close", handleClose);
    el.addEventListener("goweasy:download-pdf", handleDownloadPdf);
    return () => {
      el.removeEventListener("goweasy:dirty-change", handleDirtyChange);
      el.removeEventListener("goweasy:save", handleSave);
      el.removeEventListener("goweasy:close", handleClose);
      el.removeEventListener("goweasy:download-pdf", handleDownloadPdf);
    };
  }, [onSave, onClose, onDownloadPdf, onDirtyChange]);

  return (
    <goweasy-designer
      ref={elRef}
      {...{ "template-id": templateId ?? undefined, "base-path": basePath ?? undefined }}
      className={className}
      style={style}
    />
  );
}
