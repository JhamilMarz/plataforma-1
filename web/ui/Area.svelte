<!-- Texto de varias líneas. Crece con el contenido. -->
<script lang="ts">
  import type { HTMLTextareaAttributes } from 'svelte/elements'
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'
  let { etiqueta, valor = $bindable(), error, ayuda, obligatorio, ...resto }: PropsCampo & { valor: string } & Omit<HTMLTextareaAttributes, 'value'> = $props()
</script>

<Envoltura {etiqueta} {error} {ayuda} {obligatorio}>
  {#snippet children(a)}<textarea class="control" rows="3" {...a} bind:value={valor} {...resto}></textarea>{/snippet}
</Envoltura>

<style>
  textarea.control { padding-block: var(--e2); resize: vertical; field-sizing: content; min-height: 5.5rem; max-height: 20rem; }
</style>
