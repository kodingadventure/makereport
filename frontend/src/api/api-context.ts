import { createContext, useContext } from "react";
import { api, type MakeReportAPI } from "./client";

// The API client every component under it talks to. Defaults to the shared
// client (full-page app, tests); the widget's Custom Element provides its
// own per-instance client so several designers on one page can use
// different backends and auth.
export const ApiContext = createContext<MakeReportAPI>(api);

export function useApi(): MakeReportAPI {
  return useContext(ApiContext);
}
