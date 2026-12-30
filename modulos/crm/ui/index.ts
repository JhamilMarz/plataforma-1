import type { DefinicionModulo } from '@plataforma/ui'
import Ajustes from './Ajustes.svelte'
import Caso from './Caso.svelte'
import Casos from './Casos.svelte'
import Cliente from './Cliente.svelte'
import Clientes from './Clientes.svelte'
import Cotizacion from './Cotizacion.svelte'
import Equipo from './Equipo.svelte'
import Importar from './Importar.svelte'
import Inicio from './Inicio.svelte'
import Reportes from './Reportes.svelte'
import Tareas from './Tareas.svelte'
import Venta from './Venta.svelte'
import Ventas from './Ventas.svelte'

export default {
  id: 'crm',
  pantallas: {
    '/': Inicio,
    '/ventas': Ventas,
    '/ventas/:id': Venta,
    '/ventas/:id/cotizar': Cotizacion,
    '/cotizaciones/:cotizacion': Cotizacion,
    '/clientes': Clientes,
    '/clientes/importar': Importar,
    '/clientes/:id': Cliente,
    '/casos': Casos,
    '/casos/:id': Caso,
    '/tareas': Tareas,
    '/equipo': Equipo,
    '/reportes': Reportes,
    '/ajustes': Ajustes,
  },
} satisfies DefinicionModulo
