import assert from 'node:assert/strict'
import { test } from 'node:test'
import { aCSV, paraExcel } from './archivos.ts'

test('el CSV se abre bien en Excel y no ejecuta fórmulas', () => {
  assert.equal(aCSV([['a;b', 'di "hola"', 5], ['=1+1', '-3,5', '-x']]), '\ufeff"a;b";"di ""hola""";5\r\n\'=1+1;-3,5;\'-x')
  assert.equal(paraExcel('12.50'), '12,50')
  assert.equal(paraExcel(null), '')
})
