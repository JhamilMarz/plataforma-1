import assert from 'node:assert/strict'
import { test } from 'node:test'
import { aDecimal, cantidad, centavos, decimal, dinero, redondear, separadorDeMiles } from './numeros.ts'

test('entiende los números como se escriben en cada país', () => {
  for (const [t, n] of [['12,5', '12.5'], ['12.50', '12.50'], ['1.234,50', '1234.50'], ['1,234.50', '1234.50'], ['1.234.567', '1234567'],
    ['Bs 1 500', '1500'], ['$12', '12'], ['US$ 3,20', '3.20'], ['30 %', '30'], ['-4', '-4'], ['.5', '0.5'], ['abc', null], ['', null], ['1-2', null]] as const) {
    assert.equal(aDecimal(t), n, t)
  }
  assert.equal(aDecimal('1.500', '.'), '1500')
})

test('una columna aclara qué separa los miles', () => {
  assert.equal(separadorDeMiles(['1.500', '12,5']), '.')
  assert.equal(separadorDeMiles(['1.500', '12.5']), ',')
  assert.equal(separadorDeMiles(['1.500', '2.000']), '.')
  assert.equal(separadorDeMiles(['0.500']), ',')
  assert.equal(separadorDeMiles(['10', '20']), undefined)
})

test('los importes se redondean como en el servidor', () => {
  assert.equal(centavos('3', '0.335'), 101)
  assert.equal(centavos('1,005', '100'), 10050)
  assert.equal(centavos('0.1', '0.2'), 2)
  assert.equal(centavos('', '5'), 0)
  assert.equal(redondear(12.100000000000001, 2), '12.1')
  assert.equal(redondear(100, 0), '100')
  assert.equal(redondear(1.005, 2), '1.01')
})

test('escribe cantidades y dinero', () => {
  assert.equal(cantidad('1234.5'), '1.234,5')
  assert.equal(dinero({}, '1234.5'), '1.234,50')
  assert.match(dinero({ moneda: 'BOB' }, '1234.5'), /1\.234,50/)
  assert.equal(decimal(2)('1,234'), 'Usa hasta 2 decimales.')
  assert.equal(decimal(2)('-1'), 'No puede ser negativo.')
  assert.equal(decimal(3)('1,234'), '')
})
