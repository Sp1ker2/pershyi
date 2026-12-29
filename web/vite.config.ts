import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  plugins: [vue()],
  build: { outDir: '../server/cmd/server/web', emptyOutDir: true, assetsInlineLimit: 0 },
  server: { host: true, proxy: { '/api': { target: 'http://localhost:8240', ws: true } } },
  test: { environment: 'happy-dom' },
})
