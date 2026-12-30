<script lang="ts">
  let { etiqueta, valor, maximo, paso, texto, alMover, alSoltar }: {
    etiqueta: string
    valor: number
    maximo: number
    paso: number | 'any'
    /** Lo que lee un lector de pantalla. */
    texto: string
    alMover?: (v: number) => void
    alSoltar?: (v: number) => void
  } = $props()
</script>

<input
  type="range" min="0" max={maximo || 1} step={paso} value={valor} aria-label={etiqueta} aria-valuetext={texto}
  style:--parte={maximo ? Math.min(1, valor / maximo) : 0}
  oninput={(e) => alMover?.(e.currentTarget.valueAsNumber)}
  onchange={(e) => alSoltar?.(e.currentTarget.valueAsNumber)}
/>

<style>
  input { appearance: none; width: 100%; min-width: 0; height: 1.25rem; margin: 0; background: none; cursor: pointer; }
  input { --corte: calc(6px + var(--parte) * (100% - 12px)); } /* el centro del botón */
  input::-webkit-slider-runnable-track { height: 4px; border-radius: 2px; background: linear-gradient(to right, var(--acento) var(--corte), var(--borde-control) var(--corte)); }
  input::-moz-range-track { height: 4px; border-radius: 2px; background: linear-gradient(to right, var(--acento) var(--corte), var(--borde-control) var(--corte)); }
  input::-webkit-slider-thumb { appearance: none; width: 12px; height: 12px; margin-top: -4px; border: 0; border-radius: 50%; background: var(--acento); }
  input::-moz-range-thumb { width: 12px; height: 12px; border: 0; border-radius: 50%; background: var(--acento); }
</style>
