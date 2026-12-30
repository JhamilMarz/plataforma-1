<script lang="ts">
  import Aviso from './Aviso.svelte'
  import Boton from './Boton.svelte'
  import { comoError } from './api.ts'

  // Se muestra mientras exista: {#if algo}<Confirmar ... />{/if}
  let { titulo, detalle, accion, tono = 'peligro', alConfirmar, alCerrar }: {
    titulo: string
    detalle: string
    /** Texto del botón, con el verbo de la acción: "Eliminar". */
    accion: string
    /** 'principal' si se puede deshacer o no se pierde nada. */
    tono?: 'peligro' | 'principal'
    alConfirmar: () => Promise<void>
    alCerrar: () => void
  } = $props()

  let ocupado = $state(false)
  let error = $state('')
  const id = $props.id()

  async function confirmar() {
    ocupado = true
    error = ''
    try {
      await alConfirmar()
    } catch (e) {
      error = comoError(e).message
    } finally {
      ocupado = false
    }
  }
</script>

<dialog aria-labelledby={id} onclose={alCerrar} {@attach (d) => { d.showModal(); return () => d.close() }}>
  <h2 {id}>{titulo}</h2>
  <p>{detalle}</p>
  {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
  <div>
    <Boton onclick={alCerrar} disabled={ocupado}>Cancelar</Boton>
    <Boton {tono} onclick={confirmar} disabled={ocupado}>{accion}</Boton>
  </div>
</dialog>

<style>
  dialog {
    width: min(26rem, calc(100vw - 2rem)); padding: var(--e5);
    border: 1px solid var(--borde); border-radius: calc(var(--radio) * 2);
    background: var(--superficie); color: var(--texto);
  }
  dialog::backdrop { background: rgb(0 0 0 / 0.45); }
  h2 { margin: 0 0 var(--e2); font-size: 1.125rem; }
  p { margin: 0 0 var(--e4); color: var(--texto-suave); overflow-wrap: anywhere; }
  div { display: flex; justify-content: flex-end; gap: var(--e2); margin-top: var(--e4); }
</style>
