import assert from 'node:assert/strict'
import { test } from 'node:test'
import { revisarAlergias } from './alergias.ts'
import { conDescuento, deHora, dinero, enPalabras, hora, minutoEn, semanaDe, turnos, whatsapp } from './comun.ts'
import { aCSV } from './csv.ts'
import type { Cita } from './tipos.gen.ts'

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

test('avisa si la receta coincide con una alergia', () => {
  const avisos = (escrito: string, alergias: string) => revisarAlergias(escrito, alergias).map((c) => `${c.escrito}<${c.alergia}`).join(' ')
  assert.equal(avisos('Ibuprofeno 400 mg cada 8 horas', 'Ibuprofeno'), 'ibuprofeno<ibuprofeno')
  assert.equal(avisos('Amoxicilina 500 mg. AMOXICILINA', 'penicilinas, látex'), 'amoxicilina<penicilina')
  assert.equal(avisos('Diclofenaco 50 mg', 'alérgico a la Aspirina'), 'diclofenaco<aspirina')
  assert.equal(avisos('Se colocó anestesia con lidocaína', 'Lidocaína'), 'anestesia<lidocaina lidocaina<lidocaina')
  assert.equal(avisos('Suspensión de Zolpibén', 'zolpiben'), 'zolpiben<zolpiben') // fuera de las listas
  for (const [a, b] of [['Paracetamol 500 mg', 'Ibuprofeno'], ['Amoxicilina', ''], ['Amoxicilina', 'Ninguna conocida'], ['Alergia al medicamento', 'Alergia a medicamentos'], ['', 'Penicilina']] as const) assert.equal(avisos(a, b), '')
})
test('los turnos muestran lo ocupado', () => {
  const cita = (id: string, especialista_id: string, inicio: number, minutos: number, estado = 'programada') => ({ id, especialista_id, inicio, minutos, estado }) as Cita
  const citas = [cita('1', 'a', 540, 30), cita('2', 'b', 570, 60), cita('3', 'a', 600, 30, 'cancelada')]
  const ver = (d: object) => turnos(citas, { especialista: 'a', minutos: 30, abre: 540, cierra: 660, sillones: 0, ...d }).map((t) => t.estado).join(' ')
  assert.equal(ver({}), 'especialista libre libre libre')
  assert.equal(ver({ sillones: 1 }), 'especialista sillones sillones libre')
  assert.equal(ver({ cita: '1' }), 'libre libre libre libre')
  assert.equal(ver({ desde: 600 }), 'paso paso libre libre')
  assert.equal(ver({ minutos: 90 }), 'especialista libre')
  assert.equal(minutoEn('America/La_Paz', new Date('2026-12-30T03:05:00Z')), 23 * 60 + 5)
})
test('el monto en palabras', () => {
  for (const [n, t] of [['0.05', 'Cero con 05/100'], ['1', 'Uno con 00/100'], ['100', 'Cien con 00/100'], ['1250.5', 'Mil doscientos cincuenta con 50/100'], ['21031', 'Veintiún mil treinta y uno con 00/100'],
    ['1000000', 'Un millón con 00/100'], ['531116.99', 'Quinientos treinta y un mil ciento dieciséis con 99/100']] as const) assert.equal(enPalabras(n), t)
})
test('el CSV no ejecuta fórmulas', () => {
  assert.equal(aCSV([['=1+1', 'a;b', '-5,20', 3]]), "\ufeff'=1+1;\"a;b\";-5,20;3")
})
