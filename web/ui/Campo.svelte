<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements'

  type Props = { etiqueta: string; valor: string; error?: string; ayuda?: string } & Omit<HTMLInputAttributes, 'value'>
  let { etiqueta, valor = $bindable(), error, ayuda, ...resto }: Props = $props()
  const id = $props.id()
</script>

<div>
  <label for={id}>{etiqueta}</label>
  <input {id} bind:value={valor} aria-invalid={error ? 'true' : undefined} aria-describedby={error || ayuda ? `${id}-nota` : undefined} {...resto} />
  {#if error || ayuda}
    <p id="{id}-nota" class={{ error }}>{error ?? ayuda}</p>
  {/if}
</div>

<style>
  div { display: grid; gap: var(--e1); }
  label { font-weight: 550; }
  input {
    width: 100%; min-height: var(--control); padding: 0 var(--e3);
    border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie);
  }
  input[aria-invalid] { border-color: var(--peligro); }
  p { margin: 0; font-size: 0.875rem; color: var(--texto-suave); }
  p.error { color: var(--peligro); }
</style>
