import axios from "axios";
import type { LabelsApi } from "../i18n/labels";

// slugConflictMessage extracts the server's error message from a 409 slug
// conflict response, or null when err isn't one — lets callers route slug
// uniqueness failures to an inline field error instead of a generic banner.
export function slugConflictMessage(err: unknown, t: LabelsApi["t"]): string | null {
  if (axios.isAxiosError(err) && err.response?.status === 409) {
    return err.response.data?.error ?? t("errors.slugInUse");
  }
  return null;
}
