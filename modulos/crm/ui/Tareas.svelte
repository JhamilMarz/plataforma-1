<script lang="ts">
  import { Agenda, Aviso, Cabecera, Paginador, Pestanas, comoError, crearLista, hoy, sumarDias, sumarMeses, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import ListaTareas from './ListaTareas.svelte'
  import Quien from './Quien.svelte'
  import VentanaTarea from './VentanaTarea.svelte'
  import { mirada } from './base.svelte.ts'
  import type { Tarea } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let ver = $state('hoy')
  let mes = $state(hoy())
  let fecha = $state<string | null>(null) // null: ventana cerrada
  let editando = $state<Tarea | null>(null)

  const lista = crearLista((c) => m.api.get<Pagina<Tarea>>('/tareas', c), {
    filtros: () => ({ ver: ver === 'mes' ? 'hoy' : ver, hoy: hoy(), responsable: mirada.quien }),
    contar: async (f) => (await m.api.get<{ total: number }>('/tareas/total', f)).total,
  })

  let delMes = $state.raw<Tarea[]>([])
  let error = $state('')
  let vuelta = $state(0)
  const inicio = $derived(`${mes.slice(0, 7)}-01`)
  $effect(() => {
    if (ver !== 'mes') return
    vuelta
    let vigente = true
    // La cuadrícula muestra también días del mes anterior y del siguiente.
    m.api.get<Tarea[]>('/tareas/agenda', { desde: sumarDias(inicio, -7), hasta: sumarDias(sumarMeses(inicio, 1), 7), responsable: mirada.quien }).then(
      (t) => { if (vigente) [delMes, error] = [t, ''] },
      (e) => { if (vigente) error = comoError(e).message },
    )
    return () => { vigente = false }
  })
  function recargar() {
    vuelta++
    lista.recargar()
  }
  const vacias: Record<string, string> = { hoy: 'Estás al día.', proximas: 'No hay nada agendado para después.', hechas: 'Todavía no hay tareas terminadas.' }
</script>

<Cabecera titulo="Tareas" accion={m.puede('crm.editar') ? { texto: 'Nueva tarea', onclick: () => (fecha = hoy()) } : undefined}><Quien {m} /></Cabecera>
<Pestanas etiqueta="Qué tareas ver" bind:valor={ver} opciones={[{ id: 'hoy', texto: 'Para hoy' }, { id: 'proximas', texto: 'Próximas' }, { id: 'mes', texto: 'Mes' }, { id: 'hechas', texto: 'Terminadas' }]} />

{#if ver === 'mes'}
  {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
  <Agenda bind:mes eventos={delMes.map((t) => ({ id: t.id, fecha: t.vence, hora: t.hora || undefined, texto: t.titulo, tipo: t.hecha_en ? 'inactivo' : t.vence < hoy() ? 'alerta' : undefined }))}
    alElegirDia={m.puede('crm.editar') ? (d) => (fecha = d) : undefined}
    alElegir={(e) => { const t = delMes.find((x) => x.id === e.id); if (t && !t.hecha_en && m.puede('crm.editar')) editando = t }} />
{:else}
  {#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
  {#if lista.items.length > 0}
    <ListaTareas {m} tareas={lista.items} alCambiar={recargar} />
    <Paginador {lista} />
  {:else if !lista.cargando && !lista.error}<Aviso>{vacias[ver]}</Aviso>{/if}
{/if}

{#if fecha !== null}<VentanaTarea {m} {fecha} alGuardar={() => { fecha = null; recargar() }} alCerrar={() => (fecha = null)} />{/if}
{#if editando}<VentanaTarea {m} tarea={editando} alGuardar={() => { editando = null; recargar() }} alCerrar={() => (editando = null)} />{/if}
