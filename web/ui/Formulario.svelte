<!-- Formulario con validación. Los campos van dentro, con f.valores y f.errores. -->
<script lang="ts">
  import { tick, type Snippet } from 'svelte'
  import Aviso from './Aviso.svelte'
  import Boton from './Boton.svelte'
  import type { EstadoFormulario } from './formulario.svelte.ts'

  let { f, accion = 'Guardar', cancelar, enLinea = false, children }: {
    /** Lo que devuelve crearFormulario. */
    f: EstadoFormulario
    /** Texto del botón, con el verbo de la acción. */
    accion?: string
    /** Enlace o función del botón Cancelar. */
    cancelar?: string | (() => void)
    /** Etiquetas a la izquierda del campo, en pantallas anchas. */
    enLinea?: boolean
    children: Snippet
  } = $props()

  let form: HTMLFormElement
  async function enviar(e: SubmitEvent) {
    e.preventDefault()
    if (await f.enviar()) return
    await tick()
    form?.querySelector<HTMLElement>('[aria-invalid="true"], [data-error] input')?.focus()
  }
</script>

<form bind:this={form} class={{ enLinea }} onsubmit={enviar} novalidate>
  {#if f.error}<Aviso tipo="error">{f.error}</Aviso>{/if}
  <div class="campos">{@render children()}</div>
  <div class={['botones', { fijos: cancelar }]}>
    <Boton tono="principal" type="submit" disabled={f.ocupado}>{accion}</Boton>
    {#if typeof cancelar === 'string'}<Boton href={cancelar}>Cancelar</Boton>
    {:else if cancelar}<Boton onclick={cancelar} disabled={f.ocupado}>Cancelar</Boton>{/if}
  </div>
</form>

<style>
  form { display: grid; gap: var(--e4); }
  .campos { display: grid; gap: var(--e4); max-width: 28rem; }
  .botones { display: flex; gap: var(--e2); }
  .fijos { position: sticky; bottom: 0; margin-inline: calc(-1 * var(--margen, 0px)); padding: var(--e3) var(--margen, 0px); border-top: 1px solid var(--borde); background: var(--fondo); }
  @media (min-width: 768px) {
    .enLinea .campos { max-width: 42rem; }
    .enLinea :global([data-campo]) { grid-template-columns: 12rem minmax(0, 1fr); column-gap: var(--e4); align-items: center; }
    .enLinea :global([data-campo] > p) { grid-column: 2; }
  }
  @media (max-width: 599px) { .botones > :global(*) { flex: 1; } }
</style>
