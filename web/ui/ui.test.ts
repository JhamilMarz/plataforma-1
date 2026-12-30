// Reglas sin pantalla: fechas, validación y escalas. Se ejecutan con Node.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { codigoTelefono, simboloMoneda } from './region.ts'
import { semanas, sumarDias, sumarMeses } from './fechas.ts'
import { marcas } from './graficas/escala.ts'
import { correo, entreFechas, igualA, largo, numero, requerido, validar } from './validar.ts'

test('sumar conserva el día y cruza meses y años', () => {
  assert.equal(sumarDias('2026-12-31', 1), '2027-01-01')
  assert.equal(sumarDias('2028-03-01', -1), '2028-02-29')
  assert.equal(sumarMeses('2026-01-31', 1), '2026-02-28')
  assert.equal(sumarMeses('2026-01-15', -1), '2025-12-15')
})

test('las semanas van de lunes a domingo y cubren el mes', () => {
  const s = semanas('2026-12-26')
  assert.equal(s[0]![0], '2026-11-30')
  assert.equal(s.at(-1)![6], '2027-01-03')
  assert.equal(semanas('2027-02-10').length, 4) // febrero de 28 días que empieza en lunes
})

test('las reglas dejan pasar un campo vacío, salvo requerido', () => {
  for (const r of [correo(), largo(3, 5), numero(), entreFechas('2026-01-01', '')]) assert.equal(r('', {}), '')
  for (const v of ['', '  ', null, undefined, [], false]) assert.notEqual(requerido()(v, {}), '')
  assert.equal(requerido()(0, {}), '')
})

test('número acepta solo punto decimal y respeta sus límites', () => {
  const r = numero({ min: 0, max: 100 })
  for (const v of ['0', '12.5', '100', ' 7 ']) assert.equal(r(v, {}), '', v)
  for (const v of ['1,5', '1.234', '-1', '101', '1e2', '0x10', 'NaN']) assert.notEqual(r(v, {}), '', v)
  assert.match(numero({ decimales: 0 })('1.5', {}), /entero/)
})

test('validar da el primer error de cada campo', () => {
  const e = validar({ clave: 'abc', otra: 'x', correo: 'a@b' }, { clave: [requerido()], otra: [igualA('clave', 'No coincide.')], correo: [correo('Mal.'), largo(50, 60)] })
  assert.deepEqual(e, { otra: 'No coincide.', correo: 'Mal.' })
})

test('las marcas del eje son redondas y cubren los datos', () => {
  assert.deepEqual(marcas(0, 48200), [0, 20000, 40000, 60000])
  assert.deepEqual(marcas(-15, 40), [-20, 0, 20, 40])
  assert.deepEqual(marcas(0, 0.3), [0, 0.1, 0.2, 0.3])
  assert.equal(marcas(5, 5).length > 1, true)
})

test('la moneda y el teléfono salen de la empresa', () => {
  assert.deepEqual(['BOB', 'PEN', 'BRL', 'USD', 'x'].map(simboloMoneda), ['Bs', 'S/', 'R$', '$', 'x'])
  assert.deepEqual(['America/La_Paz', 'America/Argentina/Cordoba', 'Pacific/Honolulu', 'America/Mexico_City', 'UTC'].map(codigoTelefono), ['591', '54', '1', '52', ''])
})
