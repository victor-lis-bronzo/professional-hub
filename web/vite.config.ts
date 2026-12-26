import { readdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { brotliCompressSync, constants, gzipSync } from 'node:zlib'
import { defineConfig, type Plugin } from 'vite'
import react from '@vitejs/plugin-react'

// Grava cópias .br e .gz ao lado de cada arquivo de assets/; o servidor Go só
// escolhe qual entregar. O compilador do currículo tem 28 MB sem compressão.
function precompress(): Plugin {
  let dir = ''
  return {
    name: 'precompress',
    apply: 'build',
    configResolved: (c) => { dir = join(c.root, c.build.outDir, 'assets') },
    // woff2 já é comprimido
    closeBundle() {
      for (const name of readdirSync(dir)) {
        const file = join(dir, name)
        const data = readFileSync(file)
        if (/\.(br|gz|woff2)$/.test(name) || data.length < 1024) continue
        // 9 em vez de 11: bem mais rápido, com arquivo pouco maior
        writeFileSync(file + '.br', brotliCompressSync(data, { params: { [constants.BROTLI_PARAM_QUALITY]: 9, [constants.BROTLI_PARAM_LGWIN]: 22, [constants.BROTLI_PARAM_SIZE_HINT]: data.length } }))
        writeFileSync(file + '.gz', gzipSync(data, { level: 9 }))
      }
    },
  }
}

// Em desenvolvimento, as chamadas ao backend Go passam pelo proxy.
const hub = 'http://127.0.0.1:8080'
export default defineConfig({
  plugins: [react(), precompress()],
  build: { outDir: 'dist', emptyOutDir: true },
  server: { proxy: { '/api': hub, '/auth': hub, '/oauth': hub, '/.well-known': hub, '/mcp': hub, '/healthz': hub } },
})
