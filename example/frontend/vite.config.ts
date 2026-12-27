import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// The browser tests run the Go server on another port (API_PROXY_TARGET).
const apiTarget = process.env.API_PROXY_TARGET ?? "http://127.0.0.1:8080";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5174,
    host: "0.0.0.0",
    strictPort: true,
    proxy: {
      "/api": {
        target: apiTarget,
        changeOrigin: true,
      },
      // /designer serves widget.js + a thin HTML shell from the Go backend
      // (embed.go) — proxy it too so <MakeReportDesigner>'s
      // script tag resolves through the example frontend's own dev origin,
      // not just :8080 directly.
      "/designer": {
        target: apiTarget,
        changeOrigin: true,
      },
    },
  },
});
