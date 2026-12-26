<script lang="ts">
  import { Aviso, Boton, Campo, Confirmar, comoError, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Producto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()

  let busca = $state('')
  let productos = $state<Producto[]>([])
  let siguiente = $state<string | null>(null)
  let cargando = $state(true)
  let error = $state('')
  let porEliminar = $state<Producto | null>(null)
  let pedido = 0

  async function cargar(despues: string | null = null) {
    const este = ++pedido
    cargando = true
    error = ''
    try {
      const p = await m.api.get<Pagina<Producto>>('/', { q: busca.trim(), despues })
      if (este !== pedido) return // llegó tarde: ya hay otra búsqueda
      productos = despues ? [...productos, ...p.items] : p.items
      siguiente = p.siguiente
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    } finally {
      if (este === pedido) cargando = false
    }
  }

  // Busca al dejar de escribir.
  $effect(() => {
    busca
    const espera = setTimeout(() => cargar(), busca ? 250 : 0)
    return () => clearTimeout(espera)
  })

  async function eliminar() {
    const id = porEliminar!.id
    await m.api.delete(`/${id}`)
    productos = productos.filter((p) => p.id !== id)
    porEliminar = null
  }
</script>

<div class="cabecera">
  <h1>Productos</h1>
  {#if m.puede('productos.editar')}
    <Boton tono="principal" href={m.enlace('/nuevo')}>Nuevo producto</Boton>
  {/if}
</div>

<div class="busqueda">
  <Campo etiqueta="Buscar por nombre o SKU" type="search" bind:valor={busca} />
</div>

{#if error}
  <Aviso tipo="error">{error}</Aviso>
{:else if productos.length > 0}
  <div class="tabla">
    <table>
      <thead>
        <tr>
          <th scope="col">SKU</th>
          <th scope="col">Nombre</th>
          <th scope="col" class="numero">Precio</th>
          {#if m.puede('productos.eliminar')}<th scope="col"><span class="oculto">Acciones</span></th>{/if}
        </tr>
      </thead>
      <tbody>
        {#each productos as p (p.id)}
          <tr>
            <td class="sku">{p.sku}</td>
            <td>
              {#if m.puede('productos.editar')}<a href={m.enlace(`/${p.id}`)}>{p.nombre}</a>{:else}{p.nombre}{/if}
            </td>
            <td class="numero">{p.precio}</td>
            {#if m.puede('productos.eliminar')}
              <td class="acciones"><Boton onclick={() => (porEliminar = p)} aria-label="Eliminar {p.nombre}">Eliminar</Boton></td>
            {/if}
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  {#if siguiente}
    <Boton onclick={() => cargar(siguiente)} disabled={cargando}>Ver más</Boton>
  {/if}
{:else if !cargando}
  <Aviso>
    {#if busca}Ningún producto coincide con «{busca}».{:else}Todavía no hay productos.{/if}
  </Aviso>
{/if}

{#if porEliminar}
  <Confirmar
    titulo="¿Eliminar este producto?"
    detalle="{porEliminar.nombre} ({porEliminar.sku}) se borrará del catálogo y no se podrá recuperar."
    accion="Eliminar"
    alConfirmar={eliminar}
    alCerrar={() => (porEliminar = null)}
  />
{/if}

<style>
  .cabecera { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--e3); }
  .busqueda { max-width: 24rem; margin-block: var(--e4); }
  .tabla { overflow-x: auto; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); margin-bottom: var(--e4); }
  table { width: 100%; border-collapse: collapse; }
  th, td { padding: var(--e2) var(--e4); text-align: left; }
  th { font-size: 0.875rem; color: var(--texto-suave); font-weight: 550; }
  tbody tr { border-top: 1px solid var(--borde); }
  td { overflow-wrap: break-word; }
  .sku, .numero { white-space: nowrap; }
  .numero { text-align: right; font-variant-numeric: tabular-nums; }
  .acciones { text-align: right; }
  @media (max-width: 32rem) { th, td { padding-inline: var(--e2); } }
  .oculto { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
</style>
