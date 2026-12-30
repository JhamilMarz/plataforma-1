import type { DefinicionModulo } from '@plataforma/ui'
import Agenda from './Agenda.svelte'
import Ajustes from './Ajustes.svelte'
import Atender from './Atender.svelte'
import Caja from './Caja.svelte'
import EditarPaciente from './EditarPaciente.svelte'
import EditarPresupuesto from './EditarPresupuesto.svelte'
import Finanzas from './Finanzas.svelte'
import ImprimirHistoria from './ImprimirHistoria.svelte'
import Inicio from './Inicio.svelte'
import Paciente from './Paciente.svelte'
import Pacientes from './Pacientes.svelte'
import Presupuesto from './Presupuesto.svelte'
import Presupuestos from './Presupuestos.svelte'
import Recibo from './Recibo.svelte'
import Reportes from './Reportes.svelte'
import VerCaja from './VerCaja.svelte'

export default {
  id: 'dental',
  pantallas: {
    '/': Inicio,
    '/agenda': Agenda,
    '/agenda/:cita/atender': Atender,
    '/pacientes': Pacientes,
    '/pacientes/nuevo': EditarPaciente,
    '/pacientes/:id': Paciente,
    '/pacientes/:id/editar': EditarPaciente,
    '/pacientes/:id/atender': Atender,
    '/pacientes/:id/presupuesto': EditarPresupuesto,
    '/pacientes/:id/imprimir': ImprimirHistoria,
    '/pacientes/:id/:parte': Paciente,
    '/presupuestos': Presupuestos,
    '/presupuestos/nuevo': EditarPresupuesto,
    '/presupuestos/:presupuesto': Presupuesto,
    '/presupuestos/:presupuesto/editar': EditarPresupuesto,
    '/caja': Caja,
    '/caja/por-cobrar': Caja,
    '/caja/:id': VerCaja,
    '/caja/recibos/:id': Recibo,
    '/finanzas': Finanzas,
    '/reportes': Reportes,
    '/ajustes': Ajustes,
  },
} satisfies DefinicionModulo
