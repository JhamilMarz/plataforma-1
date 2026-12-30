<!-- Etiqueta, control y mensaje. La usan todos los campos: no se exporta. -->
<script module lang="ts">
  export interface PropsCampo {
    etiqueta: string
    error?: string
    ayuda?: string
    /** Muestra el asterisco. La regla va en crearFormulario. */
    obligatorio?: boolean
  }
  export interface AtributosControl {
    id: string
    'aria-invalid': 'true' | undefined
    'aria-describedby': string | undefined
    'aria-required': 'true' | undefined
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  let { etiqueta, error, ayuda, obligatorio, children }: PropsCampo & { children: Snippet<[AtributosControl]> } = $props()
  const id = $props.id()
</script>

<div data-campo>
  <label for={id}>{etiqueta}{#if obligatorio}<span aria-hidden="true"> *</span>{/if}</label>
  {@render children({
    id,
    'aria-invalid': error ? 'true' : undefined,
    'aria-describedby': error || ayuda ? `${id}-nota` : undefined,
    'aria-required': obligatorio ? 'true' : undefined,
  })}
  {#if error || ayuda}<p id="{id}-nota" class={{ error }}>{error || ayuda}</p>{/if}
</div>

<style>
  div { display: grid; gap: var(--e1); min-width: 0; }
  label { font-weight: 550; }
  span { color: var(--peligro); }
  p { margin: 0; font-size: 0.875rem; color: var(--texto-suave); }
  p.error { color: var(--peligro); }
  div :global(.control) {
    width: 100%; min-height: var(--control); padding: 0 var(--e3);
    border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto);
  }
  div :global(.control[aria-invalid]) { border-color: var(--peligro); }
  div :global(.control:disabled) { background: var(--tenue); color: var(--texto-suave); }
</style>
