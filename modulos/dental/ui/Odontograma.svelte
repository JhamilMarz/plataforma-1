<!-- Odontograma: se elige una marca y se toca la cara o el diente. Rojo es lo
     que falta atender; azul, lo que ya está hecho. -->
<script lang="ts">
  import { Icono } from '@plataforma/ui'
  import { IMPLANTE, dibujo, esDeArriba, nombreDeCara } from './dientes.ts'
  import type { DatosHallazgo, Hallazgo, Marca } from './tipos.gen.ts'
  let { hallazgos, marcas, denticion = 'permanente', alMarcar, alQuitar }: {
    hallazgos: Hallazgo[]
    marcas: Marca[]
    /** Qué dientes se muestran: los permanentes, los de leche, o los dos. */
    denticion?: string
    /** Sin esto solo se mira. */
    alMarcar?: (d: DatosHallazgo) => void
    alQuitar?: (ids: string[]) => void
  } = $props()

  let herramienta = $state('caries')
  const fila = (izquierda: number, derecha: number, n: number) => [
    ...Array.from({ length: n }, (_, i) => izquierda * 10 + n - i), ...Array.from({ length: n }, (_, i) => derecha * 10 + i + 1)]
  const filas = $derived([
    ...(denticion !== 'temporal' ? [fila(1, 2, 8)] : []), ...(denticion !== 'permanente' ? [fila(5, 6, 5), fila(8, 7, 5)] : []), ...(denticion !== 'temporal' ? [fila(4, 3, 8)] : []),
  ])
  const porPieza = $derived.by(() => {
    const r: Record<number, Hallazgo[]> = {}
    for (const h of hallazgos) (r[h.pieza] ??= []).push(h)
    return r
  })
  const marca = (id: string) => marcas.find((m) => m.id === id)

  /** Las cinco caras del dibujo. Vestibular mira hacia afuera y mesial al centro. */
  function zonas(pieza: number) {
    const arriba = esDeArriba(pieza)
    const derechaDelPaciente = [1, 4, 5, 8].includes(Math.floor(pieza / 10))
    return [
      { cara: arriba ? 'V' : 'L', d: 'M2 2H38L28 12H12Z' }, { cara: derechaDelPaciente ? 'M' : 'D', d: 'M38 2V38L28 28V12Z' },
      { cara: arriba ? 'L' : 'V', d: 'M38 38H2L12 28H28Z' }, { cara: derechaDelPaciente ? 'D' : 'M', d: 'M2 38V2L12 12V28Z' }, { cara: 'O', d: 'M12 12H28V28H12Z' },
    ]
  }
  const color = (pieza: number, cara: string) => {
    const suyas = (porPieza[pieza] ?? []).filter((h) => h.cara === cara).map((h) => h.marca)
    return ['caries', 'obturacion', 'sellante'].find((m) => suyas.includes(m)) ?? ''
  }
  const tiene = (pieza: number, id: string) => (porPieza[pieza] ?? []).some((h) => h.marca === id)
  const describir = (pieza: number) => (porPieza[pieza] ?? []).map((h) => `${marca(h.marca)?.nombre}${h.cara ? ` ${nombreDeCara(pieza, h.cara)}` : ''}`).join(', ')
  /** Color del número: rojo si falta atender algo, azul si ya se hizo. */
  const situacion = (pieza: number) => {
    const suyas = porPieza[pieza] ?? []
    return suyas.some((h) => marca(h.marca)?.pendiente) ? 'malo' : suyas.length > 0 ? 'hecho' : ''
  }

  /** cara vacía es tocar el diente entero. */
  function tocar(pieza: number, cara: string) {
    if (!alMarcar) return
    const suyas = porPieza[pieza] ?? []
    if (herramienta === 'borrar') {
      const deLaCara = suyas.filter((h) => h.cara === cara)
      const quitar = deLaCara.length > 0 ? deLaCara : suyas.filter((h) => !h.cara)
      if (quitar.length > 0) alQuitar?.(quitar.map((h) => h.id))
      return
    }
    const donde = marca(herramienta)?.por_cara ? cara || 'O' : ''
    const ya = suyas.find((h) => h.marca === herramienta && h.cara === donde)
    if (ya) alQuitar?.([ya.id])
    else alMarcar({ pieza, cara: donde, marca: herramienta })
  }
  const boton = (pieza: number, cara: string) => (alMarcar ? {
    role: 'button', tabindex: 0, 'aria-label': `Pieza ${pieza}, ${cara ? nombreDeCara(pieza, cara) : 'entera'}`, onclick: () => tocar(pieza, cara),
    onkeydown: (e: KeyboardEvent) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); tocar(pieza, cara) } },
  } : {})
</script>

{#if alMarcar}
  <div class="marcas" role="radiogroup" aria-label="Qué marcar">
    {#each marcas as m (m.id)}
      <label class={{ pendiente: m.pendiente }}><input type="radio" value={m.id} bind:group={herramienta} />{m.nombre}</label>
    {/each}
    <label><input type="radio" value="borrar" bind:group={herramienta} /><Icono nombre="cerrar" medida={16} />Quitar</label>
  </div>
{/if}

{#snippet diente(pieza: number)}
  {const t = $derived(dibujo(pieza))}
  <svg class={['diente', { falta: tiene(pieza, 'ausente'), activo: alMarcar }]} viewBox="0 0 40 64" aria-hidden={alMarcar ? undefined : 'true'}>
    <g transform={esDeArriba(pieza) ? 'matrix(1 0 0 -1 0 64)' : undefined} {...boton(pieza, '')}>
      {#if tiene(pieza, 'implante')}<path class="trazo hecho" d={IMPLANTE} />{:else}<path d={t.raiz} />{/if}
      <path class={{ corona: tiene(pieza, 'corona') }} d={t.corona} />
      {#if tiene(pieza, 'conducto') || tiene(pieza, 'endodoncia')}<path class={['trazo', tiene(pieza, 'conducto') ? 'malo' : 'hecho']} d={t.conducto} />{/if}
      {#if tiene(pieza, 'fractura')}<path class="trazo malo" d="M6 20L15 12L23 21L34 11" />{/if}
      {#if tiene(pieza, 'extraccion') || tiene(pieza, 'ausente')}<path class={['trazo', tiene(pieza, 'ausente') ? 'hecho' : 'malo']} d="M5 6L35 58M35 6L5 58" />{/if}
    </g>
  </svg>
{/snippet}
{#snippet caras(pieza: number)}
  <svg viewBox="0 0 40 40" class={{ falta: tiene(pieza, 'ausente'), activo: alMarcar }} role="group" aria-label="Pieza {pieza}{describir(pieza) ? `: ${describir(pieza)}` : ''}">
    {#each zonas(pieza) as z (z.cara)}<path d={z.d} class={color(pieza, z.cara)} {...boton(pieza, z.cara)} />{/each}
  </svg>
{/snippet}

<div class="boca">
  <div class="lados"><span>Derecha del paciente</span><span>Izquierda del paciente</span></div>
  {#each filas as f (f[0])}
    <div class={['fila', { chica: f.length === 10 }]}>
      {#each f as pieza (pieza)}
        <div class={['pieza', { mitad: pieza % 10 === 1 && [2, 3, 6, 7].includes(Math.floor(pieza / 10)) }]} title={describir(pieza) || undefined}>
          {#if esDeArriba(pieza)}<b class={situacion(pieza)}>{pieza}</b>{@render diente(pieza)}{@render caras(pieza)}
          {:else}{@render caras(pieza)}{@render diente(pieza)}<b class={situacion(pieza)}>{pieza}</b>{/if}
        </div>
      {/each}
    </div>
  {/each}
</div>
<p><span class="malo">■</span> Por atender <span class="hecho">■</span> Hecho o existente <span class="sello">■</span> Sellante</p>

<style>
  .marcas { display: flex; flex-wrap: wrap; gap: var(--e2); margin-bottom: var(--e4); }
  .marcas label { display: inline-flex; align-items: center; gap: var(--e1); min-height: 2rem; padding: 0 var(--e3); border: 1px solid var(--acento); border-radius: 1rem; color: var(--acento); font-size: 0.875rem; cursor: pointer; }
  .marcas label.pendiente { border-color: var(--peligro); color: var(--peligro); }
  .marcas label:last-child { border-color: var(--borde-control); color: var(--texto-suave); }
  .marcas label:has(:checked) { background: var(--acento); color: var(--sobre-acento); font-weight: 600; }
  .marcas label.pendiente:has(:checked) { background: var(--peligro); color: var(--sobre-peligro); }
  .marcas label:last-child:has(:checked) { background: var(--texto); color: var(--fondo); }
  .marcas label:has(:focus-visible) { outline: 2px solid var(--acento); outline-offset: 2px; }
  .marcas input { position: absolute; opacity: 0; pointer-events: none; }
  .boca { display: grid; gap: var(--e3); overflow-x: auto; padding-bottom: var(--e2); }
  .lados { display: flex; justify-content: space-between; min-width: 37rem; max-width: 55rem; width: 100%; margin-inline: auto; color: var(--texto-suave); font-size: 0.8125rem; }
  .fila { display: grid; grid-template-columns: repeat(8, minmax(2.125rem, 3.25rem)) var(--e1) repeat(8, minmax(2.125rem, 3.25rem)); gap: 3px; justify-content: center; min-width: 37rem; }
  .fila.chica { grid-template-columns: repeat(5, minmax(1.875rem, 2.5rem)) var(--e1) repeat(5, minmax(1.875rem, 2.5rem)); }
  .pieza { display: grid; justify-items: center; gap: 2px; }
  .mitad { grid-column: 10; }
  .chica .mitad { grid-column: 7; }
  b { min-width: 1.5rem; border-radius: 1rem; color: var(--texto-suave); font-size: 0.75rem; font-weight: 550; text-align: center; font-variant-numeric: tabular-nums; }
  b.malo { background: var(--peligro); color: var(--sobre-peligro); }
  b.hecho { background: var(--acento); color: var(--sobre-acento); }
  svg { display: block; width: 100%; }
  .diente { width: 88%; }
  path { fill: var(--superficie); stroke: var(--borde-control); stroke-width: 1; stroke-linejoin: round; }
  .activo [role='button'] { cursor: pointer; }
  .activo path[role='button']:hover, .diente g[role='button']:hover path:not(.trazo) { fill: var(--borde); }
  [role='button']:focus-visible { outline: none; }
  path:focus-visible, g:focus-visible path:not(.trazo) { stroke: var(--acento); stroke-width: 3; }
  .falta { opacity: 0.45; }
  path.caries, .activo path.caries:hover { fill: var(--peligro); }
  path.obturacion, .activo path.obturacion:hover { fill: var(--acento); }
  path.sellante, .activo path.sellante:hover { fill: var(--bien); }
  path.corona { fill: color-mix(in oklab, var(--acento) 35%, var(--superficie)); stroke: var(--acento); stroke-width: 2.5; }
  path.trazo { fill: none; stroke-width: 3; stroke-linecap: round; pointer-events: none; }
  .trazo.hecho { stroke: var(--acento); }
  .trazo.malo { stroke: var(--peligro); }
  p { margin: var(--e2) 0 0; color: var(--texto-suave); font-size: 0.8125rem; }
  p span { margin-left: var(--e3); }
  p span:first-child { margin-left: 0; }
  p .malo { color: var(--peligro); }
  p .hecho { color: var(--acento); }
  p .sello { color: var(--bien); }
  @media print { .boca, .lados, .fila { min-width: 0; overflow: visible; } .fila:not(.chica) { grid-template-columns: repeat(8, minmax(0, 1fr)) var(--e1) repeat(8, minmax(0, 1fr)); } .pieza { print-color-adjust: exact; } }
</style>
