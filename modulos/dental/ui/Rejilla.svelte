<!-- Día o semana por horas. Cada columna es un especialista o un día. Se toca un
     espacio libre para crear, y una cita se arrastra para moverla. -->
<script module lang="ts">
  export interface Columna { id: string; titulo: string; detalle?: string; hoy?: boolean; color?: number }
</script>

<script lang="ts">
  import { ESTADOS, hora } from './comun.ts'
  import type { Cita } from './tipos.gen.ts'
  let { columnas, citas, columnaDe, colorDe, abre, cierra, ahora, alCrear, alElegir, alMover }: {
    columnas: Columna[]
    citas: Cita[]
    columnaDe: (c: Cita) => string
    colorDe: (c: Cita) => number
    abre: number
    cierra: number
    /** Dibuja una línea en la hora actual, en las columnas de hoy. */
    ahora?: { minuto: number; columnas: string[] }
    alCrear?: (columna: string, inicio: number) => void
    alElegir: (c: Cita) => void
    alMover?: (c: Cita, columna: string, inicio: number) => void
  } = $props()

  const ALTO = 1.1 // píxeles por minuto
  const PASO = 15
  // Si hay una cita fuera del horario, la rejilla crece para mostrarla.
  const desde = $derived(Math.floor(Math.min(abre, ...citas.map((c) => c.inicio)) / 60) * 60)
  const hasta = $derived(Math.ceil(Math.max(cierra, ...citas.map((c) => c.inicio + c.minutos)) / 60) * 60)
  const horas = $derived(Array.from({ length: (hasta - desde) / 60 }, (_, i) => desde + i * 60))
  let arrastrada: { cita: Cita; dy: number } | null = null

  /** Citas de una columna, con su lugar si dos coinciden (una cancelada y otra). */
  function acomodar(id: string) {
    const suyas = citas.filter((c) => columnaDe(c) === id).sort((a, b) => a.inicio - b.inicio || b.minutos - a.minutos)
    const finales: number[] = []
    const puestas = suyas.map((c) => {
      let carril = finales.findIndex((f) => f <= c.inicio)
      if (carril < 0) carril = finales.length
      finales[carril] = c.inicio + c.minutos
      return { c, carril }
    })
    return puestas.map((p) => {
      const cruces = puestas.filter((o) => o.c.inicio < p.c.inicio + p.c.minutos && o.c.inicio + o.c.minutos > p.c.inicio)
      return { ...p, total: Math.max(...cruces.map((o) => o.carril)) + 1 }
    })
  }
  const minutoDe = (e: MouseEvent, dy = 0) => {
    const y = e.clientY - (e.currentTarget as HTMLElement).getBoundingClientRect().top - dy
    return Math.max(desde, Math.min(hasta - PASO, desde + Math.floor(y / ALTO / PASO) * PASO))
  }
</script>

<div class="marco">
  <div class="rejilla" style:--columnas={columnas.length} style:--alto="{(hasta - desde) * ALTO}px" style:--hora="{60 * ALTO}px">
    <div class="esquina"></div>
    {#each columnas as k (k.id)}
      <div class={['titulo', { hoy: k.hoy }]}>{#if k.color}<i style:background="var(--serie-{k.color})"></i>{/if}<strong>{k.titulo}</strong>{#if k.detalle}<span>{k.detalle}</span>{/if}</div>
    {/each}
    <div class="horas">{#each horas as h (h)}<time>{hora(h)}</time>{/each}</div>
    {#each columnas as k (k.id)}
      <!-- El teclado usa el botón «Nueva cita»; tocar el fondo es un atajo. -->
      <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
      <div class={['columna', { libre: alCrear }]}
        onclick={(e) => e.target === e.currentTarget && alCrear?.(k.id, minutoDe(e))}
        ondragover={(e) => arrastrada && e.preventDefault()}
        ondrop={(e) => { e.preventDefault(); if (arrastrada) alMover?.(arrastrada.cita, k.id, minutoDe(e, arrastrada.dy - (PASO * ALTO) / 2)); arrastrada = null }}>
        {#if ahora && ahora.columnas.includes(k.id) && ahora.minuto >= desde && ahora.minuto < hasta}<hr style:top="{(ahora.minuto - desde) * ALTO}px" />{/if}
        {#each acomodar(k.id) as { c, carril, total } (c.id)}
          <button type="button" class={['cita', c.estado, { corta: c.minutos < 50 }]} draggable={Boolean(alMover) && c.estado !== 'atendida'}
            style:top="{(c.inicio - desde) * ALTO}px" style:height="{Math.max(c.minutos * ALTO - 2, 20)}px" style:left="{(carril / total) * 100}%" style:width="calc({100 / total}% - 3px)"
            style:--color="var(--serie-{colorDe(c)})" title="{hora(c.inicio)} {c.paciente}. {c.motivo}. {ESTADOS[c.estado]?.texto}"
            ondragstart={(e) => { arrastrada = { cita: c, dy: e.offsetY }; e.dataTransfer?.setData('text/plain', c.id) }} ondragend={() => (arrastrada = null)} onclick={() => alElegir(c)}>
            <strong>{c.paciente}</strong><span>{hora(c.inicio)} {c.motivo}</span>
            {#if c.estado === 'en_sala' || c.estado === 'confirmada' || c.estado === 'atendida'}<small>{ESTADOS[c.estado]!.texto}</small>{/if}
          </button>
        {/each}
      </div>
    {/each}
  </div>
</div>

<style>
  .marco { overflow: auto; max-height: calc(100dvh - 11rem); margin-inline: calc(-1 * var(--margen, 0px)); border-block: 1px solid var(--borde); }
  .rejilla { display: grid; grid-template-columns: 3.5rem repeat(var(--columnas), minmax(8.5rem, 1fr)); min-width: max-content; }
  .esquina, .titulo { position: sticky; top: 0; z-index: 2; background: var(--tenue); border-bottom: 1px solid var(--borde); }
  .esquina { left: 0; z-index: 3; }
  .titulo { display: flex; align-items: center; gap: var(--e2); min-width: 0; padding: var(--e2) var(--e3); border-left: 1px solid var(--borde); }
  .titulo strong { overflow: hidden; font-weight: 600; text-overflow: ellipsis; white-space: nowrap; }
  .titulo span { color: var(--texto-suave); font-size: 0.8125rem; }
  .titulo.hoy strong { color: var(--acento); }
  i { flex: none; width: 0.625rem; height: 0.625rem; border-radius: 50%; }
  .horas { position: sticky; left: 0; z-index: 1; background: var(--fondo); }
  time { display: block; height: var(--hora); padding: 2px var(--e2) 0 0; color: var(--texto-suave); font-size: 0.75rem; text-align: right; font-variant-numeric: tabular-nums; }
  .columna { position: relative; height: var(--alto); border-left: 1px solid var(--borde); background: repeating-linear-gradient(to bottom, var(--borde) 0 1px, transparent 1px var(--hora)); }
  hr { position: absolute; left: 0; right: 0; margin: 0; border: 0; border-top: 2px solid var(--peligro); pointer-events: none; }
  .libre { cursor: pointer; }
  .cita { position: absolute; display: grid; align-content: start; overflow: hidden; margin-left: 1px; padding: 2px var(--e2); border: 1px solid var(--borde); border-left: 4px solid var(--color); border-radius: 4px; background: color-mix(in oklab, var(--color) 14%, var(--superficie)); color: var(--texto); font-size: 0.8125rem; line-height: 1.3; text-align: left; cursor: pointer; }
  .cita:hover { border-color: var(--color); z-index: 1; }
  .cita > * { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .corta { display: flex; gap: var(--e2); align-items: baseline; }
  .corta strong { flex: none; max-width: 60%; }
  .corta small { margin-left: auto; }
  small { color: var(--texto-suave); font-size: 0.75rem; }
  .en_sala small { color: var(--alerta); font-weight: 600; }
  .atendida { opacity: 0.7; }
  .cancelada, .no_asistio { background: var(--tenue); color: var(--texto-suave); }
  .cancelada strong, .no_asistio strong { text-decoration: line-through; }
  @media (max-width: 599px) { .rejilla { grid-template-columns: 3rem repeat(var(--columnas), minmax(min(9rem, 40vw), 1fr)); } .marco { max-height: none; } }
</style>
