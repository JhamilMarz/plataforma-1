import { fileURLToPath } from 'node:url'
import { existsSync } from 'node:fs'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite'
import { entradas, portada } from './plataforma/portada/vite.ts'

// Con MOD=<id> arma un módulo solo, con CATALOGO=1 el catálogo de componentes,
// y sin nada la plataforma completa.
const raiz = fileURLToPath(new URL('..', import.meta.url))
const mod = process.env.MOD ?? ''
const catalogo = Boolean(process.env.CATALOGO)
const entrada = `${raiz}modulos/${mod}/ui/index.ts`
if (mod && (!/^[a-z_][a-z0-9_]*$/.test(mod) || !existsSync(entrada))) {
  throw new Error(`No existe modulos/${mod}/ui/index.ts. Revisa MOD=<id>`)
}
const direccion = mod ? process.env.DEVKIT_DIRECCION : process.env.PLATAFORMA_DIRECCION
const plataforma = !mod && !catalogo
const servidor = `http://${direccion ?? '127.0.0.1:8080'}`

export default defineConfig({
  root: `${raiz}web/${catalogo ? 'catalogo' : mod ? 'devkit' : 'plataforma'}`,
  plugins: [svelte({ configFile: false }), plataforma && portada()],
  resolve: { alias: { '@plataforma/ui': `${raiz}web/ui/index.ts`, ...(mod && { '@modulo': entrada }) } },
  build: { outDir: `${raiz}web/dist`, emptyOutDir: true, assetsInlineLimit: 0,
    ...(plataforma && { rolldownOptions: { input: entradas(`${raiz}web/plataforma/`) } }) },
  server: {
    // La plataforma usa localhost, que es la dirección registrada en Keycloak.
    host: mod || catalogo ? '127.0.0.1' : 'localhost',
    port: 5173,
    strictPort: true,
    fs: { allow: [raiz] },
    proxy: { '/api/': servidor, ...(mod ? { '/devkit/': servidor } : { '/auth/': servidor }) },
  },
})
