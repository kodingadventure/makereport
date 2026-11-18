import { useCallback, useMemo, useState } from "react";
import { snapshotKey, type EditorSnapshot } from "../utils/editor-snapshot";

// Tracks the last loaded or saved editor content and whether the current
// content differs from it. `dirty` stays false until the first snapshot
// arrives, so an editor that is still loading never reads as unsaved.
export function useSavedSnapshot(current: EditorSnapshot) {
  const [savedKey, setSavedKey] = useState<string | null>(null);
  const [savedName, setSavedName] = useState("");

  const { name, description, slug, dataSourceType, config } = current;
  const currentKey = useMemo(
    () => snapshotKey({ name, description, slug, dataSourceType, config }),
    [name, description, slug, dataSourceType, config],
  );

  const markSaved = useCallback((snapshot: EditorSnapshot) => {
    setSavedKey(snapshotKey(snapshot));
    setSavedName(snapshot.name);
  }, []);

  return { dirty: savedKey !== null && currentKey !== savedKey, savedName, markSaved };
}
