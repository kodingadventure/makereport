import { useEffect, useRef } from "react";
import { useHostEvents } from "./host-events";

// Reports `dirty` to the host, only when it differs from the last reported
// value (the host assumes "clean" until told otherwise). On unmount a pending
// "dirty" is cleared, since the editor is gone.
export function useDirtyChange(dirty: boolean) {
  const hostEvents = useHostEvents();
  const reported = useRef(false);

  useEffect(() => {
    if (reported.current === dirty) return;
    reported.current = dirty;
    hostEvents.dirtyChange(dirty);
  }, [dirty, hostEvents]);

  useEffect(
    () => () => {
      if (reported.current) {
        reported.current = false;
        hostEvents.dirtyChange(false);
      }
    },
    [hostEvents],
  );
}
