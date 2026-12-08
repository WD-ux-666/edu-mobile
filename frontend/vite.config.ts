import { defineConfig } from "vite";
import uni from "@dcloudio/vite-plugin-uni";

// https://vitejs.dev/config/
export default defineConfig({
  plugins: [uni()],
  server: {
    proxy: {
      // /api/** 转发到 Go 后端
      "/api": {
        target: "http://localhost:3000",
        changeOrigin: true,
      },
    },
  },
});
