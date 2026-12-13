import { fileURLToPath, URL } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

// In dev, Vite serves the front on :5173 and proxies the API to the Go server on :3000.
const backend = "http://localhost:3000";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      "/api": {
        target: backend,
        // The Go server only accepts state-changing requests from its own origin.
        headers: { origin: backend },
      },
      "/auth": backend,
    },
  },
  build: {
    outDir: "dist",
    // Keep dist/.gitkeep so `go build` works without a front build.
    emptyOutDir: false,
  },
  test: {
    environment: "node",
  },
});
