<!-- Elegir uno de una lista corta. Para listas largas, SeleccionBuscable. -->
<script lang="ts">
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'
  import Icono from './Icono.svelte'
  let { etiqueta, valor = $bindable(), opciones, vacio = 'Selecciona', error, ayuda, obligatorio, disabled }: PropsCampo & {
    valor: string
    opciones: { id: string; texto: string }[]
    /** Texto sin elección. */
    vacio?: string
    disabled?: boolean
  } = $props()
</script>

<Envoltura {etiqueta} {error} {ayuda} {obligatorio}>
  {#snippet children(a)}
    <span>
      <select class="control" {...a} bind:value={valor} {disabled}>
        <option value="" disabled={obligatorio}>{vacio}</option>
        {#each opciones as o (o.id)}<option value={o.id}>{o.texto}</option>{/each}
      </select>
      <Icono nombre="abajo" medida={18} />
    </span>
  {/snippet}
</Envoltura>

<style>
  span { position: relative; display: block; }
  select { appearance: none; padding-right: 2.25rem; text-overflow: ellipsis; }
  span > :global(svg) { position: absolute; right: var(--e3); top: calc(50% - 9px); pointer-events: none; }
</style>
