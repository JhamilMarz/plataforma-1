<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Detalle, Fecha, Indicador, Panel, Pestanas, Tabla, Tablero, comoError, hoy, sumarDias, type ContextoModulo } from '@plataforma/ui'
  import { descargar, paraExcel } from './archivos.ts'
  import { dinero } from './dinero.ts'
  import { cantidad } from './numeros.ts'
  import { medio } from './textos.ts'
  import type { ReporteDinero, ReporteVentas, ValorCategoria } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let cual = $state('ventas')
  let desde = $state(`${hoy().slice(0, 8)}01`)
  let hasta = $state(hoy())
  let ventas = $state.raw<ReporteVentas>()
  let plata = $state.raw<ReporteDinero>()
  let valor = $state.raw<ValorCategoria[]>()
  let error = $state('')
  let pedido = 0

  $effect(() => {
    const este = ++pedido
    error = ''
    const falla = (e: unknown) => { if (este === pedido) error = comoError(e).message }
    if (cual === 'ventas') m.api.get<ReporteVentas>('/reportes/ventas', { desde, hasta }).then((r) => { if (este === pedido) ventas = r }, falla)
    else if (cual === 'dinero') m.api.get<ReporteDinero>('/reportes/dinero', { desde, hasta }).then((r) => { if (este === pedido) plata = r }, falla)
    else m.api.get<ValorCategoria[]>('/reportes/valor').then((r) => { if (este === pedido) valor = r }, falla)
  })
  const suma = (que: 'costo' | 'venta') => (valor ?? []).reduce((s, c) => s + Number(c[que]), 0)
  const margen = $derived(ventas && Number(ventas.ventas) > 0 ? `${cantidad(((Number(ventas.ganancia) / Number(ventas.ventas)) * 100).toFixed(1))} %` : '–')

  function bajar() {
    if (cual === 'ventas' && ventas) descargar(`ventas-${desde}-${hasta}.csv`, [['SKU', 'Producto', 'Cantidad', 'Unidad', 'Ventas', 'Costo', 'Ganancia'], ...ventas.articulos.map((a) => [a.sku, a.nombre, paraExcel(a.cantidad), a.unidad, paraExcel(a.ventas), paraExcel(a.costo), paraExcel(a.ganancia)])])
    else if (cual === 'dinero' && plata) descargar(`dinero-${desde}-${hasta}.csv`, [['Concepto', 'Monto'], ['Entró', paraExcel(plata.entro)], ['Salió', paraExcel(plata.salio)], ...plata.medios.map((x) => [medio(x.nombre), paraExcel(x.importe)]), ...plata.motivos.map((x) => [`Caja: ${x.nombre}`, paraExcel(x.importe)])])
    else if (cual === 'valor' && valor) descargar('valor-del-inventario.csv', [['Categoría', 'Productos', 'Costo', 'A precio de venta'], ...valor.map((c) => [c.categoria || 'Sin categoría', c.articulos, paraExcel(c.costo), paraExcel(c.venta)])])
  }
</script>

<Cabecera titulo="Reportes"><Boton onclick={bajar}>Descargar</Boton></Cabecera>
<Pestanas etiqueta="Reporte" bind:valor={cual} opciones={[{ id: 'ventas', texto: 'Ventas y ganancia' }, { id: 'dinero', texto: 'Dinero' }, { id: 'valor', texto: 'Valor del inventario' }]} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}

{#if cual !== 'valor'}
  <div class="fechas">
    <Fecha etiqueta="Desde" obligatorio bind:valor={desde} max={hasta} />
    <Fecha etiqueta="Hasta" obligatorio bind:valor={hasta} min={desde} max={hoy()} />
    <Boton onclick={() => { hasta = hoy(); desde = hoy() }}>Hoy</Boton>
    <Boton onclick={() => { hasta = hoy(); desde = sumarDias(hoy(), -6) }}>7 días</Boton>
    <Boton onclick={() => { hasta = hoy(); desde = `${hoy().slice(0, 8)}01` }}>Este mes</Boton>
  </div>
{/if}
{#if cual === 'dinero'}
  {#if plata}
    <Tablero>
      <Indicador etiqueta="Entró" valor={dinero(m.empresa, plata.entro)} />
      <Indicador etiqueta="Salió" valor={dinero(m.empresa, plata.salio)} />
      <Indicador etiqueta="Quedó" valor={dinero(m.empresa, (Number(plata.entro) - Number(plata.salio)).toFixed(2))} />
      <Panel titulo="Por medio de pago" detalle="Lo que entró menos lo que salió">
        {#if plata.medios.length > 0}<Detalle datos={plata.medios.map((x) => ({ nombre: medio(x.nombre), valor: dinero(m.empresa, x.importe) }))} />{:else}No hubo pagos en esas fechas.{/if}
      </Panel>
      <Panel titulo="Gastos e ingresos de caja">
        {#if plata.motivos.length > 0}<Detalle datos={plata.motivos.map((x) => ({ nombre: x.nombre, valor: dinero(m.empresa, x.importe) }))} />{:else}No hubo en esas fechas.{/if}
      </Panel>
    </Tablero>
  {:else if !error}<Cargando filas={4} />{/if}
{:else if cual === 'ventas'}
  {#if ventas}
    <Tablero>
      <Indicador etiqueta="Ventas" valor={dinero(m.empresa, ventas.ventas)} />
      <Indicador etiqueta="Costo de lo vendido" valor={dinero(m.empresa, ventas.costo)} />
      <Indicador etiqueta="Ganancia" valor={dinero(m.empresa, ventas.ganancia)} />
      <Indicador etiqueta="Margen" valor={margen} />
    </Tablero>
    <div class="tabla">
      {#if ventas.articulos.length > 0}
        <Tabla acciones={false} columnas={['Producto', { texto: 'Cantidad', numero: true }, { texto: 'Ventas', numero: true }, { texto: 'Costo', numero: true }, { texto: 'Ganancia', numero: true }]}>
          {#each ventas.articulos as a (a.id)}
            <tr><td><a href={m.enlace(`/productos/${a.id}`)}>{a.nombre}</a></td><td class="numero">{cantidad(a.cantidad)} {a.unidad}</td><td class="numero fin">{dinero(m.empresa, a.ventas)}</td><td class="numero" data-unidad="costo">{dinero(m.empresa, a.costo)}</td><td class="numero" data-unidad="ganancia">{dinero(m.empresa, a.ganancia)}</td></tr>
          {/each}
        </Tabla>
        {#if ventas.articulos.length === 500}<p>Se muestran los 500 productos que más vendieron. Los totales incluyen todos.</p>{/if}
      {:else}<Aviso>No hubo ventas entregadas en esas fechas.</Aviso>{/if}
    </div>
  {:else if !error}<Cargando filas={4} />{/if}
{:else if valor}
  <Tablero>
    <Indicador etiqueta="Lo que costó" valor={dinero(m.empresa, suma('costo'))} />
    <Indicador etiqueta="A precio de venta" valor={dinero(m.empresa, suma('venta'))} />
  </Tablero>
  <div class="tabla">
    {#if valor.length > 0}
      <Tabla acciones={false} columnas={['Categoría', { texto: 'Productos', numero: true }, { texto: 'Costo', numero: true }, { texto: 'A precio de venta', numero: true }]}>
        {#each valor as c (c.categoria)}<tr><td>{c.categoria || 'Sin categoría'}</td><td class="numero" data-unidad="productos">{cantidad(c.articulos)}</td><td class="numero fin">{dinero(m.empresa, c.costo)}</td><td class="numero" data-unidad="a precio de venta">{dinero(m.empresa, c.venta)}</td></tr>{/each}
      </Tabla>
    {:else}<Aviso>Todavía no hay existencias.</Aviso>{/if}
  </div>
{:else if !error}<Cargando filas={4} />{/if}

<style>
  .fechas { display: flex; flex-wrap: wrap; align-items: end; gap: var(--e2); margin-bottom: var(--e4); }
  .fechas > :global([data-campo]) { flex: 0 1 12rem; }
  .tabla { margin-top: var(--e4); }
  p { color: var(--texto-suave); }
</style>
