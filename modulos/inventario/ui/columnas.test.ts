import assert from 'node:assert/strict'
import { test } from 'node:test'
import { armar, filaDeTitulos, reconocer } from './columnas.ts'

test('reconoce los títulos en varios idiomas', () => {
  assert.deepEqual(reconocer(['Código', 'Descripción', 'Precio de Venta', 'STOCK', 'Observación']), ['sku', 'nombre', 'precio', 'existencia', ''])
  assert.deepEqual(reconocer(['Item Name', 'SKU', 'Rate', 'Purchase Rate', 'Stock On Hand', 'Reorder Point']), ['nombre', 'sku', 'precio', 'costo', 'existencia', 'minimo'])
  assert.deepEqual(reconocer(['Produto', 'Preço', 'Custo', 'Estoque']), ['nombre', 'precio', 'costo', 'existencia'])
  // Dos columnas no pueden ser el mismo dato.
  assert.deepEqual(reconocer(['SKU', 'Código', 'Nombre', 'Producto']), ['sku', '', 'nombre', ''])
})

test('salta el encabezado que ponen algunos sistemas', () => {
  assert.equal(filaDeTitulos([['Mi empresa'], ['Lista al 30/12'], ['Codigo', 'Producto', 'Precio'], ['1', 'Café', 5]]), 2)
  assert.equal(filaDeTitulos([['Producto'], ['Café']]), 0)
  assert.equal(filaDeTitulos([['x', 'y'], ['1', '2']]), 0)
})

test('arma las filas con los números ya convertidos', () => {
  const filas = armar([[7770000000011, 'Café', '1.500,50', 3.14159, ''], ['A', 'Té', '20', 'muchos', 'x']], ['sku', 'nombre', 'precio', 'existencia', 'categoria'])
  assert.deepEqual(filas, [{ sku: '7770000000011', nombre: 'Café', precio: '1500.5', existencia: '3.142' }, { sku: 'A', nombre: 'Té', precio: '20', existencia: 'muchos', categoria: 'x' }])
})
