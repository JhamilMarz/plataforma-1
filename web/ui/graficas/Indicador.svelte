<!-- Un número importante, con su cambio y su tendencia. -->
<script lang="ts">
  let { etiqueta, valor, cambio, contra = 'que el mes pasado', bueno = 'sube', tendencia, href }: {
    etiqueta: string
    /** Ya escrito: "Bs 12.400". */
    valor: string
    /** Porcentaje: 12.5 es 12,5 % más. */
    cambio?: number
    /** Con qué se compara. */
    contra?: string
    /** Si subir es bueno (ventas) o malo (deudas). */
    bueno?: 'sube' | 'baja'
    /** Valores anteriores, para la línea pequeña. */
    tendencia?: number[]
    href?: string
  } = $props()

  const linea = $derived.by(() => {
    if (!tendencia || tendencia.length < 2) return ''
    const min = Math.min(...tendencia)
    const alto = Math.max(...tendencia) - min || 1
    return 'M' + tendencia.map((v, i) => `${(i / (tendencia.length - 1)) * 100} ${26 - ((v - min) / alto) * 24}`).join('L')
  })
  const tono = $derived(!cambio ? '' : cambio > 0 === (bueno === 'sube') ? 'bien' : 'mal')
</script>

<svelte:element this={href ? 'a' : 'div'} class="indicador" {href}>
  <span>{etiqueta}</span>
  <strong>{valor}</strong>
  {#if cambio !== undefined}
    <small><b class={tono}>{cambio === 0 ? 'Igual' : `${cambio > 0 ? '↑' : '↓'} ${Math.abs(cambio).toLocaleString('es', { maximumFractionDigits: 1 })} %`}</b> {cambio === 0 ? '' : cambio > 0 ? 'más ' : 'menos '}{contra}</small>
  {/if}
  {#if linea}<svg viewBox="0 0 100 28" preserveAspectRatio="none" aria-hidden="true"><path d={linea} /></svg>{/if}
</svelte:element>

<style>
  .indicador { display: grid; align-content: start; gap: var(--e1); min-width: 0; padding: var(--e4); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); text-decoration: none; }
  a.indicador:hover { border-color: var(--acento); }
  span, small { color: var(--texto-suave); }
  small { font-size: 0.8125rem; }
  strong { font-size: 1.5rem; line-height: 1.2; font-weight: 650; overflow-wrap: anywhere; }
  b { font-weight: 600; }
  .bien { color: var(--bien); }
  .mal { color: var(--peligro); }
  svg { width: 100%; height: 1.75rem; margin-top: var(--e1); overflow: visible; }
  path { fill: none; stroke: var(--serie-1); stroke-width: 2; vector-effect: non-scaling-stroke; stroke-linejoin: round; }
  @media (max-width: 599px) { .indicador { padding: var(--e3); } strong { font-size: 1.25rem; } }
</style>
