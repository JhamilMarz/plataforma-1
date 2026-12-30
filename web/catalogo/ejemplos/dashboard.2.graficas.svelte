<!-- Variantes: barras agrupadas y apiladas, línea con área, valores negativos y datos que faltan. Los colores salen de tokens.css, en orden fijo. -->
<script lang="ts">
  import { Barras, Lineas, Panel, Tablero } from '@plataforma/ui'
  const dias = ['lun', 'mar', 'mié', 'jue', 'vie', 'sáb', 'dom']
  const tiendas = [{ nombre: 'Centro', valores: [12, 15, 11, 18, 24, 30, 9] }, { nombre: 'Norte', valores: [8, 9, 14, 12, 16, 22, 5] }, { nombre: 'Sur', valores: [5, 7, 6, 9, 12, 15, 0] }]
  const visitas = Array.from({ length: 30 }, (_, i) => (i === 11 || i === 12 ? null : Math.round(200 + 80 * Math.sin(i / 3) + i * 6)))
</script>

<Tablero>
  <Panel titulo="Pedidos por tienda"><Barras titulo="Pedidos por tienda" categorias={dias} series={tiendas} /></Panel>
  <Panel titulo="Pedidos por día, apilados"><Barras apiladas titulo="Pedidos por día" categorias={dias} series={tiendas} /></Panel>
  <Panel titulo="Visitas por día" ancho={3}><Lineas area titulo="Visitas por día" categorias={visitas.map((_, i) => String(i + 1))} series={[{ nombre: 'Visitas', valores: visitas }]} /></Panel>
  <Panel titulo="Resultado" ancho={1}><Barras titulo="Resultado por trimestre" categorias={['T1', 'T2', 'T3', 'T4']} series={[{ nombre: 'Resultado', valores: [40, -15, 22, 35] }]} /></Panel>
</Tablero>
