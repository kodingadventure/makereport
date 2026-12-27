import { useEffect, useState, type RefObject } from "react";
import ConfirmDialog from "../components/confirm-dialog";
import { useDirtyChange } from "../host/use-dirty-change";
import { useLabels } from "../i18n/labels";

// Runs `leave` now, or after the user agrees to discard unsaved changes.
export type LeaveGuard = (leave: () => void) => void;

// Reports the unsaved state to the host and guards Back: with unsaved changes
// it opens a confirmation instead of leaving. A host `backButton.onClick`
// overrides `handleBack` (spread in the header), so a host with its own dialog
// bypasses this modal. `leaveGuardRef` lends the same guard to navigation that
// starts outside the editor, such as New Report.
export function useDiscardGuard(
  dirty: boolean,
  savedName: string,
  onBack: () => void,
  leaveGuardRef?: RefObject<LeaveGuard | null>,
) {
  const { t } = useLabels();
  useDirtyChange(dirty);
  const [pendingLeave, setPendingLeave] = useState<(() => void) | null>(null);

  // The updater form, since a bare function would be called as an updater.
  const guard: LeaveGuard = (leave) => (dirty ? setPendingLeave(() => leave) : leave());
  const handleBack = () => guard(onBack);

  useEffect(() => {
    if (!leaveGuardRef) return;
    leaveGuardRef.current = guard;
    return () => {
      leaveGuardRef.current = null;
    };
  });

  const discardDialog = (
    <ConfirmDialog
      opened={pendingLeave !== null}
      title={t("editor.discardTitle")}
      message={t("editor.discardMessage", { name: savedName })}
      confirmLabel={t("editor.discardConfirm")}
      cancelLabel={t("editor.discardCancel")}
      onConfirm={() => {
        setPendingLeave(null);
        pendingLeave?.();
      }}
      onCancel={() => setPendingLeave(null)}
    />
  );

  return { handleBack, discardDialog };
}
