<!-- Historial de existencias, de un producto o de todos. -->
<script lang="ts">
  import { Aviso, Paginador, Tabla, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { cantidad } from './numeros.ts'
  import { MOTIVOS, MOVIMIENTOS, numeroDe, type Tipo } from './textos.ts'
  import type { Movimiento } from './tipos.gen.ts'

  let { m, articulo = '', tipo = '' }: { m: ContextoModulo; articulo?: string; tipo?: string } = $props()
  const lista = crearLista((c) => m.api.get<Pagina<Movimiento>>('/movimientos', c), { filtros: () => ({ articulo, tipo }) })
  const deOrden = (x: Movimiento): Tipo => (x.tipo.endsWith('venta') ? 'venta' : 'compra')
  function porQue(x: Movimiento) {
    const motivo = MOTIVOS.find((o) => o.id === x.motivo)?.texto
    return [MOVIMIENTOS[x.tipo], motivo?.toLowerCase(), x.nota].filter(Boolean).join(': ')
  }
</script>

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={[...(articulo ? [] : ['Producto']), 'Movimiento', 'Fecha', 'Almacén', 'Hecho por', { texto: 'Cantidad', numero: true }, { texto: 'Queda', numero: true }]}>
    {#each lista.items as x (x.id)}
      <tr>
        {#if !articulo}<td><a href={m.enlace(`/productos/${x.articulo_id}`)}>{x.articulo}</a></td>{/if}
        <td>{#if x.orden_id && x.numero != null && m.puede(deOrden(x) === 'venta' ? 'inventario.vender' : 'inventario.comprar')}{MOVIMIENTOS[x.tipo]} <a href={m.enlace(`/${deOrden(x)}s/${x.orden_id}`)}>{numeroDe(deOrden(x), x.numero)}</a>{:else}{porQue(x)}{/if}</td>
        <td>{escribirFecha(x.fecha)}</td>
        <td>{x.almacen}</td>
        <td>{x.hecho_por}</td>
        <td class="numero fin"><span class={{ entra: Number(x.cantidad) > 0 }}>{Number(x.cantidad) > 0 ? '+' : ''}{cantidad(x.cantidad)} {x.unidad}</span></td>
        <td class="numero" data-unidad="quedan">{cantidad(x.saldo)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}<Aviso>No hay movimientos para mostrar.</Aviso>{/if}

<style>.entra { color: var(--bien); }</style>
