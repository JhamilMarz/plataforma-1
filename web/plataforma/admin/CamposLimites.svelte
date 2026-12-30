<!-- Las cuatro cantidades de un plan. Un campo vacío es null. -->
<script module lang="ts">
  import { medidas, type Limites } from '../planes.ts'

  export type Textos = Record<keyof Limites, string>
  export const aTextos = (l: Limites) => Object.fromEntries(medidas.map(({ id }) => [id, l[id] === null ? '' : String(l[id])])) as Textos
  /** Lo que no es un entero va como 0, que el servidor rechaza con su mensaje. */
  export const aLimites = (t: Textos) =>
    Object.fromEntries(medidas.map(({ id }) => [id, t[id].trim() === '' ? null : /^\d+$/.test(t[id].trim()) ? Number(t[id]) : 0])) as unknown as Limites
</script>

<script lang="ts">
  import { Aviso, Campo } from '@plataforma/ui'
  let { textos = $bindable(), error, vacio }: { textos: Textos; error?: string; /** Qué significa dejarlo vacío. */ vacio: string } = $props()
</script>

<fieldset>
  <legend>Límites</legend>
  <p>{vacio}</p>
  {#each medidas as m (m.id)}
    <Campo etiqueta={m.id === 'espacio_mb' ? 'Archivos (MB)' : m.id === 'movimientos' ? 'Movimientos al mes' : m.texto} inputmode="numeric" bind:valor={textos[m.id]} autocomplete="off" />
  {/each}
</fieldset>
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}

<style>
  fieldset { display: grid; grid-template-columns: 1fr 1fr; gap: var(--e3); min-width: 0; margin: 0; padding: 0; border: 0; }
  legend { padding: 0 0 var(--e1); font-weight: 550; }
  p { grid-column: 1 / -1; margin: 0; color: var(--texto-suave); font-size: 0.875rem; }
</style>
