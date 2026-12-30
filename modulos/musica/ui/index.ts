import type { DefinicionModulo } from '@plataforma/ui'
import Album from './Album.svelte'
import Albumes from './Albumes.svelte'
import Artista from './Artista.svelte'
import Artistas from './Artistas.svelte'
import Barra from './Barra.svelte'
import Canciones from './Canciones.svelte'
import Favoritas from './Favoritas.svelte'
import Inicio from './Inicio.svelte'
import Lista from './Lista.svelte'
import Listas from './Listas.svelte'

export default {
  id: 'musica',
  pantallas: {
    '/': Inicio,
    '/canciones': Canciones,
    '/albumes': Albumes,
    '/albumes/:clave': Album,
    '/artistas': Artistas,
    '/artistas/:nombre': Artista,
    '/favoritas': Favoritas,
    '/listas': Listas,
    '/listas/:id': Lista,
  },
  barra: Barra,
} satisfies DefinicionModulo
