import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

const backend = { target: 'http://localhost:8080', changeOrigin: true }

export default defineConfig({
  plugins: [react(), tailwindcss()],
  build: {
    chunkSizeWarningLimit: 700,
    assetsInlineLimit: 0,
  },
  server: {
    proxy: {
      '/api': backend,
      '/auth': backend,
      '/brand': backend,
      '/uploads': backend,
    },
  },
})
