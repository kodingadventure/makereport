import { useCallback, useState } from "react";
import { useApi } from "../api/api-context";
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
      setError(errorMessage(err, "Failed to load fonts"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api]);

  const rescanFonts = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      await api.rescanFonts();
      const result = await api.listFonts();
      setFonts(result ?? []);
      return result;
    } catch (err) {
      setError(errorMessage(err, "Failed to rescan fonts"));
      throw err;
    } finally {
      setLoading(false);
    }
  }, [api]);

  return { fonts, loading, error, listFonts, rescanFonts };
};
