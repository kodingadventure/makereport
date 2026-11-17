import { createContext, useContext, type CSSProperties } from "react";

export type Part =
  | "root"
  | "header"
  | "editorArea"
  | "sidePanelLeft"
  | "sidePanelRight"
  | "tabs"
  | "codeEditor"
  | "previewPanel";

export interface PartsValue {
  styles?: Partial<Record<Part, CSSProperties>> | null;
  classNames?: Partial<Record<Part, string>> | null;
}

// Defaults to "no host styling": every part keeps its internal look.
export const PartsContext = createContext<PartsValue>({});

/** className = base + host class; style = base then host on top. */
export function usePart(
  part: Part,
  base?: { className?: string; style?: CSSProperties },
): { className: string | undefined; style: CSSProperties | undefined } {
  const { styles, classNames } = useContext(PartsContext);
  const className = [base?.className, classNames?.[part]].filter(Boolean).join(" ") || undefined;
  const hostStyle = styles?.[part];
  const style = base?.style || hostStyle ? { ...base?.style, ...hostStyle } : undefined;
  return { className, style };
}
