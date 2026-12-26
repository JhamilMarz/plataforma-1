<!-- Formulario en una ventana. Se muestra mientras exista: {#if algo}<Ventana ... />{/if} -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Aviso, Boton, comoError, type ErrorApi } from '@plataforma/ui'

  let { titulo, accion, alGuardar, alCerrar, children }: {
    titulo: string
    /** Texto del botón, con el verbo de la acción: "Invitar". */
    accion: string
    alGuardar: () => Promise<void>
    alCerrar: () => void
    /** Los campos. Reciben los mensajes de error de cada uno. */
    children: Snippet<[Record<string, string>]>
  } = $props()

  let ocupado = $state(false)
  let error = $state<ErrorApi>()
  const id = $props.id()

  async function guardar(e: SubmitEvent) {
    e.preventDefault()
    ocupado = true
    error = undefined
    try {
      await alGuardar()
    } catch (e) {
      error = comoError(e)
    } finally {
      ocupado = false
    }
  }
</script>

<dialog aria-labelledby={id} onclose={alCerrar} {@attach (d) => { d.showModal(); return () => d.close() }}>
  <form onsubmit={guardar} novalidate>
    <h2 {id}>{titulo}</h2>
    {#if error}<Aviso tipo="error">{error.message}</Aviso>{/if}
    {@render children(error?.campos ?? {})}
    <div>
      <Boton onclick={alCerrar} disabled={ocupado}>Cancelar</Boton>
      <Boton tono="principal" type="submit" disabled={ocupado}>{accion}</Boton>
    </div>
  </form>
</dialog>

<style>
  dialog {
    width: min(30rem, calc(100vw - 2rem)); padding: var(--e5);
    border: 1px solid var(--borde); border-radius: calc(var(--radio) * 2);
    background: var(--superficie); color: var(--texto);
  }
  dialog::backdrop { background: rgb(0 0 0 / 0.45); }
  form { display: grid; gap: var(--e4); }
  h2 { margin: 0; font-size: 1.125rem; }
  div { display: flex; justify-content: flex-end; gap: var(--e2); }
</style>
