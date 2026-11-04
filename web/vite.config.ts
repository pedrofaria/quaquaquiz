import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
import ui from "@nuxt/ui/vite";

// The Go binary serves API + WS + SPA on the same port. In dev the Vite proxy
// forwards to the Go process (`make dev`), so the frontend never needs CORS.
const target = `http://127.0.0.1:${process.env.QQ_PORT ?? "8000"}`;

export default defineConfig({
  plugins: [vue(), ui()],
  server: {
    port: 5173,
    proxy: {
      "/api": { target, changeOrigin: true },
      "/ws": { target, ws: true, changeOrigin: true },
      "/healthz": { target, changeOrigin: true },
    },
  },
  build: {
    outDir: "dist",
    emptyOutDir: true,
  },
});
