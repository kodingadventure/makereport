import { useEffect, useRef } from "react";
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
} from "./goweasy-designer-elements.d.ts";

export type {
  GoWeasyDesignerClassNames,
  GoWeasyDesignerPart,
  GoWeasyDesignerProps,
  GoWeasySavedTemplate,
  GoWeasyDesignerStyles,
} from "./goweasy-designer-elements.d.ts";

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
  getAuthHeaders,
  theme,
  colorScheme,
  title,
  icon,
  newReportButton,
  styles,
  classNames,
  className,
  style,
}: GoWeasyDesignerProps) {
  const elRef = useRef<
    HTMLElement & {
      authHeaderProvider?: GoWeasyDesignerProps["getAuthHeaders"] | null;
      theme?: MantineThemeOverride | null;
      colorScheme?: MantineColorScheme | null;
      headerTitle?: string | null | (TextProps & { children?: ReactNode });
      icon?: ReactNode | null;
      newReportButton?: false | (ButtonProps & { onClick?: MouseEventHandler<HTMLButtonElement> });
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
  }, [newReportButton]);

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
    const handleClose = () => onClose?.();
    el.addEventListener("goweasy:save", handleSave);
    el.addEventListener("goweasy:close", handleClose);
    return () => {
      el.removeEventListener("goweasy:save", handleSave);
      el.removeEventListener("goweasy:close", handleClose);
    };
  }, [onSave, onClose]);

  return (
    <goweasy-designer
      ref={elRef}
      {...{ "template-id": templateId ?? undefined, "base-path": basePath ?? undefined }}
      className={className}
      style={style}
    />
  );
}
