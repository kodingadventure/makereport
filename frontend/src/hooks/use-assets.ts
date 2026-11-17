import { useCallback, useState } from "react";
import { useApi } from "../api/api-context";
import { useStableT } from "../i18n/labels";
import { apiErrorMessage } from "../utils/api-errors";
import { Asset } from "../types";

export const useAssets = () => {
  const api = useApi();
  const t = useStableT();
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
        setError(apiErrorMessage(err, t, "errors.loadAssets"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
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
        setError(apiErrorMessage(err, t, "errors.uploadAsset"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  const deleteAsset = useCallback(
    async (id: string) => {
      try {
        setLoading(true);
        setError(null);
        await api.deleteAsset(id);
        setAssets((prev) => prev.filter((a) => a.id !== id));
      } catch (err) {
        setError(apiErrorMessage(err, t, "errors.deleteAsset"));
        throw err;
      } finally {
        setLoading(false);
      }
    },
    [api, t],
  );

  return { assets, loading, error, listAssets, uploadAsset, deleteAsset };
};
