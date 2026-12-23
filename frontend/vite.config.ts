import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://127.0.0.1:3000',
        changeOrigin: true,
        // The dev server pools keep-alive sockets by default, but the Go
        // backend retires idle ones (IdleTimeout). Reusing a socket the backend
        // has already closed surfaces as an intermittent `read ECONNRESET` on
        // the proxy. `agent: false` disables connection reuse for /api, so every
        // request gets a fresh socket.
        agent: false,
        timeout: 15_000,
        proxyTimeout: 15_000,
      },
      '/ws': {
        target: 'ws://127.0.0.1:3001',
        ws: true,
      },
    },
  },
})
