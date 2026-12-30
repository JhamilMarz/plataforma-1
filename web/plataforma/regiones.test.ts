import assert from 'node:assert/strict'
import { test } from 'node:test'
import { opcionesMoneda, opcionesPais, opcionesZona, paisProbable, regionDe } from './regiones.ts'

test('reconoce el país sin pedir la ubicación', () => {
  assert.equal(paisProbable('America/La_Paz', 'en-US'), 'BO')
  assert.equal(paisProbable('America/Argentina/Cordoba', 'es'), 'AR')
  assert.equal(paisProbable('Etc/UTC', 'es-PE'), 'PE')
  assert.equal(paisProbable('Europe/Madrid', 'es-ES'), '')
})

test('da la moneda y la zona de cada país', () => {
  assert.deepEqual(regionDe('BR', 'America/Manaus'), { moneda: 'BRL', zona: 'America/Manaus' })
  assert.deepEqual(regionDe('BR', 'America/Lima'), { moneda: 'BRL', zona: 'America/Sao_Paulo' })
  for (const { id } of opcionesPais) {
    const { moneda, zona } = regionDe(id, '')
    assert.match(moneda, /^[A-Z]{3}$/)
    assert.ok(new Intl.DateTimeFormat('es', { timeZone: zona }))
  }
})

test('conserva lo elegido aunque no esté en la lista', () => {
  assert.ok(opcionesMoneda('EUR').some((o) => o.id === 'EUR'))
  assert.ok(opcionesZona('Europe/Madrid').some((o) => o.id === 'Europe/Madrid'))
})
