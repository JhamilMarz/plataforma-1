<!-- Elegir uno de una lista larga, escribiendo para buscar. La lista puede venir
     completa en opciones, o del servidor con buscar. -->
<script lang="ts">
  import Envoltura, { type PropsCampo } from './Envoltura.svelte'
  import { flotar } from './flotar.ts'

  type Opcion = { id: string; texto: string; detalle?: string }
  let { etiqueta, valor = $bindable(), texto = '', opciones = [], buscar, error, ayuda, obligatorio }: PropsCampo & {
    /** id de lo elegido, o ''. */
    valor: string
    /** Texto de lo ya elegido, cuando viene del servidor. */
    texto?: string
    opciones?: Opcion[]
    buscar?: (texto: string) => Promise<Opcion[]>
  } = $props()

  const id = $props.id()
  let campo = $state<HTMLInputElement>()!
  let lista = $state<HTMLDivElement>()!
  let elegida = $state<Opcion>()
  let escrito = $state<string | null>(null) // null: no está buscando
  let encontradas = $state<Opcion[]>([])
  let marcada = $state(0)
  let estado = $state<'' | 'buscando' | 'fallo'>('')
  let pedido = 0

  const actual = $derived(!valor ? '' : (elegida?.id === valor ? elegida.texto : opciones.find((o) => o.id === valor)?.texto) ?? texto)
  const plano = (t: string) => t.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

  async function filtrar(t: string) {
    const este = ++pedido
    marcada = 0
    if (!buscar) {
      encontradas = opciones.filter((o) => plano(`${o.texto} ${o.detalle ?? ''}`).includes(plano(t))).slice(0, 50)
      return
    }
    estado = 'buscando'
    await new Promise((r) => setTimeout(r, 250))
    if (este !== pedido) return
    try {
      const r = await buscar(t)
      if (este === pedido) [encontradas, estado] = [r, '']
    } catch {
      if (este === pedido) [encontradas, estado] = [[], 'fallo']
    }
  }
  function abrir() {
    if (escrito !== null) return
    escrito = actual
    lista.showPopover()
    filtrar('')
  }
  function cerrar() {
    pedido++
    escrito = null
    estado = ''
    lista?.hidePopover()
  }
  function elegir(o: Opcion) {
    elegida = o
    valor = o.id
    cerrar()
  }
  function alEscribir(t: string) {
    if (escrito === null) lista.showPopover()
    escrito = t
    if (!t) valor = ''
    filtrar(t.trim())
  }
  function tecla(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (escrito === null) return abrir()
      const n = encontradas.length
      if (n) marcada = (marcada + (e.key === 'ArrowDown' ? 1 : n - 1)) % n
      document.getElementById(`${id}-${marcada}`)?.scrollIntoView({ block: 'nearest' })
    } else if (e.key === 'Enter' && escrito !== null) {
      e.preventDefault()
      const o = encontradas[marcada]
      if (o && !estado) elegir(o)
    } else if (e.key === 'Escape' && escrito !== null) {
      e.preventDefault()
      e.stopPropagation()
      cerrar()
    }
  }
</script>

<Envoltura {etiqueta} {error} {ayuda} {obligatorio}>
  {#snippet children(a)}
    <input
      class="control" {...a} bind:this={campo} role="combobox" autocomplete="off" placeholder="Escribe para buscar"
      aria-expanded={escrito !== null} aria-controls="{id}-lista" aria-autocomplete="list"
      aria-activedescendant={escrito !== null && encontradas.length ? `${id}-${marcada}` : undefined}
      bind:value={() => escrito ?? actual, alEscribir} onclick={abrir} onkeydown={tecla} onblur={cerrar}
    />
    <div bind:this={lista} id="{id}-lista" class="lista" popover="manual" role="listbox" aria-label={etiqueta} {@attach flotar(() => campo, { lado: 'izquierda', ancho: true })}>
      {#if estado}<p role="status">{estado === 'buscando' ? 'Buscando…' : 'No se pudo buscar. Intenta de nuevo.'}</p>
      {:else}
        {#each encontradas as o, i (o.id)}
          <!-- El foco se queda en el campo: el teclado se maneja allí. -->
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_interactive_supports_focus -->
          <div id="{id}-{i}" role="option" tabindex="-1" aria-selected={o.id === valor} class={{ marcada: i === marcada }} onpointerdown={(e) => e.preventDefault()} onclick={() => elegir(o)}>
            {o.texto}{#if o.detalle}<small>{o.detalle}</small>{/if}
          </div>
        {:else}<p role="status">Nada coincide.</p>{/each}
      {/if}
    </div>
  {/snippet}
</Envoltura>

<style>
  .lista { position: fixed; inset: auto; margin: 0; max-height: 16rem; overflow-y: auto; padding: var(--e1); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); box-shadow: var(--sombra); }
  [role='option'] { display: flex; justify-content: space-between; align-items: center; gap: var(--e3); min-height: var(--control); padding: var(--e1) var(--e3); border-radius: var(--radio); cursor: pointer; }
  [role='option']:hover { background: var(--tenue); }
  [role='option'].marcada { background: var(--borde); }
  [aria-selected='true'] { font-weight: 600; }
  small { color: var(--texto-suave); font-size: 0.8125rem; font-weight: 400; }
  p { margin: 0; padding: var(--e2) var(--e3); color: var(--texto-suave); }
</style>
