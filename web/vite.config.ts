import tailwindcss from "@tailwindcss/vite";
import { tanstackRouter } from "@tanstack/router-plugin/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

const listen = (process.env.WOODGATE_LISTEN || ":8080").replace(/^:/, "127.0.0.1:");

export default defineConfig({
  envDir: false,
  clearScreen: false,
  build: {
    license: { fileName: "THIRD_PARTY_NOTICES.md" },
  },
  plugins: [tanstackRouter({ autoCodeSplitting: true }), react(), tailwindcss()],
  resolve: { tsconfigPaths: true },
  server: {
    port: Number(process.env.VITE_PORT || 5173),
    strictPort: true,
    proxy: {
      "^/(api|storage)/": { target: `http://${listen}` },
    },
  },
});
