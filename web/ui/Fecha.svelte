<!-- Fecha en un formulario. El valor es texto AAAA-MM-DD, o ''. -->
<script lang="ts">
  import Calendario from './Calendario.svelte'
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'
  import Icono from './Icono.svelte'
  import { escribirFecha } from './fechas.ts'
  import { flotar } from './flotar.ts'

  let { etiqueta, valor = $bindable(), min, max, error, ayuda, obligatorio }: PropsCampo & { valor: string; min?: string; max?: string } = $props()
  const id = $props.id()
  let boton = $state<HTMLButtonElement>()!
  let lista = $state<HTMLDivElement>()!
  let abierto = $state(false)
</script>

<Envoltura {etiqueta} {error} {ayuda} {obligatorio}>
  {#snippet children({ 'aria-required': _, ...a })}
    <button type="button" class={['control', { vacio: !valor }]} {...a} bind:this={boton} popovertarget="{id}-calendario">
      {escribirFecha(valor) || 'Elige una fecha'}<Icono nombre="calendario" medida={18} />
    </button>
    <div bind:this={lista} id="{id}-calendario" popover {@attach flotar(() => boton, { lado: 'izquierda' })} onbeforetoggle={(e) => { if (e.newState === 'open') abierto = true }} ontoggle={(e) => (abierto = e.newState === 'open')}>
      {#if abierto}
        <Calendario {valor} {min} {max} alElegir={(f) => { valor = f; lista.hidePopover() }} />
        {#if valor && !obligatorio}<button type="button" class="quitar" onclick={() => { valor = ''; lista.hidePopover() }}>Quitar la fecha</button>{/if}
      {/if}
    </div>
  {/snippet}
</Envoltura>

<style>
  .control { display: flex; align-items: center; justify-content: space-between; text-align: left; cursor: pointer; }
  .vacio { color: var(--texto-suave); }
  div { position: fixed; inset: auto; margin: 0; padding: var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); box-shadow: var(--sombra); }
  .quitar { width: 100%; min-height: var(--control); margin-top: var(--e2); border: 0; border-radius: var(--radio); background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
</style>
