import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    strictPort: true,
    proxy: {
      '/api': { target: 'http://127.0.0.1:8765', changeOrigin: true },
      '/report': { target: 'http://127.0.0.1:8765', changeOrigin: true },
      // '/qt': { target: 'https://qt.gtimg.cn', changeOrigin: true },
      // '/em': { target: 'https://push2.eastmoney.com', changeOrigin: true },
      // '/sina': { target: 'https://hq.sinajs.cn', changeOrigin: true },
    },
  },
});
