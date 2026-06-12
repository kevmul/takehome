import { defineConfig } from 'vite';
import vue from '@vitejs/plugin-vue';

// https://vite.dev/config/
export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      // Direct all local requets to backend
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
        secure: false, // Not https
      },
    },
  },
});
