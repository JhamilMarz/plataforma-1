<script lang="ts">
  import { Agenda as Mes, Aviso, Boton, Cabecera, Icono, Pestanas, Seleccion, Vacio, comoError, escribirFecha, notificar, sumarDias, sumarMeses, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import FichaCita from './FichaCita.svelte'
  import Rejilla from './Rejilla.svelte'
  import VentanaCita from './VentanaCita.svelte'
  import { hora, minutoEn, semanaDe } from './comun.ts'
  import type { Cita } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let vista = $state('dia')
  let fecha = $state('')
  let quien = $state('')
  let citas = $state.raw<Cita[]>([])
  let error = $state('')
  let editando = $state.raw<Partial<Cita> | null>(null)
  let abierta = $state.raw<Cita | null>(null)
  let pedido = 0
  const agenda = $derived(m.puede('dental.agendar'))

  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => { base = b; fecha = b.hoy }, (e) => (error = comoError(e).message))

  const semana = $derived(fecha ? semanaDe(fecha, sumarDias) : [])
  const [desde, hasta] = $derived(vista === 'dia' ? [fecha, fecha] : vista === 'semana' ? [semana[0]!, semana[6]!] : [`${fecha.slice(0, 7)}-01`, sumarDias(sumarMeses(`${fecha.slice(0, 7)}-01`, 1), -1)])
  $effect(() => { if (desde && hasta) traer(desde, hasta) })

  async function traer(a = desde, b = hasta) {
    const este = ++pedido
    try {
      const r = await m.api.get<Cita[]>('/citas', { desde: a, hasta: b })
      if (este === pedido) [citas, error] = [r, '']
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    }
  }
  const visibles = $derived(quien ? citas.filter((c) => c.especialista_id === quien) : citas)
  const especialistas = $derived((base?.especialistas ?? []).filter((p) => p.activo || citas.some((c) => c.especialista_id === p.id)))
  const color = (c: Cita) => base?.especialistas.find((p) => p.id === c.especialista_id)?.color ?? 1
  const columnas = $derived(vista === 'semana'
    ? semana.map((d) => ({ id: d, titulo: escribirFecha(d, 'larga').split(',')[0]!, detalle: d.slice(8), hoy: d === base?.hoy }))
    : especialistas.filter((p) => !quien || p.id === quien).map((p) => ({ id: p.id, titulo: p.nombre, color: p.color })))

  let minuto = $state(0)
  $effect(() => {
    minuto = minutoEn(m.empresa.zona)
    const reloj = setInterval(() => (minuto = minutoEn(m.empresa.zona)), 60_000)
    return () => clearInterval(reloj)
  })
  const ahora = $derived({ minuto, columnas: vista === 'semana' ? [base?.hoy ?? ''] : fecha === base?.hoy ? columnas.map((c) => c.id) : [] })

  function mover(n: number) { fecha = vista === 'mes' ? sumarMeses(fecha, n) : sumarDias(fecha, vista === 'semana' ? 7 * n : n) }
  const nueva = (columna: string, inicio: number) => (editando = vista === 'semana' ? { fecha: columna, inicio, especialista_id: quien || undefined } : { fecha, inicio, especialista_id: columna })
  async function cambiarHora(c: Cita, columna: string, inicio: number) {
    const datos = { paciente_id: c.paciente_id, especialista_id: vista === 'semana' ? c.especialista_id : columna, fecha: vista === 'semana' ? columna : c.fecha, inicio, minutos: c.minutos, motivo: c.motivo }
    if (datos.inicio === c.inicio && datos.fecha === c.fecha && datos.especialista_id === c.especialista_id) return
    try {
      await m.api.put(`/citas/${c.id}`, datos)
      notificar(`${c.paciente} pasó a las ${hora(inicio)}`)
      await traer()
    } catch (e) {
      const x = comoError(e)
      error = x.campos.inicio ?? x.message
    }
  }
</script>

<Cabecera titulo="Agenda" accion={agenda && especialistas.length > 0 ? { texto: 'Nueva cita', onclick: () => (editando = { fecha, especialista_id: quien || undefined }) } : undefined} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if base && especialistas.length === 0}
  <Vacio titulo="Agrega a quienes atienden" detalle="La agenda muestra una columna por especialista." icono="personas" accion={m.puede('dental.configurar') ? { texto: 'Ir a Ajustes', href: m.enlace('/ajustes') } : undefined} />
{:else if base}
  <Pestanas etiqueta="Vista" bind:valor={vista} opciones={[{ id: 'dia', texto: 'Día' }, { id: 'semana', texto: 'Semana' }, { id: 'mes', texto: 'Mes' }]} />
  <div class="barra">
    {#if vista !== 'mes'}
      <Boton onclick={() => (fecha = base!.hoy)}>Hoy</Boton>
      <button type="button" aria-label="Anterior" onclick={() => mover(-1)}><Icono nombre="izquierda" /></button>
      <button type="button" aria-label="Siguiente" onclick={() => mover(1)}><Icono nombre="derecha" /></button>
      <h2>{vista === 'dia' ? escribirFecha(fecha, 'larga') : `${escribirFecha(semana[0]!)} – ${escribirFecha(semana[6]!)}`}</h2>
    {/if}
    <div class="quien"><Seleccion etiqueta="Atiende" vacio="Todos" opciones={especialistas.map((p) => ({ id: p.id, texto: p.nombre }))} bind:valor={quien} /></div>
  </div>
  {#if vista === 'mes'}
    <Mes bind:mes={fecha} eventos={visibles.map((c) => ({ id: c.id, fecha: c.fecha, hora: hora(c.inicio), texto: c.paciente, tipo: c.estado === 'en_sala' ? 'alerta' : c.estado === 'atendida' ? 'bien' : c.estado === 'cancelada' || c.estado === 'no_asistio' ? 'inactivo' : undefined }))}
      alElegir={(e) => (abierta = citas.find((c) => c.id === e.id) ?? null)} alElegirDia={(d) => { fecha = d; vista = 'dia' }} />
  {:else}
    <Rejilla {columnas} citas={visibles} columnaDe={(c) => (vista === 'semana' ? c.fecha : c.especialista_id)} colorDe={color} abre={base.ajustes.abre} cierra={base.ajustes.cierra} {ahora}
      alCrear={agenda ? nueva : undefined} alElegir={(c) => (abierta = c)} alMover={agenda ? cambiarHora : undefined} />
  {/if}
{/if}

{#if base && abierta}
  <FichaCita {m} {base} cita={abierta} alCambiar={(c) => { abierta = c; traer() }} alEditar={() => { editando = abierta; abierta = null }} alCerrar={() => (abierta = null)} />
{/if}
{#if base && editando}
  <VentanaCita {m} {base} inicial={editando} alGuardar={() => { editando = null; traer() }} alCerrar={() => (editando = null)} />
{/if}

<style>
  .barra { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2); margin-bottom: var(--e3); }
  .barra > button { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); cursor: pointer; }
  .barra > button:hover { background: var(--tenue); }
  h2 { margin: 0 var(--e2); font-size: 1.0625rem; font-weight: 600; }
  h2::first-letter { text-transform: uppercase; }
  .quien { margin-left: auto; min-width: 13rem; }
  .quien :global([data-campo]) { grid-template-columns: auto 1fr; align-items: center; gap: var(--e2); }
  @media (max-width: 599px) { .quien { width: 100%; } h2 { flex: 1 1 100%; order: -1; margin: 0; } }
</style>
