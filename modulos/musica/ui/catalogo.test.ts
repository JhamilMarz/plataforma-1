import assert from 'node:assert/strict'
import { test } from 'node:test'
import { agruparAlbumes, agruparArtistas, coincide, reloj, resumen } from './catalogo.ts'
import type { Cancion } from './tipos.gen.ts'

const c = (x: Partial<Cancion>) => ({ id: '', titulo: '', artista: '', album: '', artista_album: '', pista: 0, anio: 0, portada: null, duracion_ms: 60_000, ...x }) as Cancion

test('un álbum junta a varios artistas y ordena por pista', () => {
  const a = agruparAlbumes([
    c({ titulo: 'Dos', artista: 'Beto', artista_album: 'Varios', album: 'Verano', pista: 2 }),
    c({ titulo: 'Uno', artista: 'Ana', artista_album: 'Varios', album: 'verano', pista: 1, portada: 'p', anio: 2020 }),
    c({ titulo: 'Otra', artista: 'Ana', album: 'Verano' }),
    c({ titulo: 'Suelta', artista: 'Ana' }),
  ])
  assert.deepEqual(a.map((x) => [x.artista, x.canciones.length]).toSorted(), [['Ana', 1], ['Varios', 2]])
  const varios = a.find((x) => x.artista === 'Varios')!
  assert.deepEqual(varios.canciones.map((x) => x.titulo), ['Uno', 'Dos'])
  assert.deepEqual([varios.portada, varios.anio], ['p', 2020])
})

test('un artista se reconoce aunque cambien tildes o mayúsculas', () => {
  assert.deepEqual(agruparArtistas([c({ artista: 'José' }), c({ artista: 'JOSE' }), c({})]).map((x) => x.nombre), ['Artista desconocido', 'José'])
})

test('buscar no distingue tildes ni el orden de las palabras', () => {
  assert.equal(coincide('jose cancion', 'Canción', 'José'), true)
  assert.equal(coincide('jose luis', 'Canción', 'José'), false)
})

test('tiempos', () => {
  assert.equal(reloj(185.9), '3:05')
  assert.equal(reloj(3725), '1:02:05')
  assert.equal(resumen([c({})]), '1 canción, 1 min')
  assert.equal(resumen(Array(90).fill(c({}))), '90 canciones, 1 h 30 min')
})
