import { createContext, useContext } from "react";

export interface HostEvents {
  /** true = the host called preventDefault(); skip the built-in navigation. */
  requestClose: () => boolean;
  /** true = the host called preventDefault(); skip the built-in <a download>. */
  downloadPdf: (blob: Blob, filename: string) => boolean;
  /** Informational, not cancelable: the editor's unsaved-changes state flipped. */
  dirtyChange: (dirty: boolean) => void;
  /** Informational: the user opened or left a template inside the widget. */
  templateChange: (templateId: string | null) => void;
}

// Defaults to "no host": the standalone app has nobody to hand control to, so
// the built-in behaviour always runs.
export const HostEventsContext = createContext<HostEvents>({
  requestClose: () => false,
  downloadPdf: () => false,
  dirtyChange: () => {},
  templateChange: () => {},
});

export const useHostEvents = () => useContext(HostEventsContext);

const EVENT_INIT = { bubbles: true, composed: true, cancelable: true } as const;

// Dispatches the widget's events on `target`. For the cancelable ones,
// dispatchEvent() returns false when a listener called preventDefault(), which
// means the host took over. `onTemplateChange` runs before the event, so the
// widget already knows the new ID when a listener hands it straight back.
export function createHostEvents(
  target: EventTarget,
  onTemplateChange?: (templateId: string | null) => void,
): HostEvents {
  return {
    requestClose: () => !target.dispatchEvent(new CustomEvent("makereport:close", EVENT_INIT)),
    downloadPdf: (blob, filename) =>
      !target.dispatchEvent(
        new CustomEvent("makereport:download-pdf", { ...EVENT_INIT, detail: { blob, filename } }),
      ),
    dirtyChange: (dirty) => {
      target.dispatchEvent(
        new CustomEvent("makereport:dirty-change", {
          bubbles: true,
          composed: true,
          detail: { dirty },
        }),
      );
    },
    templateChange: (templateId) => {
      onTemplateChange?.(templateId);
      target.dispatchEvent(
        new CustomEvent("makereport:template-change", {
          bubbles: true,
          composed: true,
          detail: { templateId },
        }),
      );
    },
  };
}
