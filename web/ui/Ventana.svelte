<!-- Formulario en una ventana. Se muestra mientras exista: {#if algo}<Ventana ... />{/if} -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import Aviso from './Aviso.svelte'
  import Boton from './Boton.svelte'
  import { comoError, type ErrorApi } from './api.ts'
  import type { EstadoFormulario } from './formulario.svelte.ts'

  let { titulo, accion, lado = false, f, alGuardar, alCerrar, children }: {
    titulo: string
    /** Texto del botón, con el verbo de la acción: "Invitar". */
    accion: string
    /** Ocupa el costado derecho, para formularios largos. */
    lado?: boolean
    /** Lo que devuelve crearFormulario, para validar antes de enviar. */
    f?: EstadoFormulario
    /** Sin f: guarda, y lo que falle se muestra aquí. */
    alGuardar?: () => Promise<void>
    alCerrar: () => void
    /** Los campos. Reciben los mensajes de error de cada uno. */
    children: Snippet<[Record<string, string>]>
  } = $props()

  let ocupado = $state(false)
  let error = $state<ErrorApi>()
  const mensaje = $derived(f ? f.error : error?.message)
  const espera = $derived(f ? f.ocupado : ocupado)
  const id = $props.id()

  async function guardar(e: SubmitEvent) {
    e.preventDefault()
    if (f) return void (await f.enviar())
    ocupado = true
    error = undefined
    try {
      await alGuardar?.()
    } catch (e) {
      error = comoError(e)
    } finally {
      ocupado = false
    }
  }
</script>

<dialog class={{ lado }} aria-labelledby={id} onclose={alCerrar} {@attach (d) => { d.showModal(); return () => d.close() }}>
  <form onsubmit={guardar} novalidate>
    <h2 {id}>{titulo}</h2>
    {#if mensaje}<Aviso tipo="error">{mensaje}</Aviso>{/if}
    {@render children(f ? f.errores : (error?.campos ?? {}))}
    <div>
      <Boton onclick={alCerrar} disabled={espera}>Cancelar</Boton>
      <Boton tono="principal" type="submit" disabled={espera}>{accion}</Boton>
    </div>
  </form>
</dialog>

<style>
  dialog {
    width: min(30rem, calc(100vw - 2rem)); padding: var(--e5);
    border: 1px solid var(--borde); border-radius: calc(var(--radio) * 2);
    background: var(--superficie); color: var(--texto);
  }
  .lado { width: min(32rem, 100vw); max-width: none; height: 100dvh; max-height: none; margin: 0 0 0 auto; border-width: 0 0 0 1px; border-radius: 0; }
  dialog::backdrop { background: rgb(0 0 0 / 0.45); }
  form { display: grid; gap: var(--e4); }
  h2 { margin: 0; font-size: 1.125rem; }
  div { display: flex; justify-content: flex-end; gap: var(--e2); }
</style>
