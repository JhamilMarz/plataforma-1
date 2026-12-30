// Conecta la portada con Vite. En desarrollo también hace lo que en producción
// hace plataforma/portada.go: elegir qué se ve en cada dirección.
import type { Plugin } from 'vite'
import { pagina } from './pagina.ts'
import { idiomas, type Idioma } from './textos.ts'

export const entradas = (raiz: string) => Object.fromEntries(
  [['app', `${raiz}index.html`], ...idiomas.map((i) => [i, `${raiz}portada/${i}.html`])])

export function portada(): Plugin {
  return {
    name: 'portada',
    transformIndexHtml: {
      order: 'pre',
      handler(html, { path }) {
        const idioma = /^\/portada\/(\w+)\.html$/.exec(path)?.[1]
        return idioma ? pagina(idioma as Idioma) : html
      },
    },
    configureServer(servidor) {
      servidor.middlewares.use((pedido, _, seguir) => {
        const camino = pedido.url?.split('?')[0]
        const pedidos = (pedido.headers['accept-language'] ?? '').split(',').map((x) => x.trim().slice(0, 2))
        const conSesion = /(^|; )sesion=/.test(pedido.headers.cookie ?? '')
        const idioma = camino === '/'
          ? (conSesion ? undefined : idiomas.find((i) => i === pedidos.find((p) => idiomas.includes(p as Idioma))) ?? 'es')
          : idiomas.find((i) => camino === `/${i}`)
        if (idioma) pedido.url = `/portada/${idioma}.html`
        seguir()
      })
    },
  }
}
