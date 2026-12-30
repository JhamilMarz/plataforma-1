<!-- A qué lista agregar unas canciones. -->
<script lang="ts">
  import { Aviso, Boton, Icono, comoError, notificar } from '@plataforma/ui'
  import Caratula from './Caratula.svelte'
  import EditarLista from './EditarLista.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { deLista } from './tarjetas.ts'
  let { canciones, alCerrar }: { canciones: string[]; alCerrar: () => void } = $props()
  let nueva = $state(false)
  let ocupado = $state(false)
  let error = $state('')
  const id = $props.id()

  async function agregar(lista: string, nombre: string) {
    ocupado = true
    try {
      await biblioteca.agregarALista(lista, canciones)
      notificar(`Agregada a «${nombre}»`)
      alCerrar()
    } catch (e) {
      error = comoError(e).message
    } finally {
      ocupado = false
    }
  }
</script>

{#if nueva}
  <EditarLista {canciones} {alCerrar} alGuardar={(l) => notificar(`Se creó «${l.nombre}»`)} />
{:else}
  <dialog aria-labelledby={id} onclose={() => { if (!nueva) alCerrar() }} {@attach (d) => { d.showModal(); return () => d.close() }}>
    <h2 {id}>Agregar a una lista</h2>
    {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
    <ul>
      <li><button type="button" onclick={() => (nueva = true)}><span class="tapa mas"><Icono nombre="mas" /></span><strong>Nueva lista</strong></button></li>
      {#each biblioteca.listas as l (l.id)}
        {const esta = $derived(canciones.every((c) => l.canciones.includes(c)))}
        <li>
          <button type="button" disabled={ocupado || esta} onclick={() => agregar(l.id, l.nombre)}>
            <span class="tapa"><Caratula portada={deLista(l).portada} nombre={l.nombre} icono="cola" /></span>
            <span class="texto">{l.nombre}</span>
            {#if esta}<span class="esta"><Icono nombre="listo" medida={18} />Ya está</span>{/if}
          </button>
        </li>
      {/each}
    </ul>
    <div class="pie"><Boton onclick={alCerrar}>Cancelar</Boton></div>
  </dialog>
{/if}

<style>
  dialog { width: min(26rem, calc(100vw - 2rem)); padding: var(--e5); border: 1px solid var(--borde); border-radius: calc(var(--radio) * 2); background: var(--superficie); color: var(--texto); }
  dialog::backdrop { background: var(--velo); }
  h2 { margin: 0 0 var(--e3); font-size: 1.125rem; }
  ul { max-height: 50dvh; margin: 0 calc(-1 * var(--e2)); padding: 0; overflow-y: auto; list-style: none; }
  li button { display: flex; align-items: center; gap: var(--e3); width: 100%; padding: var(--e2); border: 0; border-radius: var(--radio); background: none; text-align: left; cursor: pointer; }
  li button:hover:enabled { background: var(--tenue); }
  li button:disabled { cursor: default; }
  .tapa { flex: none; width: 2.75rem; }
  .mas { display: grid; place-items: center; height: 2.75rem; border-radius: var(--radio); background: var(--borde); }
  .texto { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .esta { display: flex; gap: var(--e1); color: var(--texto-suave); font-size: 0.875rem; }
  .pie { display: flex; justify-content: flex-end; margin-top: var(--e4); }
</style>
