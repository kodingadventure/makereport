import { useCallback, useMemo, useState } from "react";
import {
  addRow as appendRow,
  jsonFromParams,
  paramsFromJson,
  paramsFromRows,
  rowErrors,
  rowsFromParams,
  withDeclared,
  withMissingRows,
  withType,
  type ParamRow,
  type ParamType,
  type RowErrors,
  type SampleParams,
} from "../components/sample-params";
import type { DataSourceParam, DeclaredParams } from "../types";

const NO_DECLARATIONS: DeclaredParams = {};
const NONE: readonly DataSourceParam[] = [];

export type SampleParamsView = "rows" | "json";

interface Draft {
  view: SampleParamsView;
  rows: ParamRow[];
  json: string;
  // What was wrong at the last check: only those messages show, and each goes
  // once it is fixed.
  checkedRows: RowErrors;
  checkedJson: boolean;
  // The data source the draft belongs to, and the declarations its rows show.
  source: string | null;
  declared: readonly DataSourceParam[];
}

function draftFrom(params: SampleParams, source: string | null): Draft {
  const rows = rowsFromParams(params);
  return {
    view: rows ? "rows" : "json",
    rows: rows ?? [],
    json: rows ? "" : jsonFromParams(params),
    checkedRows: {},
    checkedJson: false,
    source,
    declared: NONE,
  };
}

function draftParams(draft: Draft): SampleParams | null {
  return draft.view === "rows" ? paramsFromRows(draft.rows) : paramsFromJson(draft.json);
}

function checked(draft: Draft): Draft {
  return draft.view === "rows"
    ? { ...draft, checkedRows: rowErrors(draft.rows) }
    : { ...draft, checkedJson: draftParams(draft) === null };
}

function visibleErrors(draft: Draft): RowErrors {
  const current = rowErrors(draft.rows);
  const visible: RowErrors = {};
  for (const { id } of draft.rows) {
    const seen = draft.checkedRows[id];
    if (!seen) continue;
    visible[id] = {
      name: seen.name && current[id]?.name,
      value: seen.value && current[id]?.value,
    };
  }
  return visible;
}

// The same values in the other shape, or the draft with its errors showing when
// they cannot be shown there.
function inView(draft: Draft, view: SampleParamsView): Draft {
  const params = draftParams(draft);
  if (!params) return checked(draft);
  const rows = view === "rows" ? rowsFromParams(params) : draft.rows;
  if (!rows) return draft;
  const json = view === "json" ? jsonFromParams(params) : draft.json;
  // The rows are built anew, so they take the declarations again.
  return { ...draft, view, rows, json, checkedRows: {}, checkedJson: false, declared: NONE };
}

// What the sample parameters field holds while it is being edited. It lives with
// the editor, so it outlives a folded panel. Only a valid draft reaches
// `onCommit`; `reset` rebuilds it after a load or a data source change.
export function useSampleParams(
  onCommit: (params: SampleParams) => void,
  declaredParams: DeclaredParams = NO_DECLARATIONS,
) {
  const [held, setDraft] = useState<Draft>(() => draftFrom({}, null));
  // The declarations can arrive after the draft was built, so the rows take them
  // here; the next change to the draft keeps them.
  const declared = declaredParams[held.source ?? ""] ?? NONE;
  const draft = useMemo<Draft>(
    () =>
      held.declared === declared
        ? held
        : { ...held, declared, rows: withDeclared(held.rows, declared) },
    [held, declared],
  );
  const params = draftParams(draft);

  const reset = useCallback((next: SampleParams | undefined, source: string | null = null) => {
    setDraft(draftFrom(next ?? {}, source));
  }, []);

  // Takes the draft as finished: shows what is wrong, or passes its params on.
  const commit = (next: Draft = draft) => {
    // A removed or renamed row may have freed a declared name.
    const rows = next.view === "rows" ? withMissingRows(next.rows, next.declared) : next.rows;
    setDraft(checked({ ...next, rows }));
    const committed = draftParams(next);
    if (committed) onCommit(committed);
  };

  const withRow = (id: number, change: (row: ParamRow) => ParamRow): Draft => ({
    ...draft,
    rows: draft.rows.map((row) => (row.id === id ? change(row) : row)),
  });

  return {
    view: draft.view,
    rows: draft.rows,
    hasDeclared: draft.declared.length > 0,
    json: draft.json,
    errors: visibleErrors(draft),
    jsonInvalid: draft.checkedJson && params === null,
    rowsAvailable: draft.view === "rows" || params === null || rowsFromParams(params) !== null,
    valid: params !== null,
    reset,
    commit: () => commit(),
    // Shows what is wrong and says whether the draft can be saved.
    check: () => {
      setDraft(checked(draft));
      return params !== null;
    },
    setView: (view: SampleParamsView) => setDraft(inView(draft, view)),
    setName: (id: number, name: string) => setDraft(withRow(id, (row) => ({ ...row, name }))),
    setValue: (id: number, value: string) => setDraft(withRow(id, (row) => ({ ...row, value }))),
    // A choice is finished as soon as it is made.
    chooseValue: (id: number, value: string) => commit(withRow(id, (row) => ({ ...row, value }))),
    setType: (id: number, type: ParamType) => commit(withRow(id, (row) => withType(row, type))),
    addRow: () => setDraft({ ...draft, rows: appendRow(draft.rows) }),
    removeRow: (id: number) =>
      commit({ ...draft, rows: draft.rows.filter((row) => row.id !== id) }),
    setJson: (json: string) => setDraft({ ...draft, json }),
  };
}

export type SampleParamsDraft = ReturnType<typeof useSampleParams>;
