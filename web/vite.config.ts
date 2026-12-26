import { fileURLToPath } from 'node:url'
import { existsSync } from 'node:fs'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'

const raiz = fileURLToPath(new URL('..', import.meta.url))
const mod = process.env.MOD ?? ''
const entrada = `${raiz}modulos/${mod}/ui/index.ts`
if (!/^[a-z_][a-z0-9_]*$/.test(mod) || !existsSync(entrada)) {
  throw new Error(`Indica el módulo con MOD=<id>. No existe modulos/${mod}/ui/index.ts`)
}
const servidor = `http://${process.env.DEVKIT_DIRECCION ?? '127.0.0.1:8080'}`

export default defineConfig({
  root: `${raiz}web/devkit`,
  plugins: [svelte({ configFile: false })],
  resolve: { alias: { '@plataforma/ui': `${raiz}web/ui/index.ts`, '@modulo': entrada } },
  build: { outDir: `${raiz}web/dist`, emptyOutDir: true, assetsInlineLimit: 0 },
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    fs: { allow: [raiz] },
    proxy: { '/api': servidor, '/devkit/': servidor },
  },
})
