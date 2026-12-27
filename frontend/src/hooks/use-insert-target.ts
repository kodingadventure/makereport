import { EditorView } from "@uiw/react-codemirror";
import { useEffect, useMemo, useRef } from "react";
import { insertPosition } from "../components/insert-position";

export type InsertSlotName = "html" | "header" | "footer";

// What an editor reports to be a target: its view, and each time it gets focus.
export interface InsertSlot {
  onCreateEditor: (_view: EditorView) => void;
  onFocus: () => void;
}

export type InsertSlots = Record<InsertSlotName, InsertSlot>;

const SLOT_TABS: Record<InsertSlotName, string> = {
  html: "code",
  header: "header-footer",
  footer: "header-footer",
};

// Inserts a snippet where the cursor last was: in the HTML template, the header
// or the footer, whichever had focus last. With none yet, at the end of the
// HTML template.
export function useInsertTarget(activeTab: string | null, onTabChange: (_tab: string) => void) {
  const views = useRef<Partial<Record<InsertSlotName, EditorView>>>({});
  const lastFocused = useRef<InsertSlotName | null>(null);
  const pendingReveal = useRef<EditorView | null>(null);

  const slots = useMemo<InsertSlots>(() => {
    const slot = (name: InsertSlotName): InsertSlot => ({
      onCreateEditor: (view) => {
        views.current[name] = view;
        // Nobody has placed the cursor of a new view yet.
        if (lastFocused.current === name) lastFocused.current = null;
      },
      onFocus: () => {
        lastFocused.current = name;
      },
    });
    return { html: slot("html"), header: slot("header"), footer: slot("footer") };
  }, []);

  // A hidden editor can neither take focus nor scroll, so both wait until its
  // tab is shown.
  useEffect(() => {
    const view = pendingReveal.current;
    if (!view) return;
    pendingReveal.current = null;
    view.focus();
    view.dispatch({ effects: EditorView.scrollIntoView(view.state.selection.main) });
  }, [activeTab]);

  const insert = (snippet: string) => {
    const focused = lastFocused.current;
    const name = focused ?? "html";
    const view = views.current[name];
    if (!view) return;
    const { doc, selection } = view.state;
    const from = focused ? insertPosition(doc.toString(), selection.main.head) : doc.length;
    const lineBreak = !focused && doc.length > 0 ? "\n" : "";
    const anchor = from + lineBreak.length;
    view.dispatch({
      changes: { from, insert: lineBreak + snippet },
      selection: { anchor, head: anchor + snippet.length },
      scrollIntoView: true,
      // Not "input.type", so Undo never takes the typing before it along.
      userEvent: "input",
    });
    pendingReveal.current = view;
    onTabChange(SLOT_TABS[name]);
  };

  return { slots, insert };
}
