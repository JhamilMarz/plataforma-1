<script lang="ts">
  import { Aviso, Boton, Buscador, Cabecera, Confirmar, Menu, Tabla, comoError, type ContextoModulo, type Pagina } from '@plataforma/ui'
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

<Cabecera titulo="Productos" accion={m.puede('productos.editar') ? { texto: 'Nuevo producto', href: m.enlace('/nuevo') } : undefined} />
<Buscador etiqueta="Buscar por nombre o SKU" bind:valor={busca} />

{#if error}
  <Aviso tipo="error">{error}</Aviso>
{:else if productos.length > 0}
  <Tabla columnas={['Nombre', 'SKU', { texto: 'Precio', numero: true }]} acciones={m.puede('productos.eliminar')}>
    {#each productos as p (p.id)}
      <tr>
        <td>{#if m.puede('productos.editar')}<a href={m.enlace(`/${p.id}`)}>{p.nombre}</a>{:else}{p.nombre}{/if}</td>
        <td>{p.sku}</td>
        <td class="numero fin">{p.precio}</td>
        {#if m.puede('productos.eliminar')}
          <td><Menu etiqueta="Acciones de {p.nombre}" opciones={[{ texto: 'Eliminar', peligro: true, alElegir: () => (porEliminar = p) }]} /></td>
        {/if}
      </tr>
    {/each}
  </Tabla>
  {#if siguiente}
    <p><Boton onclick={() => cargar(siguiente)} disabled={cargando}>Ver más</Boton></p>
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
