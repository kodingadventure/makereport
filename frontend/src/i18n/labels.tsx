import {
  createContext,
  Fragment,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  type ReactNode,
} from "react";
import {
  makeReportLabelsEn,
  type MakeReportLabelKey,
  type MakeReportLabels,
} from "../../embed/makereport-designer-labels";
import { dictionaries } from "./dictionaries";

const DEFAULT_LOCALE = "en";
const PLACEHOLDER = /\{(\w+)\}/g;

type Vars = Record<string, string | number>;

export interface LabelsApi {
  t: (key: MakeReportLabelKey, vars?: Vars) => string;
  tNode: (key: MakeReportLabelKey, nodes: Record<string, ReactNode>) => ReactNode;
  locale: string;
  formatDate: (value: string | number | Date) => string;
}

interface LabelsContextValue {
  locale?: string | null;
  labels?: Partial<MakeReportLabels> | null;
}

const LabelsContext = createContext<LabelsContextValue>({ locale: DEFAULT_LOCALE });

/** Falls back to `en` for an empty, missing or Intl-invalid locale. */
function effectiveLocale(locale: string | null | undefined): string {
  if (!locale) return DEFAULT_LOCALE;
  try {
    return Intl.DateTimeFormat.supportedLocalesOf(locale).length > 0 ? locale : DEFAULT_LOCALE;
  } catch {
    return DEFAULT_LOCALE;
  }
}

function resolve(
  key: MakeReportLabelKey,
  locale: string,
  labels: Partial<MakeReportLabels> | null | undefined,
): string {
  const base = locale.split("-")[0];
  return (
    labels?.[key] ??
    dictionaries[locale]?.[key] ??
    dictionaries[base]?.[key] ??
    makeReportLabelsEn[key]
  );
}

export function LabelsProvider({
  locale,
  labels,
  children,
}: LabelsContextValue & { children: ReactNode }) {
  const value = useMemo(() => ({ locale, labels }), [locale, labels]);
  return <LabelsContext.Provider value={value}>{children}</LabelsContext.Provider>;
}

export function useLabels(): LabelsApi {
  const { locale: rawLocale, labels } = useContext(LabelsContext);
  return useMemo(() => {
    const locale = effectiveLocale(rawLocale);
    const t = (key: MakeReportLabelKey, vars?: Vars): string => {
      const text = resolve(key, locale, labels);
      if (!vars) return text;
      return text.replace(PLACEHOLDER, (match, name: string) =>
        name in vars ? String(vars[name]) : match,
      );
    };
    const tNode = (key: MakeReportLabelKey, nodes: Record<string, ReactNode>): ReactNode => {
      const parts = resolve(key, locale, labels).split(/(\{\w+\})/);
      return parts.map((part, index) => {
        const name = /^\{(\w+)\}$/.exec(part)?.[1];
        const content = name !== undefined && name in nodes ? nodes[name] : part;
        return <Fragment key={index}>{content}</Fragment>;
      });
    };
    const formatDate = (value: string | number | Date): string =>
      new Date(value).toLocaleDateString(locale);
    return { t, tNode, locale, formatDate };
  }, [rawLocale, labels]);
}

// Returns a `t` with a stable identity that always reads the latest
// translations, so a locale change never re-creates fetch callbacks (and
// never re-runs effects that depend on them).
export function useStableT(): LabelsApi["t"] {
  const { t } = useLabels();
  const ref = useRef(t);
  useEffect(() => {
    ref.current = t;
  }, [t]);
  return useCallback((key, vars) => ref.current(key, vars), []);
}
