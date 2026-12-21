import { defineConfig, loadEnv } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), "");
  // 默认代理到本机 8008；需要连其他后端时可通过 VITE_API_TARGET 覆盖。
  const apiTarget =
    process.env.VITE_API_TARGET || env.VITE_API_TARGET || "http://127.0.0.1:8008";

  return {
    plugins: [vue()],
    server: {
      port: 5173,
      proxy: {
        "/api": {
          target: apiTarget,
          changeOrigin: true,
          rewrite: (path) => path.replace(/^\/api/, "") || "/",
        },
        "/uploads": {
          target: apiTarget,
          changeOrigin: true,
        },
        // 聊天室 WebSocket 与后端同源暴露在 /ws
        "/ws": {
          target: apiTarget,
          changeOrigin: true,
          ws: true,
        },
      },
    },
  };
});
