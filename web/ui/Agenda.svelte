<!-- Mes con sus eventos: citas, entregas, vencimientos. En el celular es una
     lista por día. -->
<script lang="ts">
  import Icono from './Icono.svelte'
  import { DIAS, escribirFecha, hoy, semanas, sumarMeses } from './fechas.ts'

  interface Evento { id: string; /** AAAA-MM-DD */ fecha: string; /** HH:MM */ hora?: string; texto: string; tipo?: 'bien' | 'alerta' | 'inactivo' }
  let { eventos, mes = $bindable(hoy()), alElegir, alElegirDia }: {
    eventos: Evento[]
    /** Cualquier día del mes que se ve. Al cambiar, trae los eventos de ese mes. */
    mes?: string
    alElegir?: (evento: Evento) => void
    /** Para crear algo en ese día. */
    alElegirDia?: (fecha: string) => void
  } = $props()

  let completo = $state<string | null>(null) // día que muestra todos sus eventos
  const porDia = $derived.by(() => {
    const dias: Record<string, Evento[]> = {}
    for (const e of [...eventos].sort((a, b) => (a.hora ?? '').localeCompare(b.hora ?? ''))) (dias[e.fecha] ??= []).push(e)
    return dias
  })
  const delMes = (d: string) => d.slice(0, 7) === mes.slice(0, 7)
</script>

{#snippet evento(e: Evento)}
  <button type="button" class={['evento', e.tipo]} title={e.texto} disabled={!alElegir} onclick={() => alElegir?.(e)}>{#if e.hora}<time>{e.hora}</time>{/if}<span>{e.texto}</span></button>
{/snippet}

<header>
  <h2>{escribirFecha(mes, 'mes')}</h2>
  <button type="button" onclick={() => (mes = hoy())}>Hoy</button>
  <button type="button" aria-label="Mes anterior" onclick={() => (mes = sumarMeses(mes, -1))}><Icono nombre="izquierda" /></button>
  <button type="button" aria-label="Mes siguiente" onclick={() => (mes = sumarMeses(mes, 1))}><Icono nombre="derecha" /></button>
</header>
<table>
  <thead><tr>{#each DIAS as d (d)}<th scope="col">{d}</th>{/each}</tr></thead>
  <tbody>
    {#each semanas(mes) as semana (semana[0])}
      <tr>
        {#each semana as d (d)}
          {@render dia(d, porDia[d] ?? [])}
        {/each}
      </tr>
    {/each}
  </tbody>
</table>
{#if !eventos.some((e) => delMes(e.fecha))}<p>No hay nada este mes.</p>{/if}

{#snippet dia(d: string, suyos: Evento[])}
  <td class={{ fuera: !delMes(d), hoy: d === hoy(), libre: suyos.length === 0 }}>
    {#if alElegirDia}<button type="button" class="numero" aria-label="Agregar el {escribirFecha(d, 'larga')}" onclick={() => alElegirDia(d)}>{Number(d.slice(8))}</button>{:else}<span class="numero">{Number(d.slice(8))}</span>{/if}
    <strong>{escribirFecha(d, 'larga')}</strong>
    {#each completo === d || suyos.length <= 3 ? suyos : suyos.slice(0, 2) as e (e.id)}{@render evento(e)}{/each}
    {#if suyos.length > 3 && completo !== d}<button type="button" class="mas" onclick={() => (completo = d)}>{suyos.length - 2} más</button>{/if}
  </td>
{/snippet}

<style>
  header { display: flex; align-items: center; gap: var(--e2); margin-bottom: var(--e3); }
  h2 { margin: 0 auto 0 0; font-size: 1.125rem; }
  h2::first-letter { text-transform: uppercase; }
  header button { display: grid; place-items: center; min-width: var(--control); min-height: var(--control); padding: 0 var(--e2); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); cursor: pointer; }
  header button:hover { background: var(--tenue); }
  table { width: 100%; border-collapse: collapse; table-layout: fixed; background: var(--superficie); }
  th { padding: var(--e2); border: 1px solid var(--borde); background: var(--tenue); color: var(--texto-suave); font-size: 0.8125rem; font-weight: 600; text-align: left; }
  td { height: 6.75rem; padding: var(--e1); border: 1px solid var(--borde); vertical-align: top; }
  .fuera { background: var(--tenue); }
  .numero { display: grid; place-items: center; width: 1.75rem; height: 1.75rem; padding: 0; border: 0; border-radius: 50%; background: none; font-size: 0.875rem; font-variant-numeric: tabular-nums; }
  button.numero { cursor: pointer; }
  button.numero:hover { background: var(--borde); }
  .fuera .numero { color: var(--texto-suave); }
  .hoy .numero { background: var(--acento); color: var(--sobre-acento); font-weight: 600; }
  strong { display: none; }
  .evento, .mas { display: flex; gap: var(--e1); width: 100%; min-height: 1.5rem; align-items: center; margin-top: 2px; padding: 0 var(--e1); border: 0; border-radius: 4px; background: none; font-size: 0.8125rem; text-align: left; }
  .evento { border-left: 3px solid var(--acento); background: var(--tenue); }
  .fuera .evento { background: var(--superficie); }
  .evento span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .evento:enabled, .mas { cursor: pointer; }
  .evento:enabled:hover { background: var(--borde); }
  .bien { border-color: var(--bien); }
  .alerta { border-color: var(--alerta); }
  .inactivo { border-color: var(--borde-control); }
  time { color: var(--texto-suave); font-variant-numeric: tabular-nums; }
  .mas { color: var(--acento); }
  p { color: var(--texto-suave); }

  @media (max-width: 599px) {
    table, tbody, tr, td { display: block; }
    thead, .fuera, .libre { display: none; }
    td { height: auto; padding: var(--e2) 0 var(--e3); border: 0; border-bottom: 1px solid var(--borde); }
    table { background: none; }
    .numero { display: none; }
    strong { display: block; font-size: 0.875rem; font-weight: 600; }
    .hoy strong { color: var(--acento); }
    .evento { min-height: 2.75rem; padding: 0 var(--e3); font-size: 1rem; gap: var(--e3); }
  }
</style>
