import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import cssInjectedByJsPlugin from "vite-plugin-css-injected-by-js";
import prefixSelector from "postcss-prefix-selector";
import postcssPresetMantine from "postcss-preset-mantine";
import postcssSimpleVars from "postcss-simple-vars";
import path from "node:path";
import { SCOPE_SELECTOR, scopeSelector } from "./scope-selector";
import { thirdPartyNotices } from "./third-party-notices";

export default defineConfig({
  plugins: [react(), cssInjectedByJsPlugin(), thirdPartyNotices()],
  // Vite's automatic process.env.NODE_ENV replacement only applies to app
  // builds, not library mode (build.lib) — without this, React/Mantine's
  // internal `process.env.NODE_ENV` checks throw "process is not defined"
  // in the browser, since there's no Node `process` global at runtime.
  define: {
    "process.env.NODE_ENV": JSON.stringify("production"),
  },
  css: {
    postcss: {
      plugins: [
        postcssPresetMantine(),
        postcssSimpleVars({
          variables: {
            "mantine-breakpoint-xs": "36em",
            "mantine-breakpoint-sm": "48em",
            "mantine-breakpoint-md": "62em",
            "mantine-breakpoint-lg": "75em",
            "mantine-breakpoint-xl": "88em",
          },
        }),
        // Run last, after the presets above have expanded to final flat
        // selectors.
        prefixSelector({ prefix: SCOPE_SELECTOR, transform: scopeSelector }),
      ],
    },
  },
  build: {
    lib: {
      entry: path.resolve(import.meta.dirname, "src/widget-entry.tsx"),
      formats: ["iife"],
      name: "MakeReportDesignerWidget",
      fileName: () => "widget.js",
    },
    cssCodeSplit: false,
    outDir: "build",
    emptyOutDir: true,
    target: "ES2020",
    // Vite 8 minifies CSS with Lightning CSS, which cannot read the ES2020
    // JS target. Use Vite's own "baseline-widely-available" browser set; older
    // targets make Lightning CSS lower modern CSS and bloat the bundle.
    cssTarget: ["chrome111", "edge111", "firefox114", "safari16.4"],
  },
});
