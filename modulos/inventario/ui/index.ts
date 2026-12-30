import type { DefinicionModulo } from '@plataforma/ui'
import Almacenes from './Almacenes.svelte'
import Caja from './Caja.svelte'
import Clientes from './Clientes.svelte'
import Compras from './Compras.svelte'
import EditarProducto from './EditarProducto.svelte'
import Importar from './Importar.svelte'
import Inicio from './Inicio.svelte'
import Movimientos from './Movimientos.svelte'
import Producto from './Producto.svelte'
import Productos from './Productos.svelte'
import Proveedores from './Proveedores.svelte'
import Reportes from './Reportes.svelte'
import Vender from './Vender.svelte'
import Ventas from './Ventas.svelte'

export default {
  id: 'inventario',
  pantallas: {
    '/': Inicio,
    '/vender': Vender,
    '/caja': Caja,
    '/caja/:id': Caja,
    '/productos': Productos,
    '/productos/ver/:vista': Productos,
    '/productos/nuevo': EditarProducto,
    '/productos/importar': Importar,
    '/productos/:id': Producto,
    '/productos/:id/editar': EditarProducto,
    // Ordenes.svelte elige entre lista, ficha y formulario.
    '/ventas': Ventas,
    '/ventas/:id': Ventas,
    '/ventas/:id/:accion': Ventas,
    '/compras': Compras,
    '/compras/:id': Compras,
    '/compras/:id/:accion': Compras,
    '/clientes': Clientes,
    '/clientes/:id': Clientes,
    '/proveedores': Proveedores,
    '/proveedores/:id': Proveedores,
    '/movimientos': Movimientos,
    '/reportes': Reportes,
    '/almacenes': Almacenes,
  },
} satisfies DefinicionModulo
