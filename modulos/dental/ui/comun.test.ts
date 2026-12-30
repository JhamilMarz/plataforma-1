import assert from 'node:assert/strict'
import { test } from 'node:test'
import { conDescuento, deHora, dinero, hora, semanaDe, whatsapp } from './comun.ts'

test('el descuento redondea igual que el servidor', () => {
  assert.equal(conDescuento('199.99', '10'), 17999)
  assert.equal(conDescuento('0.05', '10'), 5) // 4,5 centavos sube a 5
  assert.equal(conDescuento('100', '33.33'), 6667)
  assert.equal(conDescuento('100', '100'), 0)
})
test('horas y dinero', () => {
  assert.equal(hora(510), '08:30')
  assert.equal(deHora('08:30'), 510)
  assert.equal(dinero('1250.5', 'Bs'), 'Bs 1.250,50')
})
test('la semana empieza el lunes', () => {
  const sumar = (f: string, n: number) => new Date(Date.parse(`${f}T00:00:00Z`) + n * 864e5).toISOString().slice(0, 10)
  assert.equal(semanaDe('2027-01-03', sumar)[0], '2026-12-28')
  assert.equal(semanaDe('2026-12-28', sumar)[6], '2027-01-03')
})
test('WhatsApp agrega el código de país si falta', () => {
  const a = { codigo_pais: '591' }
  assert.equal(whatsapp('700-00000', a, 'Hola, Ana'), 'https://wa.me/59170000000?text=Hola%2C%20Ana')
  assert.equal(whatsapp('+51 900 000 000', a, 'x'), 'https://wa.me/51900000000?text=x')
  assert.equal(whatsapp('', a, 'x'), '')
})
