<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Indicador, Lineas, Panel, Ranking, Tablero, Vacio, comoError, escribirFecha, hoy, type ContextoModulo } from '@plataforma/ui'
  import { dinero } from './dinero.ts'
  import { cantidad } from './numeros.ts'
  import type { Resumen } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  let r = $state.raw<Resumen>()
  let error = $state('')
  // svelte-ignore state_referenced_locally
  m.api.get<Resumen>('/resumen', { hoy: hoy() }).then((x) => (r = x), (e) => (error = comoError(e).message))
  /** Cambio en porcentaje. Sin nada con qué comparar, no se muestra. */
  const cambio = (ahora: string, antes: string) => (Number(antes) > 0 ? Math.round((Number(ahora) / Number(antes) - 1) * 1000) / 10 : undefined)
  const plata = (n: number) => dinero(m.empresa, n)
</script>

<Cabecera titulo="Inicio">
  {#if m.puede('inventario.comprar')}<Boton href={m.enlace('/compras/nueva')}>Nueva compra</Boton>{/if}
  {#if m.puede('inventario.vender')}<Boton tono="principal" href={m.enlace('/vender')}>Vender</Boton>{/if}
</Cabecera>

{#if error}<Aviso tipo="error">{error}</Aviso>
{:else if !r}<Cargando filas={5} />
{:else if r.articulos === 0 && m.puede('inventario.productos')}
  <Vacio titulo="Empieza con tus productos" detalle="Trae tu lista desde un Excel. Nosotros reconocemos las columnas." accion={{ texto: 'Importar desde Excel', href: m.enlace('/productos/importar') }} />
  <p><a href={m.enlace('/productos/nuevo')}>O crea el primero a mano</a></p>
{:else}
  <Tablero>
    {#if r.dinero}
      <Indicador etiqueta="Ventas del mes" valor={dinero(m.empresa, r.dinero.ventas)} cambio={cambio(r.dinero.ventas, r.dinero.ventas_antes)} contra="que el mes pasado a esta fecha" href={m.puede('inventario.vender') ? m.enlace('/ventas') : undefined} />
      <Indicador etiqueta="Ganancia del mes" valor={dinero(m.empresa, r.dinero.ganancia)} cambio={cambio(r.dinero.ganancia, r.dinero.ganancia_antes)} contra="que el mes pasado a esta fecha" href={m.enlace('/reportes')} />
      <Indicador etiqueta="Valor del inventario" valor={dinero(m.empresa, r.dinero.valor)} href={m.enlace('/reportes')} />
    {/if}
    {#if r.por_cobrar != null}<Indicador etiqueta="Te deben" valor={dinero(m.empresa, r.por_cobrar)} href={m.enlace('/ventas/ver/porpagar')} />{/if}
    {#if r.por_pagar != null}<Indicador etiqueta="Debes a proveedores" valor={dinero(m.empresa, r.por_pagar)} href={m.enlace('/compras/ver/porpagar')} />{/if}
    <Indicador etiqueta="Por reponer" valor={cantidad(r.por_reponer)} href={m.enlace('/productos/ver/reponer')} />
    {#if !r.dinero}
      <Indicador etiqueta="Productos" valor={cantidad(r.articulos)} href={m.enlace('/productos')} />
      <Indicador etiqueta="Agotados" valor={cantidad(r.agotados)} href={m.enlace('/productos/ver/agotados')} />
    {/if}
    {#if r.por_entregar != null}<Indicador etiqueta="Ventas por entregar" valor={cantidad(r.por_entregar)} href={m.enlace('/ventas/ver/pendientes')} />{/if}
    {#if r.por_recibir != null}<Indicador etiqueta="Compras por recibir" valor={cantidad(r.por_recibir)} href={m.enlace('/compras/ver/pendientes')} />{/if}
    {#if r.dinero}
      <Panel titulo="Ventas por día" detalle="Últimos 30 días">
        <Lineas area titulo="Ventas por día" categorias={r.dias.map((d) => escribirFecha(d.fecha).split(' ').slice(0, 2).join(' '))} series={[{ nombre: 'Ventas', valores: r.dias.map((d) => Number(d.ventas)) }]} formato={plata} />
      </Panel>
      <Panel titulo="Lo más vendido" detalle="Últimos 30 días">
        {#if r.mas_vendidos.length > 0}
          <Ranking titulo="Lo más vendido" formato={plata} filas={r.mas_vendidos.map((x) => ({ nombre: x.nombre, valor: Number(x.importe), href: m.enlace(`/productos/${x.id}`) }))} />
        {:else}Aparecerá aquí con tus primeras ventas.{/if}
      </Panel>
    {/if}
  </Tablero>
{/if}

<style>p { text-align: center; }</style>
