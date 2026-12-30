<script lang="ts">
  import { Aviso, Boton, Buscador, Cabecera, Estado, Menu, Paginador, Pestanas, Tabla, Vacio, comoError, crearLista, notificar, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { descargar, paraExcel } from './archivos.ts'
  import Foto from './Foto.svelte'
  import { dinero } from './dinero.ts'
  import { cantidad } from './numeros.ts'
  import type { Articulo } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let busca = $state('')
  // svelte-ignore state_referenced_locally
  let vista = $state(m.params.vista ?? '')
  let categoria = $state('')
  let categorias = $state.raw<string[]>([])
  let bajando = $state(false)
  // svelte-ignore state_referenced_locally
  m.api.get<string[]>('/articulos/categorias').then((c) => (categorias = c), () => {})
  const filtros = () => ({ q: busca.trim(), vista, categoria })
  const lista = crearLista((c) => m.api.get<Pagina<Articulo>>('/articulos', c), {
    filtros, contar: async (f) => (await m.api.get<{ total: number }>('/articulos/total', f)).total,
  })
  const poco = (a: Articulo) => Number(a.minimo) > 0 && Number(a.existencia) <= Number(a.minimo)

  async function bajar() {
    bajando = true
    try {
      const filas: (string | number)[][] = [['SKU', 'Nombre', 'Código de barras', 'Categoría', 'Unidad', 'Precio de venta', 'Costo', 'Existencia', 'Mínimo']]
      let despues: string | null = null
      do {
        const p: Pagina<Articulo> = await m.api.get('/articulos', { ...filtros(), despues, limite: 100 })
        for (const a of p.items) filas.push([a.sku, a.nombre, a.codigo, a.categoria, a.unidad, paraExcel(a.precio), paraExcel(a.costo), paraExcel(a.existencia), paraExcel(a.minimo)])
        despues = p.siguiente
      } while (despues)
      descargar('productos.csv', filas)
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    } finally {
      bajando = false
    }
  }
</script>

<Cabecera titulo="Productos" accion={m.puede('inventario.productos') ? { texto: 'Nuevo producto', href: m.enlace('/productos/nuevo') } : undefined}>
  {#if vista === 'reponer' && m.puede('inventario.comprar')}<Boton href={m.enlace('/compras/reponer')}>Crear compra para reponer</Boton>{/if}
  <Menu etiqueta="Importar y descargar" opciones={[
    ...(m.puede('inventario.productos') ? [{ texto: 'Importar desde Excel', href: m.enlace('/productos/importar') }] : []),
    { texto: bajando ? 'Descargando…' : 'Descargar esta lista', alElegir: () => bajando || bajar() },
  ]} />
</Cabecera>
<Buscador etiqueta="Buscar por nombre, SKU o código" bind:valor={busca} />
<Pestanas etiqueta="Qué productos" bind:valor={vista} opciones={[{ id: '', texto: 'Activos' }, { id: 'reponer', texto: 'Por reponer' }, { id: 'agotados', texto: 'Agotados' }, { id: 'inactivos', texto: 'Desactivados' }]} />
{#if categorias.length > 0}
  <label>Categoría
    <select bind:value={categoria}><option value="">Todas</option>{#each categorias as c (c)}<option>{c}</option>{/each}</select>
  </label>
{/if}

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Nombre', 'SKU', 'Categoría', { texto: 'Existencia', numero: true }, { texto: 'Precio', numero: true }]}>
    {#each lista.items as a (a.id)}
      <tr>
        <td><Foto {m} imagen={a.imagen} nombre={a.nombre} /><a class="nombre" href={m.enlace(`/productos/${a.id}`)}>{a.nombre}</a></td>
        <td>{a.sku}</td>
        <td>{a.categoria}</td>
        <td class="numero">{#if a.activo && poco(a)}<Estado tipo="alerta">{cantidad(a.existencia)} {a.unidad}</Estado>{:else}{cantidad(a.existencia)} {a.unidad}{/if}</td>
        <td class="numero fin">{dinero(m.empresa, a.precio)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca || vista || categoria}
    <Aviso>{busca ? `Ningún producto coincide con «${busca}».` : vista === 'reponer' ? 'Nada por reponer. Un producto aparece aquí cuando llega a su mínimo.' : 'No hay productos para mostrar aquí.'}</Aviso>
  {:else if m.puede('inventario.productos')}
    <Vacio titulo="Todavía no hay productos" detalle="Trae los que ya tienes desde un Excel, o crea el primero con el botón Nuevo producto." accion={{ texto: 'Importar desde Excel', href: m.enlace('/productos/importar') }} />
  {:else}<Aviso>Todavía no hay productos.</Aviso>{/if}
{/if}

<style>
  .nombre { margin-left: var(--e3); }
  label { display: flex; align-items: center; gap: var(--e2); margin-bottom: var(--e4); color: var(--texto-suave); }
  select { min-height: var(--control); max-width: 16rem; padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto); }
  @media (max-width: 599px) { .nombre { margin-left: 0; } }
</style>
