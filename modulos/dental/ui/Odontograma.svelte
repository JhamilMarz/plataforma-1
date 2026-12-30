<!-- Odontograma: se elige una marca y se toca la cara o la pieza. Rojo es lo
     que falta atender; azul, lo que ya está hecho. -->
<script lang="ts">
  import { Icono } from '@plataforma/ui'
  import type { DatosHallazgo, Hallazgo, Marca } from './tipos.gen.ts'
  let { hallazgos, marcas, deLeche = false, alMarcar, alQuitar }: {
    hallazgos: Hallazgo[]
    marcas: Marca[]
    /** Muestra también los dientes de leche. */
    deLeche?: boolean
    /** Sin esto solo se mira. */
    alMarcar?: (d: DatosHallazgo) => void
    alQuitar?: (ids: string[]) => void
  } = $props()

  let herramienta = $state('caries')
  const fila = (izquierda: number, derecha: number, n: number) => [
    ...Array.from({ length: n }, (_, i) => izquierda * 10 + n - i), ...Array.from({ length: n }, (_, i) => derecha * 10 + i + 1)]
  const filas = $derived(deLeche ? [fila(1, 2, 8), fila(5, 6, 5), fila(8, 7, 5), fila(4, 3, 8)] : [fila(1, 2, 8), fila(4, 3, 8)])
  const porPieza = $derived.by(() => {
    const r: Record<number, Hallazgo[]> = {}
    for (const h of hallazgos) (r[h.pieza] ??= []).push(h)
    return r
  })
  const marca = (id: string) => marcas.find((m) => m.id === id)
  const CARAS: Record<string, string> = { V: 'vestibular', L: 'lingual', M: 'mesial', D: 'distal', O: 'oclusal' }

  /** Las cinco zonas del dibujo. Vestibular mira hacia afuera y mesial al centro. */
  function zonas(pieza: number) {
    const cuadrante = Math.floor(pieza / 10)
    const arriba = [1, 2, 5, 6].includes(cuadrante)
    const derechaDelPaciente = [1, 4, 5, 8].includes(cuadrante)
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
  const describir = (pieza: number) => (porPieza[pieza] ?? []).map((h) => `${marca(h.marca)?.nombre}${h.cara ? ` ${CARAS[h.cara]}` : ''}`).join(', ')

  function tocar(pieza: number, cara: string) {
    if (!alMarcar) return
    const suyas = porPieza[pieza] ?? []
    if (herramienta === 'borrar') {
      const deLaCara = suyas.filter((h) => h.cara === cara)
      const quitar = deLaCara.length > 0 ? deLaCara : suyas.filter((h) => !h.cara)
      if (quitar.length > 0) alQuitar?.(quitar.map((h) => h.id))
      return
    }
    const donde = marca(herramienta)?.por_cara ? cara : ''
    const ya = suyas.find((h) => h.marca === herramienta && h.cara === donde)
    if (ya) alQuitar?.([ya.id])
    else alMarcar({ pieza, cara: donde, marca: herramienta })
  }
</script>

{#if alMarcar}
  <div class="marcas" role="radiogroup" aria-label="Qué marcar">
    {#each marcas as m (m.id)}
      <label class={{ pendiente: m.pendiente }}><input type="radio" value={m.id} bind:group={herramienta} />{m.nombre}</label>
    {/each}
    <label><input type="radio" value="borrar" bind:group={herramienta} /><Icono nombre="cerrar" medida={16} />Quitar</label>
  </div>
{/if}

<div class="boca">
  {#each filas as f, i (f[0])}
    <div class={['fila', { chica: f.length === 10 }]}>
      {#each f as pieza (pieza)}
        {const falta = $derived(tiene(pieza, 'ausente'))}
        <div class={['pieza', { medio: pieza % 10 === 1 && [1, 4, 5, 8].includes(Math.floor(pieza / 10)) }]} title={describir(pieza) || undefined}>
          {#if i < filas.length / 2}<b>{pieza}</b>{/if}
          <svg viewBox="0 0 40 40" class={{ falta, activo: alMarcar }} role="group" aria-label="Pieza {pieza}{describir(pieza) ? `: ${describir(pieza)}` : ''}">
            {#each zonas(pieza) as z (z.cara)}
              {#if alMarcar}
                <path d={z.d} class={color(pieza, z.cara)} role="button" tabindex="0" aria-label="Pieza {pieza}, {CARAS[z.cara]}"
                  onclick={() => tocar(pieza, z.cara)} onkeydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); tocar(pieza, z.cara) } }} />
              {:else}<path d={z.d} class={color(pieza, z.cara)} />{/if}
            {/each}
            {#if tiene(pieza, 'corona')}<circle class="trazo hecho" cx="20" cy="20" r="16.5" />{/if}
            {#if tiene(pieza, 'implante')}<path class="trazo hecho" d="M20 7V33M14 12H26M15 19H25M16 26H24" />{/if}
            {#if tiene(pieza, 'endodoncia')}<path class="trazo hecho" d="M20 5V35" />{/if}
            {#if tiene(pieza, 'conducto')}<path class="trazo malo" d="M20 5V35" />{/if}
            {#if tiene(pieza, 'fractura')}<path class="trazo malo" d="M6 26L15 15L23 26L34 13" />{/if}
            {#if tiene(pieza, 'extraccion')}<path class="trazo malo" d="M5 5L35 35M35 5L5 35" />{/if}
            {#if falta}<path class="trazo hecho" d="M5 5L35 35M35 5L5 35" />{/if}
          </svg>
          {#if i >= filas.length / 2}<b>{pieza}</b>{/if}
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
  .fila { display: grid; grid-template-columns: repeat(16, minmax(2.125rem, 3.25rem)); gap: 3px; justify-content: center; min-width: 37rem; }
  .fila.chica { grid-template-columns: repeat(10, minmax(1.875rem, 2.75rem)); }
  .pieza { display: grid; justify-items: center; gap: 2px; }
  .medio { margin-right: var(--e2); }
  b { color: var(--texto-suave); font-size: 0.75rem; font-weight: 550; font-variant-numeric: tabular-nums; }
  svg { width: 100%; }
  path { fill: var(--superficie); stroke: var(--borde-control); stroke-width: 1; }
  .activo path[role] { cursor: pointer; }
  .activo path[role]:hover { fill: var(--borde); }
  path:focus-visible { outline: none; stroke: var(--acento); stroke-width: 3; }
  .falta { opacity: 0.55; }
  path.caries, .activo path.caries:hover { fill: var(--peligro); }
  path.obturacion, .activo path.obturacion:hover { fill: var(--acento); }
  path.sellante, .activo path.sellante:hover { fill: var(--bien); }
  .trazo { fill: none; stroke-width: 3; stroke-linecap: round; stroke-linejoin: round; pointer-events: none; }
  .trazo.hecho { stroke: var(--acento); }
  .trazo.malo { stroke: var(--peligro); }
  p { margin: var(--e2) 0 0; color: var(--texto-suave); font-size: 0.8125rem; }
  p span { margin-left: var(--e3); }
  p span:first-child { margin-left: 0; }
  p .malo { color: var(--peligro); }
  p .hecho { color: var(--acento); }
  p .sello { color: var(--bien); }
</style>
