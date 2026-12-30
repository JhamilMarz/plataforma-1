import assert from 'node:assert/strict'
import { test } from 'node:test'
import { crc32, deflateRawSync } from 'node:zlib'
import { ErrorHoja, leerCSV, leerHoja, numeroDeFila } from './hoja.ts'

const bytes = (t: string) => Buffer.from(t)

/** Arma un ZIP como el que guarda Excel. */
function zip(archivos: Record<string, string>) {
  const partes: Buffer[] = []
  const indice: Buffer[] = []
  let donde = 0
  for (const [nombre, texto] of Object.entries(archivos)) {
    const claro = Buffer.from(texto)
    const datos = deflateRawSync(claro)
    const comun = Buffer.alloc(26)
    comun.writeUInt16LE(20, 0)
    comun.writeUInt16LE(8, 4)
    comun.writeUInt32LE(crc32(claro), 10)
    comun.writeUInt32LE(datos.length, 14)
    comun.writeUInt32LE(claro.length, 18)
    comun.writeUInt16LE(nombre.length, 22)
    const local = Buffer.concat([bytes('PK\x03\x04'), comun, bytes(nombre), datos])
    const cola = Buffer.alloc(14)
    cola.writeUInt32LE(donde, 10)
    indice.push(Buffer.concat([bytes('PK\x01\x02\x14\x00'), comun, cola.subarray(0), bytes(nombre)]))
    partes.push(local)
    donde += local.length
  }
  const central = Buffer.concat(indice)
  const fin = Buffer.alloc(18)
  fin.writeUInt16LE(indice.length, 4)
  fin.writeUInt16LE(indice.length, 6)
  fin.writeUInt32LE(central.length, 8)
  fin.writeUInt32LE(donde, 12)
  return new Blob([Buffer.concat([...partes, central, bytes('PK\x05\x06'), fin])])
}

const libro = {
  'xl/workbook.xml': '<workbook><sheets><sheet name="Ayuda &amp; más" sheetId="4" r:id="rId7"/><sheet name="B" r:id="rId1"/></sheets></workbook>',
  'xl/_rels/workbook.xml.rels': '<Relationships><Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Target="worksheets/sheet9.xml" Id="rId7"/></Relationships>',
  'xl/sharedStrings.xml': '<sst><si><t>Nombre</t></si><si><r><t xml:space="preserve">Café </t></r><r><t>&amp; té &#xF1;</t></r></si><si/><si><t>Precio</t></si></sst>',
  'xl/worksheets/sheet9.xml': `<worksheet><cols><col min="1"/></cols><sheetData>
    <row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1" s="4" t="s"><v>3</v></c></row><row r="2"/>
    <row r="5"><c r="A5" t="s"><v>1</v></c><c r="B5" s="2"/><c r="C5"><v>12.100000000000001</v></c><c r="D5" t="inlineStr"><is><t>777</t></is></c><c r="AA5" t="e"><v>#N/A</v></c></row>
  </sheetData></worksheet>`,
}

test('lee la primera hoja de un Excel, con celdas vacías y textos con formato', async () => {
  const filas = await leerHoja(zip(libro), 100)
  assert.ok(filas.every((f) => numeroDeFila.get(f)))
  assert.deepEqual(filas[0], ['Nombre', '', 'Precio'])
  assert.deepEqual(filas[1]!.slice(0, 4), ['Café & té ñ', '', 12.100000000000001, '777'])
  assert.equal(filas[1]![26], '')
  assert.equal(filas.length, 2)
})

test('un archivo que no es Excel da un mensaje, no un fallo', async () => {
  await assert.rejects(leerHoja(new Blob(['PK\x03\x04 cualquier cosa']), 10), ErrorHoja)
  await assert.rejects(leerHoja(new Blob([new Uint8Array([0xd0, 0xcf, 0x11, 0xe0])]), 10), /antiguo/)
  await assert.rejects(leerHoja(new Blob(['a\n'.repeat(100)]), 10), /más de 10 filas/)
})

test('lee CSV con punto y coma, comillas y saltos de línea', () => {
  assert.deepEqual(leerCSV('sku;nombre\r\nA-1;"Uno; ""grande""\ny azul"\r\n\r\nB;Dos'), [['sku', 'nombre'], ['A-1', 'Uno; "grande"\ny azul'], ['B', 'Dos']])
  assert.deepEqual(leerCSV('a,b\n1,"2"'), [['a', 'b'], ['1', '2']])
})

test('entiende el CSV de Excel en español, que no es UTF-8', async () => {
  assert.deepEqual(await leerHoja(new Blob([new Uint8Array([0x43, 0x61, 0x66, 0xe9])]), 10), [['Café']])
  assert.deepEqual(await leerHoja(new Blob(['\ufeffCafé']), 10), [['Café']])
})
