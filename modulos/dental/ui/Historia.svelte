<!-- Las atenciones de un paciente, de la más nueva a la más antigua. -->
<script lang="ts">
  import { Estado, Menu, escribirFecha, notificar, type ContextoModulo } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import Anular from './Anular.svelte'
  import type { Evolucion } from './tipos.gen.ts'
  let { m, base, evoluciones, alCambiar }: { m: ContextoModulo; base: Base; evoluciones: Evolucion[]; alCambiar: () => void } = $props()
  let anulando = $state.raw<Evolucion | null>(null)
  const quien = (id: string) => base.especialistas.find((p) => p.id === id)?.nombre ?? ''
</script>

<ol>
  {#each evoluciones as e (e.id)}
    <li class={{ anulada: e.anulada_en }}>
      <header><strong>{escribirFecha(e.fecha)}</strong><span>{quien(e.especialista_id)}</span>
        {#if e.anulada_en}<Estado tipo="inactivo">Anulada</Estado>{:else if m.puede('dental.atender')}<Menu etiqueta="Acciones de la atención" opciones={[{ texto: 'Anular', peligro: true, alElegir: () => (anulando = e) }]} />{/if}</header>
      {#if e.hecho.length > 0}<ul>{#each e.hecho as h, i (i)}<li>{h}</li>{/each}</ul>{/if}
      {#if e.nota}<p>{e.nota}</p>{/if}
      {#if e.indicaciones}<p><b>Indicaciones:</b> {e.indicaciones}</p>{/if}
      {#if e.anulada_en}<p><b>Motivo:</b> {e.motivo_anulacion}</p>{/if}
    </li>
  {/each}
</ol>

{#if anulando}
  <Anular titulo="¿Anular esta atención?" detalle="Lo hecho vuelve a estar pendiente, el odontograma vuelve atrás y se corrige la cuenta. El texto se conserva como anulado."
    alAnular={async (motivo) => { await m.api.put(`/evoluciones/${anulando!.id}/anular`, { motivo }); anulando = null; notificar('Atención anulada'); alCambiar() }} alCerrar={() => (anulando = null)} />
{/if}

<style>
  ol { display: grid; margin: 0; padding: 0; list-style: none; }
  ol > li { position: relative; padding: 0 0 var(--e5) var(--e5); border-left: 2px solid var(--borde); }
  ol > li::before { content: ''; position: absolute; left: -0.4375rem; top: 0.6875rem; width: 0.75rem; height: 0.75rem; border-radius: 50%; background: var(--acento); }
  .anulada::before { background: var(--borde-control) !important; }
  .anulada > :is(ul, p) { color: var(--texto-suave); }
  .anulada > ul { text-decoration: line-through; }
  header { display: flex; align-items: center; gap: var(--e3); min-height: var(--control); }
  header span { flex: 1; color: var(--texto-suave); }
  ul { margin: 0 0 var(--e2); padding-left: 1.125rem; font-weight: 550; }
  p { margin: 0 0 var(--e2); white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
