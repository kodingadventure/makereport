import { useCallback, useState } from "react";
import { useApi } from "../api/api-context";
import { Asset } from "../types";

function errorMessage(err: unknown, fallback: string): string {
  if (err && typeof err === "object" && "response" in err) {
    const response = (err as { response?: { data?: { error?: string } } }).response;
    if (response?.data?.error) return response.data.error;
  }
  return err instanceof Error ? err.message : fallback;
}

export const useAssets = () => {
  const api = useApi();
  const [assets, setAssets] = useState<Asset[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const listAssets = useCallback(
    async (skip = 0, limit = 50) => {
      try {
        setLoading(true);
        setError(null);
        const result = await api.listAssets(skip, limit);
        setAssets(result.data ?? []);
        return result;
      } catch (err) {
        setError(errorMessage(err, "Failed to load assets"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  const uploadAsset = useCallback(
    async (id: string, file: File) => {
      try {
        setLoading(true);
        setError(null);
        const asset = await api.uploadAsset(id, file);
        setAssets((prev) => [asset, ...prev]);
        return asset;
      } catch (err) {
        setError(errorMessage(err, "Failed to upload asset"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  const deleteAsset = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        await api.deleteAsset(id);
        setAssets((prev) => prev.filter((a) => a.id !== id));
      } catch (err) {
        setError(errorMessage(err, "Failed to delete asset"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api],
  );

  return { assets, loading, error, listAssets, uploadAsset, deleteAsset };
};
