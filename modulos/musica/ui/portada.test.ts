import assert from 'node:assert/strict'
import { test } from 'node:test'
import { buscarImagen } from './portada.ts'

const texto = (s: string) => [...s].map((x) => x.charCodeAt(0))
const id3 = (version: number, marcas: number, cuerpo: number[]) => new Uint8Array([...texto('ID3'), version, 0, marcas, 0, 0, cuerpo.length >> 7, cuerpo.length & 127, ...cuerpo, 0xff, 0xfb])
const parte = (id: string, c: number[], marcas = 0) => [...texto(id), 0, 0, 0, c.length, 0, marcas, ...c]
const imagen = [0xff, 0xd8, 0xff, 0, 7]

test('encuentra la imagen en cada versión de las etiquetas', () => {
  const apic = [0, ...texto('image/jpeg'), 0, 3, ...texto('tapa'), 0, ...imagen]
  const titulo = parte('TIT2', [0, 65])
  assert.deepEqual([...buscarImagen(id3(3, 0, [...titulo, ...parte('APIC', apic)]))!], imagen)
  assert.deepEqual([...buscarImagen(id3(4, 0, [...titulo, ...parte('APIC', [0, 0, 0, 9, ...apic], 1)]))!], imagen)
  // Descripción en UTF-16.
  assert.deepEqual([...buscarImagen(id3(3, 0, parte('APIC', [1, ...texto('image/png'), 0, 3, 0xff, 0xfe, 65, 0, 0, 0, ...imagen])))!], imagen)
  assert.deepEqual([...buscarImagen(id3(2, 0, [...texto('PIC'), 0, 0, 11, 0, ...texto('JPG'), 3, 0, ...imagen]))!], imagen)
})

test('sin imagen, o dañado, no falla', () => {
  assert.equal(buscarImagen(new Uint8Array([0xff, 0xfb, 0, 0])), null)
  assert.equal(buscarImagen(id3(3, 0, parte('TIT2', [0, 65]))), null)
  assert.equal(buscarImagen(id3(3, 0, [...texto('APIC'), 255, 255, 255, 255, 0, 0, 0])), null)
  assert.equal(buscarImagen(id3(9, 0, [1, 2, 3])), null)
})
