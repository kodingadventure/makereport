import { useCallback, useEffect, useRef, useState } from "react";
import type { MakeReportAPI } from "../api/client";
import { useApi } from "../api/api-context";
import { useStableT } from "../i18n/labels";
import { apiErrorMessage } from "../utils/api-errors";
import { Asset } from "../types";

// The server's largest page.
const PAGE_SIZE = 100;

async function fetchAllAssets(api: MakeReportAPI): Promise<Asset[]> {
  const byId = new Map<string, Asset>();
  for (let skip = 0; ; skip += PAGE_SIZE) {
    const page = (await api.listAssets(skip, PAGE_SIZE)).data ?? [];
    const known = byId.size;
    for (const asset of page) byId.set(asset.id, asset);
    // A host's own AssetStorage may ignore skip and repeat the same page.
    if (page.length < PAGE_SIZE || byId.size === known) return [...byId.values()];
  }
}

// One instance serves the whole editor: the HTML editors and the Assets tab
// read the same list, so an upload reaches all of them.
export const useAssets = () => {
  const api = useApi();
  const t = useStableT();
  const [assets, setAssets] = useState<Asset[]>([]);
  const [listing, setListing] = useState(false);
  const [changing, setChanging] = useState(false);
  const [listError, setListError] = useState<string | null>(null);
  const [changeError, setChangeError] = useState<string | null>(null);
  // Only the newest list request may write state.
  const latestRequest = useRef(0);
  const listingRef = useRef(false);

  const load = useCallback(async () => {
    const request = ++latestRequest.current;
    listingRef.current = true;
    setListing(true);
    setListError(null);
    try {
      const next = await fetchAllAssets(api);
      if (request !== latestRequest.current) return;
      // An unchanged list keeps its identity: a new array would reconfigure
      // every CodeMirror editor that completes from it.
      setAssets((prev) => (JSON.stringify(prev) === JSON.stringify(next) ? prev : next));
    } catch (err) {
      if (request !== latestRequest.current) return;
      setListError(apiErrorMessage(err, t, "errors.loadAssets"));
      throw err;
    } finally {
      if (request === latestRequest.current) {
        listingRef.current = false;
        setListing(false);
      }
    }
  }, [api, t]);

  const listAssets = useCallback(() => {
    setChangeError(null);
    return load();
  }, [load]);

  // A list request still in flight may predate the change, so replace it.
  const reloadIfListing = useCallback(() => {
    if (listingRef.current) load().catch(() => {});
  }, [load]);

  const uploadAsset = useCallback(
    async (id: string, file: File) => {
      try {
        setChanging(true);
        setChangeError(null);
        const asset = await api.uploadAsset(id, file);
        // Last, because the server lists the oldest first. A list that answered
        // during the upload may already hold it.
        setAssets((prev) => [...prev.filter((a) => a.id !== asset.id), asset]);
        return asset;
      } catch (err) {
        setChangeError(apiErrorMessage(err, t, "errors.uploadAsset"));
        throw err;
      } finally {
        setChanging(false);
        reloadIfListing();
      }
    },
    [api, t, reloadIfListing],
  );

  const deleteAsset = useCallback(
    async (id: string) => {
      try {
        setChanging(true);
        setChangeError(null);
        await api.deleteAsset(id);
        setAssets((prev) => prev.filter((a) => a.id !== id));
      } catch (err) {
        setChangeError(apiErrorMessage(err, t, "errors.deleteAsset"));
        throw err;
      } finally {
        setChanging(false);
        reloadIfListing();
      }
    },
    [api, t, reloadIfListing],
  );

  return {
    assets,
    loading: listing || changing,
    error: changeError ?? listError,
    listAssets,
    uploadAsset,
    deleteAsset,
  };
};

export type AssetLibrary = ReturnType<typeof useAssets>;

// The editor's one asset list, reloaded each time one of `assetTabs` is opened,
// including the tab the editor starts on.
export function useEditorAssets(activeTab: string | null, assetTabs: readonly string[]) {
  const library = useAssets();
  const { listAssets } = library;
  useEffect(() => {
    if (activeTab && assetTabs.includes(activeTab)) listAssets().catch(() => {});
  }, [activeTab, assetTabs, listAssets]);
  return library;
}
