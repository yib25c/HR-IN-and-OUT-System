import { fileURLToPath, URL } from "node:url";
import vue from "@vitejs/plugin-vue";
import vuetify from "vite-plugin-vuetify";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [vue(), vuetify()],
  resolve: {
    alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
  },
  // 沿用原本的環境變數名稱 VUE_APP_API_BASE_URL
  envPrefix: "VUE_APP_",
  server: { port: 8080 },
  test: {
    environment: "jsdom",
    include: ["tests/**/*.test.js"],
    server: { deps: { inline: ["vuetify"] } },
  },
});
