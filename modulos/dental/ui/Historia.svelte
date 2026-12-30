<!-- Todo lo que pasó con un paciente, de lo más nuevo a lo más antiguo. -->
<script lang="ts">
  import { Estado, Menu, Pestanas, Vacio, escribirFecha, notificar, type ContextoModulo } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import Anular from './Anular.svelte'
  import { ESTADOS, METODOS, TIPOS, dinero, estadoDe, hora, texto } from './comun.ts'
  import type { Cita, Clinica, Cuenta, Evolucion } from './tipos.gen.ts'
  let { m, base, clinica, cuenta, citas, alCambiar }: { m: ContextoModulo; base: Base; clinica: Clinica; cuenta: Cuenta; citas: Cita[]; alCambiar: () => void } = $props()

  let anulando = $state.raw<Evolucion | null>(null)
  let ver = $state('todo')
  const quien = (id: string) => base.especialistas.find((p) => p.id === id)?.nombre ?? ''

  interface Hecho { id: string; clase: string; fecha: string; titulo: string; lado: string; detalle?: string; href?: string; estado?: { texto: string; tipo: 'bien' | 'alerta' | 'inactivo' }; e?: Evolucion; tachado?: boolean }
  const hechos = $derived.by(() => {
    const r: Hecho[] = [
      ...clinica.evoluciones.map((e): Hecho => ({ id: e.id, clase: 'atenciones', fecha: e.fecha, titulo: 'Atención', lado: quien(e.especialista_id), e, tachado: Boolean(e.anulada_en), estado: e.anulada_en ? { texto: 'Anulada', tipo: 'inactivo' } : undefined })),
      // Lo marcado en un día va junto.
      ...[...new Set(clinica.marcado.map((x) => x.fecha))].map((fecha): Hecho => ({ id: `marcas-${fecha}`, clase: 'odontograma', fecha, titulo: 'Odontograma', lado: 'Se marcó', detalle: clinica.marcado.filter((x) => x.fecha === fecha)
        .map((x) => `${base.marcas.find((k) => k.id === x.marca)?.nombre ?? x.marca}: ${x.piezas.length === 1 ? 'pieza' : 'piezas'} ${x.piezas.join(', ')}`).join('. ') })),
      ...cuenta.presupuestos.filter((b) => !b.directo).map((b): Hecho => ({ id: b.id, clase: 'presupuestos', fecha: b.fecha, titulo: `Presupuesto ${b.numero}`, lado: dinero(b.total, base.moneda), href: m.enlace(`/presupuestos/${b.id}`), estado: estadoDe(b), detalle: b.motivo_rechazo })),
      ...cuenta.movimientos.map((x): Hecho => ({ id: x.id, clase: 'pagos', fecha: x.fecha, titulo: `${TIPOS[x.tipo]}, recibo ${x.numero}`, lado: `${dinero(x.monto, base.moneda)}, ${texto(METODOS, x.metodo)}`, detalle: x.concepto, href: m.enlace(`/caja/recibos/${x.id}`), tachado: Boolean(x.anulado_en), estado: x.anulado_en ? { texto: 'Anulado', tipo: 'inactivo' } : undefined })),
      // Las atendidas ya están como atención.
      ...citas.filter((c) => c.estado !== 'atendida').map((c): Hecho => ({ id: c.id, clase: 'citas', fecha: c.fecha, titulo: `Cita, ${hora(c.inicio)}`, lado: quien(c.especialista_id), detalle: [c.motivo, c.motivo_cancelacion].filter(Boolean).join('. '), estado: ESTADOS[c.estado] })),
    ]
    return r.sort((a, b) => (a.fecha < b.fecha ? 1 : a.fecha > b.fecha ? -1 : 0))
  })
  const PARTES = [['atenciones', 'Atenciones'], ['odontograma', 'Odontograma'], ['presupuestos', 'Presupuestos'], ['pagos', 'Pagos'], ['citas', 'Citas']] as const
  const opciones = $derived([{ id: 'todo', texto: 'Todo' }, ...PARTES.filter(([id]) => hechos.some((h) => h.clase === id)).map(([id, t]) => ({ id, texto: t }))])
  const visibles = $derived(ver === 'todo' ? hechos : hechos.filter((h) => h.clase === ver))
</script>

{#if hechos.length === 0}<Vacio titulo="Todavía no hay historia" detalle="Al atender queda escrito qué se hizo, quién y cuándo." icono="actividad" />
{:else}
  <Pestanas etiqueta="Qué ver" bind:valor={ver} {opciones} />
  <ol>
    {#each visibles as h, i (h.id)}
      {#if h.fecha !== visibles[i - 1]?.fecha}<li class="dia">{escribirFecha(h.fecha)}</li>{/if}
      <li class={[h.clase, { tachado: h.tachado }]}>
        <header>{#if h.href}<a href={h.href}>{h.titulo}</a>{:else}<strong>{h.titulo}</strong>{/if}<span>{h.lado}</span>
          {#if h.estado}<Estado tipo={h.estado.tipo}>{h.estado.texto}</Estado>{/if}
          {#if h.e && !h.e.anulada_en && m.puede('dental.atender')}<Menu etiqueta="Acciones de la atención" opciones={[{ texto: 'Anular', peligro: true, alElegir: () => (anulando = h.e!) }]} />{/if}</header>
        {#if h.detalle}<p>{h.detalle}</p>{/if}
        {#if h.e}
          {#if h.e.hecho.length > 0}<ul>{#each h.e.hecho as x, j (j)}<li>{x}</li>{/each}</ul>{/if}
          {#if h.e.nota}<p>{h.e.nota}</p>{/if}
          {#if h.e.indicaciones}<p><b>Indicaciones:</b> {h.e.indicaciones}</p>{/if}
          {#if h.e.anulada_en}<p><b>Motivo:</b> {h.e.motivo_anulacion}</p>{/if}
        {/if}
      </li>
    {/each}
  </ol>
{/if}

{#if anulando}
  <Anular titulo="¿Anular esta atención?" detalle="Lo hecho vuelve a estar pendiente, el odontograma vuelve atrás y se corrige la cuenta. El texto se conserva como anulado."
    alAnular={async (motivo) => { await m.api.put(`/evoluciones/${anulando!.id}/anular`, { motivo }); anulando = null; notificar('Atención anulada'); alCambiar() }} alCerrar={() => (anulando = null)} />
{/if}

<style>
  ol { display: grid; margin: 0; padding: 0; list-style: none; }
  ol > li { position: relative; padding: 0 0 var(--e3) var(--e5); border-left: 2px solid var(--borde); }
  ol > li:not(.dia)::before { content: ''; position: absolute; left: -0.4375rem; top: 0.75rem; width: 0.75rem; height: 0.75rem; border: 2px solid var(--borde-control); border-radius: 50%; background: var(--fondo); }
  ol > .atenciones::before { border-color: var(--acento) !important; background: var(--acento) !important; }
  ol > .pagos::before { border-color: var(--bien) !important; }
  .dia { padding: var(--e3) 0 var(--e1) var(--e5) !important; color: var(--texto-suave); font-size: 0.8125rem; font-weight: 600; }
  .tachado > :is(ul, p, header strong, header a) { color: var(--texto-suave); }
  .tachado > ul { text-decoration: line-through; }
  header { display: flex; flex-wrap: wrap; align-items: center; gap: 0 var(--e3); min-height: 2.25rem; }
  header span { flex: 1; color: var(--texto-suave); }
  header strong { font-weight: 600; }
  ul { margin: 0 0 var(--e2); padding-left: 1.125rem; font-weight: 550; }
  p { margin: 0 0 var(--e2); max-width: 46rem; white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
