// Agrupar, buscar y escribir datos de canciones. Sin pantalla.
import type { Cancion } from './tipos.gen.ts'

export interface Album { clave: string; nombre: string; artista: string; anio: number; portada: string | null; canciones: Cancion[] }
export interface Artista { nombre: string; portada: string | null; canciones: Cancion[] }

const orden = new Intl.Collator('es', { sensitivity: 'base', numeric: true })
export const comparar = (a: string, b: string) => orden.compare(a, b)

/** Sin tildes ni mayúsculas, para buscar. */
export const simple = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

export const nombreArtista = (c: Cancion) => c.artista || 'Artista desconocido'
const artistaAlbum = (c: Cancion) => c.artista_album || nombreArtista(c)
export const claveAlbum = (c: Cancion) => `${simple(artistaAlbum(c))}|${simple(c.album)}`

export function agruparAlbumes(canciones: Cancion[]): Album[] {
  const r = new Map<string, Album>()
  for (const c of canciones) {
    if (!c.album) continue
    const clave = claveAlbum(c)
    const a = r.get(clave)
    if (!a) r.set(clave, { clave, nombre: c.album, artista: artistaAlbum(c), anio: c.anio, portada: null, canciones: [c] })
    else {
      a.canciones.push(c)
      a.anio ||= c.anio
    }
  }
  for (const a of r.values()) {
    a.canciones.sort((x, y) => x.pista - y.pista || comparar(x.titulo, y.titulo))
    a.portada = a.canciones.find((c) => c.portada)?.portada ?? null
  }
  return [...r.values()].sort((x, y) => comparar(x.nombre, y.nombre))
}

export function agruparArtistas(canciones: Cancion[]): Artista[] {
  const r = new Map<string, Artista>()
  for (const c of canciones) {
    const nombre = nombreArtista(c)
    const a = r.get(simple(nombre))
    if (!a) r.set(simple(nombre), { nombre, portada: c.portada, canciones: [c] })
    else {
      a.canciones.push(c)
      a.portada ??= c.portada
    }
  }
  return [...r.values()].sort((x, y) => comparar(x.nombre, y.nombre))
}

/** Cada palabra debe estar en alguno de los textos. */
export function coincide(busca: string, ...textos: string[]): boolean {
  const todo = simple(textos.join(' '))
  return simple(busca).split(/\s+/).every((p) => todo.includes(p))
}

/** 185 segundos es "3:05". */
export function reloj(segundos: number): string {
  const s = Math.max(0, Math.floor(segundos))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  return `${h ? `${h}:${String(m).padStart(2, '0')}` : m}:${String(s % 60).padStart(2, '0')}`
}

/** "12 canciones, 48 min". */
export function resumen(canciones: Cancion[]): string {
  const min = Math.round(canciones.reduce((t, c) => t + c.duracion_ms, 0) / 60_000)
  const n = canciones.length
  const tiempo = min >= 60 ? `${Math.floor(min / 60)} h ${min % 60} min` : `${Math.max(1, min)} min`
  return `${n} ${n === 1 ? 'canción' : 'canciones'}${n ? `, ${tiempo}` : ''}`
}
