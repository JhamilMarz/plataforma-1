<!-- Tablero: indicadores arriba y gráficas debajo. Pasa el puntero, toca o usa las flechas para ver cada valor. -->
<script lang="ts">
  import { Barras, Dona, Indicador, Lineas, Panel, Ranking, Tablero, entero } from '@plataforma/ui'
  const bs = (n: number) => `Bs ${entero(n)}`
  const meses = ['jul', 'ago', 'sep', 'oct', 'nov', 'dic']
</script>

<Tablero>
  <Indicador etiqueta="Ventas del mes" valor="Bs 48.200" cambio={12.4} tendencia={[31, 35, 33, 40, 43, 48]} />
  <Indicador etiqueta="Pedidos" valor="312" cambio={-3.1} tendencia={[290, 310, 335, 330, 322, 312]} />
  <Indicador etiqueta="Por cobrar" valor="Bs 9.150" cambio={-18} bueno="baja" tendencia={[14, 13, 13, 12, 11, 9]} />
  <Indicador etiqueta="Clientes nuevos" valor="27" cambio={0} tendencia={[20, 24, 22, 29, 27, 27]} />
  <Panel titulo="Ventas por mes" detalle="Últimos seis meses">
    <Barras titulo="Ventas por mes" categorias={meses} series={[{ nombre: 'Ventas', valores: [31000, 35400, 33100, 40250, 42900, 48200] }]} formato={bs} />
  </Panel>
  <Panel titulo="Ingresos y gastos">
    <Lineas titulo="Ingresos y gastos por mes" categorias={meses} series={[{ nombre: 'Ingresos', valores: [31000, 35400, 33100, 40250, 42900, 48200] }, { nombre: 'Gastos', valores: [22000, 24100, 27800, 26000, 29900, 30100] }]} formato={bs} />
  </Panel>
  <Panel titulo="Ventas por categoría">
    <Dona titulo="Ventas por categoría" formato={bs} partes={[{ nombre: 'Café', valor: 18400 }, { nombre: 'Té', valor: 9100 }, { nombre: 'Granos', valor: 8300 }, { nombre: 'Dulces', valor: 6200 }, { nombre: 'Bebidas', valor: 3700 }, { nombre: 'Tazas', valor: 1500 }, { nombre: 'Libros', valor: 1000 }]} />
  </Panel>
  <Panel titulo="Productos más vendidos">
    <Ranking titulo="Productos más vendidos" formato={(n) => `${n} u.`} filas={[{ nombre: 'Café molido 250 g', valor: 420 }, { nombre: 'Quinua real 500 g', valor: 310 }, { nombre: 'Té de coca, 20 bolsitas', valor: 185 }, { nombre: 'Miel de abeja del Chaco 1 kg', valor: 96 }]} />
  </Panel>
</Tablero>
