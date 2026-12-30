import assert from 'node:assert/strict'
import { test } from 'node:test'
import { agregar, anterior, cambiarOrden, depurar, empezar, mover, proximas, quitar, saltar, siguiente, vacia, type Cola } from './cola.ts'

const ids = ['a', 'b', 'c', 'd']
const sig = (c: Cola, repetir: 'no' | 'todas' | 'una' = 'no', solo = true) => siguiente(c, repetir, false, solo)

test('suena desde la elegida hasta el final y se detiene', () => {
  let c: Cola | null = empezar(ids, 'c', false)
  assert.deepEqual(proximas(c), ['d'])
  c = sig(c)
  assert.equal(c!.actual, 'd')
  assert.equal(sig(c!), null)
  assert.equal(sig(vacia), null)
  assert.equal(empezar([], null, true), vacia)
})

test('repetir todas vuelve al inicio, y repetir una solo si terminó sola', () => {
  const c = empezar(ids, 'd', false)
  assert.equal(sig(c, 'todas')!.actual, 'a')
  assert.equal(sig(c, 'una')!.actual, 'd')
  assert.equal(sig(empezar(ids, 'a', false), 'una', false)!.actual, 'b')
})

test('aleatorio suena todas una sola vez, y apagarlo sigue en el orden original', () => {
  for (let vez = 0; vez < 50; vez++) {
    let c: Cola | null = empezar(ids, 'b', true)
    assert.equal(c.actual, 'b')
    const oidas: string[] = []
    while (c) { oidas.push(c.actual!); c = siguiente(c, 'no', true, true) }
    assert.deepEqual(oidas.toSorted(), ids)
  }
  const c = cambiarOrden(cambiarOrden(empezar(ids, 'b', false), true), false)
  assert.equal(c.actual, 'b')
  assert.deepEqual(proximas(c), ['c', 'd'])
})

test('lo agregado a mano suena antes, y después sigue el álbum', () => {
  let c = agregar(empezar(ids, 'a', false), ['x', 'y'], false)
  c = agregar(c, ['z'], true)
  assert.deepEqual(proximas(c), ['z', 'x', 'y', 'b', 'c', 'd'])
  c = sig(c)!
  assert.equal(c.actual, 'z')
  assert.equal(anterior(c).actual, 'a')
  assert.equal(agregar(vacia, ['x', 'y'], false).actual, 'x')
})

test('anterior no pasa del comienzo', () => {
  assert.equal(anterior(empezar(ids, 'c', false)).actual, 'b')
  assert.equal(anterior(empezar(ids, 'a', false)).actual, 'a')
})

test('ordenar, quitar y saltar en lo que falta', () => {
  const c = agregar(empezar(ids, 'a', false), ['x', 'y'], false) // x y | b c d
  assert.deepEqual(proximas(mover(c, 0, 3)), ['y', 'b', 'c', 'x', 'd'])
  assert.equal(mover(c, 0, 3).manual.length, 1)
  assert.deepEqual(proximas(mover(c, 4, 0)), ['d', 'x', 'y', 'b', 'c'])
  assert.deepEqual(proximas(mover(c, 4, 9)), proximas(c))
  assert.deepEqual(proximas(quitar(c, 1)), ['x', 'b', 'c', 'd'])
  assert.deepEqual(proximas(quitar(c, 2)), ['x', 'y', 'c', 'd'])
  assert.deepEqual(proximas(saltar(c, 1)), ['b', 'c', 'd'])
  assert.equal(saltar(c, 3).actual, 'c')
  assert.deepEqual(proximas(saltar(c, 3)), ['d'])
})

test('una canción eliminada desaparece sin perder el lugar', () => {
  const c = depurar(agregar(empezar(ids, 'c', false), ['a'], false), (x) => x !== 'a')
  assert.equal(c.actual, 'c')
  assert.deepEqual(proximas(c), ['d'])
  assert.equal(anterior(c).actual, 'b')
})
