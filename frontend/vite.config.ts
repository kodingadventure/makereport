import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  // Local-only dev/HMR harness for iterating on frontend/src/ — the shipped
  // artifact is built by vite.widget.config.ts instead (see "build" in
  // package.json). Output defaults to dist/ (gitignored).
  base: "/",
  build: {
    target: "ES2020",
    // Lightning CSS (Vite 8 CSS minifier) cannot read the ES2020 JS target.
    cssTarget: ["chrome111", "edge111", "firefox114", "safari16.4"],
  },
  server: {
    port: 5173,
    host: "0.0.0.0",
    strictPort: true,
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8080",
        changeOrigin: true,
        rewrite: (path) => `/designer${path}`,
      },
      "/designer": {
        target: "http://127.0.0.1:8080",
        changeOrigin: true,
      },
    },
  },
});
