import { useState } from "react";
import ConfirmDialog from "../components/confirm-dialog";
import { useDirtyChange } from "../host/use-dirty-change";
import { useLabels } from "../i18n/labels";

// Reports the unsaved state to the host and guards Back: with unsaved changes
// it opens a confirmation instead of leaving. A host `backButton.onClick`
// overrides `handleBack` (spread in the header), so a host with its own dialog
// bypasses this modal.
export function useDiscardGuard(dirty: boolean, savedName: string, onBack: () => void) {
  const { t } = useLabels();
  useDirtyChange(dirty);
  const [confirming, setConfirming] = useState(false);

  const handleBack = () => (dirty ? setConfirming(true) : onBack());

  const discardDialog = (
    <ConfirmDialog
      opened={confirming}
      title={t("editor.discardTitle")}
      message={t("editor.discardMessage", { name: savedName })}
      confirmLabel={t("editor.discardConfirm")}
      cancelLabel={t("editor.discardCancel")}
      onConfirm={() => {
        setConfirming(false);
        onBack();
      }}
      onCancel={() => setConfirming(false)}
    />
  );

  return { handleBack, discardDialog };
}
