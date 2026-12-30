<!-- Agrega productos escribiendo o con un lector de código de barras. El lector
     escribe el código y Enter de golpe: aquí Enter espera el resultado. -->
<script lang="ts">
  import { comoError, type ContextoModulo } from '@plataforma/ui'
  import { dinero } from './dinero.ts'
  import { cantidad } from './numeros.ts'
  import type { Encontrado } from './tipos.gen.ts'

  let { m, compra, error, alElegir }: { m: ContextoModulo; compra: boolean; error?: string; alElegir: (p: Encontrado) => void } = $props()
  const id = $props.id()
  let campo: HTMLInputElement
  let texto = $state('')
  let abierta = $state(false)
  let resultados = $state.raw<Encontrado[]>([])
  let marcada = $state(0)
  let estado = $state<'' | 'buscando' | 'nada'>('')
  let fallo = $state('')
  let pedido = 0
  let espera: ReturnType<typeof setTimeout> | undefined
  let elegirAlLlegar = false

  export function enfocar() { campo.focus() }

  function buscar(demora: number) {
    const este = ++pedido
    clearTimeout(espera)
    estado = 'buscando'
    abierta = true
    marcada = 0
    espera = setTimeout(async () => {
      const q = texto.trim()
      try {
        const r = await m.api.get<Encontrado[]>('/articulos/buscar', { q })
        if (este !== pedido) return
        resultados = r
        estado = r.length ? '' : 'nada'
        fallo = ''
        if (elegirAlLlegar) {
          const exacto = r.find((p) => p.codigo === q || p.sku === q.toUpperCase()) ?? (r.length === 1 ? r[0] : undefined)
          if (exacto) elegir(exacto)
        }
      } catch (e) {
        if (este !== pedido) return
        fallo = comoError(e).message
        cerrar()
      }
      elegirAlLlegar = false
    }, demora)
  }
  function cerrar() {
    pedido++
    clearTimeout(espera)
    abierta = false
    estado = ''
    elegirAlLlegar = false
  }
  function elegir(p: Encontrado) {
    alElegir(p)
    texto = ''
    cerrar()
  }
  function tecla(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      e.preventDefault() // no guarda el formulario
      if (estado === 'buscando') { elegirAlLlegar = true; if (texto.trim()) buscar(0); elegirAlLlegar = true }
      else if (abierta && resultados[marcada]) elegir(resultados[marcada]!)
    } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      if (!abierta) return buscar(0)
      const n = resultados.length
      if (n) marcada = (marcada + (e.key === 'ArrowDown' ? 1 : n - 1)) % n
      document.getElementById(`${id}-${marcada}`)?.scrollIntoView({ block: 'nearest' })
    } else if (e.key === 'Escape' && abierta) {
      e.preventDefault()
      cerrar()
    }
  }
</script>

<div class="todo">
  <label for={id}>Agregar producto</label>
  <input
    {id} bind:this={campo} bind:value={texto} type="text" role="combobox" autocomplete="off" placeholder="Nombre, SKU o código de barras"
    aria-expanded={abierta} aria-controls="{id}-lista" aria-autocomplete="list" aria-invalid={error || fallo ? 'true' : undefined} aria-describedby={error || fallo ? `${id}-nota` : undefined}
    aria-activedescendant={abierta && resultados.length ? `${id}-${marcada}` : undefined}
    oninput={() => buscar(200)} onclick={() => abierta || buscar(0)} onkeydown={tecla} onblur={cerrar}
  />
  {#if abierta}
    <div class="lista" id="{id}-lista" role="listbox" aria-label="Productos">
      {#if estado}<p role="status">{estado === 'buscando' ? 'Buscando…' : 'Ningún producto coincide.'}</p>
      {:else}
        {#each resultados as p, i (p.id)}
          <!-- El foco se queda en el campo: el teclado se maneja allí. -->
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_interactive_supports_focus -->
          <div id="{id}-{i}" role="option" aria-selected={i === marcada} onpointerdown={(e) => e.preventDefault()} onclick={() => elegir(p)}>
            <span>{p.nombre}<small>{p.sku}</small></span>
            <span class="fin">{dinero(m.empresa, compra ? (p.costo ?? '0') : p.precio)}<small class={{ sin: Number(p.disponible) <= 0 }}>{cantidad(p.disponible)} {p.unidad} disponibles</small></span>
          </div>
        {/each}
      {/if}
    </div>
  {/if}
  {#if error || fallo}<p class="error" id="{id}-nota">{error || fallo}</p>{/if}
</div>

<style>
  .todo { position: relative; display: grid; gap: var(--e1); }
  label { font-weight: 550; }
  input { width: 100%; min-height: var(--control); padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); }
  input[aria-invalid] { border-color: var(--peligro); }
  .lista { position: absolute; top: calc(100% + 4px); left: 0; right: 0; z-index: 5; max-height: 20rem; overflow-y: auto; padding: var(--e1); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); box-shadow: var(--sombra); }
  [role='option'] { display: flex; justify-content: space-between; gap: var(--e3); padding: var(--e2) var(--e3); border-radius: var(--radio); cursor: pointer; }
  [role='option']:hover { background: var(--tenue); }
  [aria-selected='true'] { background: var(--borde); }
  small { display: block; color: var(--texto-suave); font-size: 0.8125rem; }
  .fin { text-align: right; white-space: nowrap; }
  .sin { color: var(--peligro); }
  p { margin: 0; padding: var(--e2) var(--e3); color: var(--texto-suave); }
  p.error { padding: 0; color: var(--peligro); font-size: 0.875rem; }
</style>
