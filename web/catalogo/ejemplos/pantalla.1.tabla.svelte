<!-- Lista con búsqueda y páginas: las páginas se piden con crearLista y se recorren con Paginador. El total solo se cuenta si se pulsa Ver. En el celular cada fila pasa a dos líneas. -->
<script lang="ts">
  import { Aviso, Buscador, Cabecera, Estado, Menu, Paginador, Tabla, crearLista, notificar, type Pagina } from '@plataforma/ui'

  interface Pedido { id: string; cliente: string; fecha: string; total: string; pagado: boolean }

  let q = $state('')
  const lista = crearLista<Pedido>((consulta) => pedir(consulta), {
    filtros: () => ({ q: q.trim() }),
    contar: async (f) => filtrar(f.q!).length,
  })

  // En un módulo esto es: (consulta) => m.api.get<Pagina<Pedido>>('/', consulta)
  const nombres = ['Farmacia Bolívar', 'Café del Valle', 'Comercial Andina', 'Hotel Mirador']
  const todos = Array.from({ length: 137 }, (_, i): Pedido => ({
    id: String(1000 - i), cliente: nombres[i % 4]!, fecha: `${28 - (i % 28)} dic`, total: `${(i * 37) % 900 + 45}.00`, pagado: i % 3 > 0,
  }))
  const filtrar = (texto: string) => todos.filter((p) => `${p.id} ${p.cliente}`.toLowerCase().includes(texto.toLowerCase()))
  async function pedir(c: Record<string, string | number | null>): Promise<Pagina<Pedido>> {
    const filas = filtrar(String(c.q)).filter((p) => !c.despues || Number(p.id) < Number(c.despues))
    const items = filas.slice(0, Number(c.limite))
    return { items, siguiente: filas.length > items.length ? items.at(-1)!.id : null }
  }
</script>

<Cabecera titulo="Pedidos" accion={{ texto: 'Nuevo pedido', onclick: () => notificar('Aquí se abriría el formulario') }} />
<Buscador etiqueta="Buscar por número o cliente" bind:valor={q} />
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Cliente', 'Número', 'Fecha', 'Estado', { texto: 'Total', numero: true }]}>
    {#each lista.items as p (p.id)}
      <tr>
        <td><a href="#pantalla">{p.cliente}</a></td>
        <td>N.º {p.id}</td>
        <td>{p.fecha}</td>
        <td><Estado tipo={p.pagado ? 'bien' : 'alerta'}>{p.pagado ? 'Pagado' : 'Pendiente'}</Estado></td>
        <td class="numero fin">{p.total}</td>
        <td><Menu etiqueta="Acciones del pedido {p.id}" opciones={[{ texto: 'Duplicar', alElegir: () => notificar('Pedido duplicado') }, { texto: 'Anular', peligro: true, alElegir: () => notificar('Pedido anulado') }]} /></td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  <Aviso>Ningún pedido coincide con «{q}».</Aviso>
{/if}
