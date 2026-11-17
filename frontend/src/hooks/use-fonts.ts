import { useCallback, useState } from "react";
import { useApi } from "../api/api-context";
import { useStableT } from "../i18n/labels";
import { apiErrorMessage } from "../utils/api-errors";
import { Font } from "../types";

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
      setError(apiErrorMessage(err, t, "errors.loadFonts"));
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
      setError(apiErrorMessage(err, t, "errors.rescanFonts"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api, t]);

  return { fonts, loading, error, listFonts, rescanFonts };
};
