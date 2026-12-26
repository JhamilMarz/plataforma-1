<!-- Cuando todavía no hay nada que mostrar. Dice qué hacer. -->
<script lang="ts">
  import Boton from './Boton.svelte'
  import Icono, { type NombreIcono } from './Icono.svelte'
  let { titulo, detalle, icono = 'buscar', accion }: { titulo: string; detalle?: string; icono?: NombreIcono; accion?: { texto: string; href: string } } = $props()
</script>

<div>
  <Icono nombre={icono} medida={32} />
  <strong>{titulo}</strong>
  {#if detalle}<p>{detalle}</p>{/if}
  {#if accion}<Boton tono="principal" href={accion.href}>{accion.texto}</Boton>{/if}
</div>

<style>
  div { display: grid; justify-items: center; gap: var(--e2); padding: var(--e6) var(--e4); color: var(--texto-suave); text-align: center; }
  strong { color: var(--texto); font-size: 1.0625rem; }
  p { max-width: 26rem; margin: 0 0 var(--e2); }
</style>
