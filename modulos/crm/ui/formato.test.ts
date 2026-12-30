import assert from 'node:assert/strict'
import { test } from 'node:test'
import { cambio, cercano, completar, dinero, lapso, nombreMes, periodo, porcentaje, sumar, whatsapp } from './formato.ts'

test('las cuentas de una cotización son las del servidor', () => {
  // Los mismos números que TestCotizaciones.
  const lineas = [{ cantidad: '3', precio: '33.33' }, { cantidad: '0,5', precio: '0.25' }]
  assert.deepEqual(sumar(lineas, '10'), { importes: ['99.99', '0.13'], subtotal: '100.12', total: '90.11' })
  assert.equal(sumar([{ cantidad: '1', precio: '' }, { cantidad: 'x', precio: '5' }], '').total, '0.00')
  assert.equal(sumar([{ cantidad: '999999', precio: '9999.99' }], '0').total, '9999980000.01')
  assert.equal(sumar([{ cantidad: '1', precio: '10' }], '150').total, '0.00')
})

test('WhatsApp solo con código de país', () => {
  assert.equal(whatsapp('+591 700-00 001', 'Hola & chau'), 'https://wa.me/59170000001?text=Hola%20%26%20chau')
  assert.equal(whatsapp('70000001'), '')
  assert.equal(whatsapp('0 700-00001', '', '+591'), 'https://wa.me/59170000001')
  assert.equal(whatsapp('+55 11', '', '+591'), 'https://wa.me/5511')
  assert.equal(whatsapp('', '', '+591'), '')
})

test('mensajes listos y esperas', () => {
  assert.equal(completar('Hola, {cliente}. {otro}', { cliente: 'Ana' }), 'Hola, Ana. {otro}')
  assert.equal(completar('¿Pensaste en {venta}?', { venta: '' }), null)
  assert.deepEqual([0, 59, 60, 47 * 60, 48 * 60].map(lapso), ['menos de 1 min', '59 min', '1 h', '47 h', '2 días'])
})

test('fechas cercanas y periodos', () => {
  assert.deepEqual(['2026-03-01', '2026-02-28', '2026-03-02', '2026-03-05', '2026-02-26', '2026-04-01'].map((d) => cercano(d, '2026-03-01')), ['hoy', 'ayer', 'mañana', 'en 4 días', 'hace 3 días', ''])
  assert.deepEqual(periodo('mes', '2026-02-10'), { desde: '2026-02-01', hasta: '2026-02-28' })
  assert.deepEqual(periodo('pasado', '2026-01-31'), { desde: '2025-12-01', hasta: '2025-12-31' })
  assert.deepEqual(periodo('trimestre', '2026-01-31'), { desde: '2025-11-01', hasta: '2026-01-31' })
  assert.equal(nombreMes('2026-03'), 'mar')
})

test('dinero y porcentajes', () => {
  assert.equal(dinero('1250.50', 'Bs'), 'Bs 1.250,5')
  assert.equal(porcentaje(1, 3), 33)
  assert.equal(porcentaje(5, 0), null)
  assert.equal(cambio(150, 100), 50)
  assert.equal(cambio(5, 0), undefined)
})
