import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// Em desenvolvimento, as chamadas ao backend Go passam pelo proxy.
const hub = 'http://127.0.0.1:8080'
export default defineConfig({
  plugins: [react()],
  build: { outDir: 'dist', emptyOutDir: true },
  server: { proxy: { '/api': hub, '/auth': hub, '/mcp': hub, '/healthz': hub } },
})
