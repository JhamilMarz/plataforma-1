<script lang="ts">
  import { Aviso, Barras, Cabecera, Cargando, Dona, Fecha, Indicador, Panel, Pestanas, Ranking, Tablero, comoError, entero, hoy, type ContextoModulo } from '@plataforma/ui'
  import Quien from './Quien.svelte'
  import { mirada, usarBase } from './base.svelte.ts'
  import { lapso, nombreMes, periodo, porcentaje, redondo } from './formato.ts'
  import type { Reporte } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  let cual = $state('mes')
  let propio = $state(periodo('trimestre', hoy()))
  const rango = $derived(cual === 'otro' ? propio : periodo(cual, hoy()))

  let r = $state.raw<Reporte | null>(null)
  let error = $state('')
  $effect(() => {
    let vigente = true
    m.api.get<Reporte>('/reporte', { desde: rango.desde, hasta: rango.hasta, responsable: mirada.quien }).then(
      (x) => { if (vigente) [r, error] = [x, ''] },
      (e) => { if (vigente) error = comoError(e).message },
    )
    return () => { vigente = false }
  })
  const plata = (n: number) => redondo(n, base.moneda)
  const horas = (h: number) => (h < 1 ? 'menos de 1 h' : h < 48 ? `${entero(h)} h` : `${entero(Math.round(h / 24))} días`)
</script>

<Cabecera titulo="Reportes"><Quien {m} /></Cabecera>
<Pestanas etiqueta="Periodo" bind:valor={cual} opciones={[{ id: 'mes', texto: 'Este mes' }, { id: 'pasado', texto: 'Mes pasado' }, { id: 'trimestre', texto: 'Últimos 3 meses' }, { id: 'anio', texto: 'Este año' }, { id: 'otro', texto: 'Otro' }]} />
{#if cual === 'otro'}
  <div class="rango"><Fecha etiqueta="Desde" obligatorio max={propio.hasta} bind:valor={propio.desde} /><Fecha etiqueta="Hasta" obligatorio min={propio.desde} bind:valor={propio.hasta} /></div>
{/if}

{#if error}<Aviso tipo="error">{error}</Aviso>
{:else if !r}<Cargando />
{:else}
  <Tablero>
    <Indicador etiqueta="Ganado en {r.ganadas} {r.ganadas === 1 ? 'venta' : 'ventas'}" valor={plata(Number(r.monto))} />
    <Indicador etiqueta="Efectividad" valor={r.ganadas + r.perdidas ? `${porcentaje(r.ganadas, r.ganadas + r.perdidas)} %` : '–'} />
    <Indicador etiqueta="Días para ganar una venta" valor={r.ganadas ? entero(r.dias_promedio) : '–'} />
    <Indicador etiqueta="Casos resueltos de {r.casos_nuevos} nuevos" valor={String(r.casos_resueltos)} />
    {#if r.ganadas + r.perdidas === 0}
      <Panel ancho={4}><p>No se cerró ninguna venta en este periodo.</p></Panel>
    {:else}
      {#if r.meses.length > 1}
        <Panel titulo="Ganado por mes" ancho={4}>
          <Barras titulo="Ganado por mes" categorias={r.meses.map((x) => nombreMes(x.mes))} series={[{ nombre: 'Ganado', valores: r.meses.map((x) => Number(x.monto)) }]} formato={plata} />
        </Panel>
      {/if}
      <Panel titulo="Por persona" detalle="Ganado, y cuántas de las cerradas ganó">
        <Ranking titulo="Ganado por persona" formato={plata} filas={r.personas.map((g) => ({ nombre: `${g.nombre} · ${porcentaje(g.ganadas, g.ganadas + g.perdidas)} %`, valor: Number(g.monto) }))} />
      </Panel>
      <Panel titulo="Cómo llegaron los clientes" detalle="Ganado según el origen">
        <Ranking titulo="Ganado por origen" formato={plata} filas={r.origenes.filter((g) => g.ganadas).map((g) => ({ nombre: `${g.nombre} (${g.ganadas})`, valor: Number(g.monto) }))} />
      </Panel>
      {#if r.motivos.length}
        <Panel titulo="Por qué se perdieron" detalle="{plata(Number(r.monto_perdido))} en {r.perdidas} {r.perdidas === 1 ? 'venta' : 'ventas'}">
          <Dona titulo="Motivos de las ventas perdidas" centro="Perdidas" partes={r.motivos.map((g) => ({ nombre: g.nombre, valor: g.perdidas }))} />
        </Panel>
      {/if}
    {/if}
    {#if r.respondidas}
      <Panel titulo="Primera respuesta" detalle="Clientes que escribieron y esperaban respuesta"><p>La mitad esperó <strong>{r.minutos_respuesta < 1 ? 'menos de 1 min' : `${lapso(r.minutos_respuesta)} o menos`}</strong>. Son {r.respondidas} {r.respondidas === 1 ? 'venta' : 'ventas'} del periodo.</p></Panel>
    {/if}
    {#if r.casos_resueltos}
      <Panel titulo="Atención"><p>Resolver un caso toma en promedio <strong>{horas(r.horas_resolucion)}</strong>.</p></Panel>
    {/if}
  </Tablero>
{/if}

<style>
  .rango { display: grid; grid-template-columns: repeat(2, minmax(0, 14rem)); gap: var(--e3); margin-bottom: var(--e4); }
  p { margin: 0; color: var(--texto-suave); }
  strong { color: var(--texto); }
</style>
