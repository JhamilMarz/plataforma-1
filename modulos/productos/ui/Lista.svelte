<script lang="ts">
  import { Aviso, Buscador, Cabecera, Confirmar, Menu, Paginador, Tabla, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Producto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()

  let busca = $state('')
  let porEliminar = $state<Producto | null>(null)
  const lista = crearLista((c) => m.api.get<Pagina<Producto>>('/', c), {
    filtros: () => ({ q: busca.trim() }),
    contar: async (f) => (await m.api.get<{ total: number }>('/total', f)).total,
  })

  async function eliminar() {
    await m.api.delete(`/${porEliminar!.id}`)
    porEliminar = null
    await lista.recargar()
  }
</script>

<Cabecera titulo="Productos" accion={m.puede('productos.editar') ? { texto: 'Nuevo producto', href: m.enlace('/nuevo') } : undefined} />
<Buscador etiqueta="Buscar por nombre o SKU" bind:valor={busca} />

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Nombre', 'SKU', { texto: 'Precio', numero: true }]} acciones={m.puede('productos.eliminar')}>
    {#each lista.items as p (p.id)}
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
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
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
