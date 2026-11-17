import { useCallback, useState } from "react";
import { useApi } from "../api/api-context";
import { useStableT } from "../i18n/labels";
import { Font } from "../types";

function errorMessage(err: unknown, fallback: string): string {
  if (err && typeof err === "object" && "response" in err) {
    const response = (err as { response?: { data?: { error?: string } } }).response;
    if (response?.data?.error) return response.data.error;
  }
  return err instanceof Error ? err.message : fallback;
}

export const useFonts = () => {
  const api = useApi();
  const t = useStableT();
  const [fonts, setFonts] = useState<Font[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listFonts = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const result = await api.listFonts();
      setFonts(result ?? []);
      return result;
    } catch (err) {
      setError(errorMessage(err, t("errors.loadFonts")));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api, t]);

  const rescanFonts = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      await api.rescanFonts();
      const result = await api.listFonts();
      setFonts(result ?? []);
      return result;
    } catch (err) {
      setError(errorMessage(err, t("errors.rescanFonts")));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api, t]);

  return { fonts, loading, error, listFonts, rescanFonts };
};
