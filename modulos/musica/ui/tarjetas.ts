import type { Tarjeta } from './Tarjetas.svelte'
import { biblioteca } from './biblioteca.svelte.ts'
import { simple, type Album, type Artista } from './catalogo.ts'
import type { Lista } from './tipos.gen.ts'

export const deAlbum = (a: Album): Tarjeta => ({
  clave: a.clave, titulo: a.nombre, detalle: a.anio ? `${a.anio} · ${a.artista}` : a.artista,
  ruta: `/albumes/${encodeURIComponent(a.clave)}`, portada: a.portada, ids: a.canciones.map((c) => c.id),
})
export const deArtista = (a: Artista): Tarjeta => ({
  clave: a.nombre, titulo: a.nombre, detalle: cuantas(a.canciones.length),
  ruta: `/artistas/${encodeURIComponent(simple(a.nombre))}`, portada: a.portada, ids: a.canciones.map((c) => c.id),
})
export const deLista = (l: Lista): Tarjeta => ({
  clave: l.id, titulo: l.nombre, detalle: cuantas(l.canciones.length), ruta: `/listas/${l.id}`,
  portada: biblioteca.buscar(l.canciones).find((c) => c.portada)?.portada ?? null, ids: l.canciones, icono: 'cola',
})
export const cuantas = (n: number) => `${n} ${n === 1 ? 'canción' : 'canciones'}`
