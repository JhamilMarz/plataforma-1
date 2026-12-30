import assert from 'node:assert/strict'
import { test } from 'node:test'
import { decodificar, interpretar, leerCsv } from './importar.ts'

test('separa por el signo que use el archivo, con comillas y saltos dentro', () => {
  assert.deepEqual(leerCsv('\uFEFFa;b\r\n"x;1";"di ""hola""\ny"\r\n'), [['a', 'b'], ['x;1', 'di "hola"\ny']])
  assert.deepEqual(leerCsv('a,b\n1,'), [['a', 'b'], ['1', '']])
  assert.deepEqual(leerCsv('a\tb'), [['a', 'b']])
  assert.deepEqual(leerCsv(''), [])
})

test('reconoce los títulos de Excel y de Google', () => {
  const uno = interpretar(leerCsv('Correo electrónico;Nombre;Apellidos;Teléfono celular;Compañía\nana@sol.example;Ana;Quispe;70000001;Sol\n;;;;\n;;;00591 7;Luna'))
  assert.deepEqual(uno.contactos.map((c) => [c.nombre, c.telefono, c.correo, c.empresa]), [['Ana Quispe', '70000001', 'ana@sol.example', 'Sol'], ['Luna', '+591 7', '', 'Luna']])
  assert.deepEqual(uno.filas, [2, 4])
  const dos = interpretar(leerCsv('First Name,Last Name,Organization Name,E-mail 1 - Label,E-mail 1 - Value,Phone 1 - Label,Phone 1 - Value\nBruno,Costa,,Casa,b@sol.example,Mobile,+55 11 ::: +55 12'))
  assert.deepEqual([dos.contactos[0]!.nombre, dos.contactos[0]!.correo, dos.contactos[0]!.telefono], ['Bruno Costa', 'b@sol.example', '+55 11'])
})

test('sin títulos usa el orden', () => {
  const r = interpretar(leerCsv('Ana,70000001,ana@sol.example,Sol\nLuis,70000002'))
  assert.equal(r.conTitulos, false)
  assert.deepEqual(r.contactos.map((c) => c.nombre + c.telefono), ['Ana70000001', 'Luis70000002'])
})

test('entiende los acentos que guarda Excel', () => {
  assert.equal(decodificar(new Uint8Array([0x4a, 0x6f, 0x73, 0xe9]).buffer), 'José')
  assert.equal(decodificar(new TextEncoder().encode('José').buffer as ArrayBuffer), 'José')
})
