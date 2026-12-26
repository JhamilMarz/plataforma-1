<!-- Campo de una línea. Acepta los atributos de <input>: type, inputmode... -->
<script lang="ts">
  import type { HTMLInputAttributes } from 'svelte/elements'
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'

  type Props = PropsCampo & {
    valor: string
    /** Texto fijo dentro del campo, por ejemplo "Bs". */
    prefijo?: string
  } & Omit<HTMLInputAttributes, 'value' | 'prefix'>
  let { etiqueta, valor = $bindable(), error, ayuda, obligatorio, prefijo, ...resto }: Props = $props()
</script>

<Envoltura {etiqueta} {error} {ayuda} {obligatorio}>
  {#snippet children(a)}
    <span>
      {#if prefijo}<i>{prefijo}</i>{/if}
      <input class="control" {...a} bind:value={valor} {...resto} />
    </span>
  {/snippet}
</Envoltura>

<style>
  span { position: relative; display: flex; }
  i { display: flex; align-items: center; flex: none; padding: 0 var(--e3); border: 1px solid var(--borde-control); border-right: 0; border-radius: var(--radio) 0 0 var(--radio); background: var(--tenue); color: var(--texto-suave); font-style: normal; }
  i + input.control { border-radius: 0 var(--radio) var(--radio) 0; }
</style>
