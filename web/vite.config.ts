import path from "node:path";

import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig, loadEnv } from "vite";

const projectDirectory = import.meta.dirname;
const env = loadEnv("development", path.resolve(projectDirectory, ".."), [
  "WOODGATE_LISTEN",
  "VITE_PORT",
]);
const listen = (env.WOODGATE_LISTEN || ":8080").replace(/^:/, "127.0.0.1:");

export default defineConfig({
  build: {
    license: { fileName: "THIRD_PARTY_NOTICES.md" },
  },
  plugins: [
    tanstackRouter({
      target: "react",
      autoCodeSplitting: true,
    }),
    react({
      jsxRuntime: "automatic",
    }),
    tailwindcss(),
  ],
  resolve: {
    alias: {
      "@components": path.resolve(projectDirectory, "./src/components"),
      "@features": path.resolve(projectDirectory, "./src/features"),
      "@hooks": path.resolve(projectDirectory, "./src/hooks"),
      "@lib": path.resolve(projectDirectory, "./src/lib"),
    },
  },
  server: {
    port: Number(env.VITE_PORT || 5173),
    strictPort: true,
    proxy: {
      "/api": {
        changeOrigin: true,
        target: `http://${listen}`,
      },
    },
  },
});
