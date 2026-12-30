<script lang="ts">
  import { Aviso, Barras, Cabecera, Cargando, Dona, Indicador, Panel, Pestanas, Ranking, Tabla, Tablero, comoError, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Balance from './Balance.svelte'
  import Ocupacion from './Ocupacion.svelte'
  import Periodo from './Periodo.svelte'
  import { METODOS, dinero, texto } from './comun.ts'
  import type { Monto, Reporte } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let r = $state.raw<Reporte>()
  let error = $state('')
  let que = $state('resumen')
  let desde = $state('')
  let hasta = $state('')
  let pedido = 0
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (base = b), (e) => (error = comoError(e).message))
  $effect(() => {
    if (!desde || !hasta) return
    const este = ++pedido
    m.api.get<Reporte>('/reportes', { desde, hasta }).then((x) => { if (este === pedido) [r, error] = [x, ''] }, (e) => { if (este === pedido) error = comoError(e).message })
  })
  const moneda = $derived(base?.moneda ?? '')
  const bs = (n: number) => dinero(n, moneda)
  const parte = (a: number, b: number) => (b ? `${Math.round((a / b) * 100)} %` : '–')
</script>

<Cabecera titulo="Reportes" />
<Pestanas etiqueta="Qué ver" bind:valor={que} opciones={[{ id: 'resumen', texto: 'Resumen' }, { id: 'balance', texto: 'Balance del año' }]} />
{#if que === 'balance' && base}<Balance {m} {moneda} hoy={base.hoy} />{:else}
{#if base}<Periodo hoy={base.hoy} bind:desde bind:hasta />{/if}
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !r}
  {#if !error}<Cargando />{/if}
{:else}
  <Tablero>
    <Indicador etiqueta="Ingresos" valor={dinero(r.ingresos, moneda)} />
    <Indicador etiqueta="Gastos" valor={dinero(r.gastos, moneda)} />
    <Indicador etiqueta="Resultado" valor={dinero(r.resultado, moneda)} />
    <Indicador etiqueta="Trabajo realizado" valor={dinero(r.produccion, moneda)} />
    <Indicador etiqueta="Citas atendidas" valor="{r.atendidas} de {r.citas}" />
    <Indicador etiqueta="No asistieron" valor="{r.faltas} ({parte(r.faltas, r.atendidas + r.faltas)})" />
    <Indicador etiqueta="Pacientes nuevos" valor={String(r.nuevos)} />
    <Indicador etiqueta="Presupuesto aceptado" valor={parte(Number(r.aceptado), Number(r.presupuestado))} />

    <Panel titulo="Por especialista" detalle="La comisión se calcula sobre lo realizado" ancho={4}>
      <Tabla acciones={false} columnas={['Especialista', { texto: 'Citas', numero: true }, { texto: 'Tratamientos', numero: true }, { texto: 'Realizado', numero: true }, { texto: 'Comisión', numero: true }]}>
        {#each r.especialistas as e (e.id)}
          <tr><td>{e.nombre}</td><td class="numero" data-unidad="citas">{e.citas}</td><td class="numero" data-unidad="tratamientos">{e.realizados}</td><td class="numero fin">{dinero(e.produccion, moneda)}</td><td class="numero">{Number(e.comision)} %: {dinero(e.pago, moneda)}</td></tr>
        {/each}
      </Tabla>
    </Panel>
    {#if r.dias.length > 1}
      <Panel titulo="Ingresos y gastos por día" ancho={4}>
        <Barras titulo="Ingresos y gastos por día" categorias={r.dias.map((x) => String(Number(x.fecha.slice(8))))} series={[{ nombre: 'Ingresos', valores: r.dias.map((x) => Number(x.ingresos)) }, { nombre: 'Gastos', valores: r.dias.map((x) => Number(x.gastos)) }]} formato={bs} />
      </Panel>
    {/if}
    <Panel titulo="Ocupación de la agenda" detalle="{r.ocupacion.porcentaje} % del horario, con {r.ocupacion.lugares} {base?.ajustes.sillones ? (r.ocupacion.lugares === 1 ? 'sillón' : 'sillones') : r.ocupacion.lugares === 1 ? 'especialista' : 'especialistas'}">
      {#if r.ocupacion.horas.length > 0}<Ocupacion o={r.ocupacion} />{:else}<p>Sin citas en este periodo.</p>{/if}
    </Panel>
    <Panel titulo="Respuesta a los presupuestos" detalle="Creados en este periodo">
      {#if r.respuestas.aceptados + r.respuestas.rechazados + r.respuestas.esperan + r.respuestas.vencidos > 0}
        <Ranking titulo="Respuesta a los presupuestos" filas={[{ nombre: 'Aceptados', valor: r.respuestas.aceptados }, { nombre: 'Esperan respuesta', valor: r.respuestas.esperan }, { nombre: 'Vencidos sin respuesta', valor: r.respuestas.vencidos }, { nombre: 'Rechazados', valor: r.respuestas.rechazados }]} />
      {:else}<p>Sin presupuestos en este periodo.</p>{/if}
      {#if r.rechazos.length > 0}<h3>Por qué no aceptaron</h3>{@render motivos(r.rechazos)}{/if}
      {#if r.cancelaciones.length > 0}<h3>Por qué se cancelaron citas</h3>{@render motivos(r.cancelaciones)}{/if}
    </Panel>
    <Panel titulo="Ingresos y gastos por mes" detalle="Seis meses, hasta el final del periodo">
      <Barras titulo="Ingresos y gastos por mes" categorias={r.meses.mes.map((x) => escribirFecha(`${x}-01`).split(' ')[1] ?? x)} series={[{ nombre: 'Ingresos', valores: r.meses.ingresos.map(Number) }, { nombre: 'Gastos', valores: r.meses.gastos.map(Number) }]} formato={bs} />
    </Panel>
    <Panel titulo="Tratamientos con más ingreso">
      {#if r.tratamientos.length > 0}<Ranking titulo="Tratamientos con más ingreso" filas={r.tratamientos.map((t) => ({ nombre: `${t.nombre} (${t.cantidad})`, valor: Number(t.monto) }))} formato={bs} />{:else}<p>Nada realizado en este periodo.</p>{/if}
    </Panel>
    <Panel titulo="Formas de pago">
      {#if r.metodos.some((x) => Number(x.monto) > 0)}<Dona titulo="Formas de pago" partes={r.metodos.filter((x) => Number(x.monto) > 0).map((x) => ({ nombre: texto(METODOS, x.nombre), valor: Number(x.monto) }))} formato={bs} />{:else}<p>Sin ingresos en este periodo.</p>{/if}
    </Panel>
    <Panel titulo="Gastos por categoría">
      {#if r.categorias.length > 0}<Ranking titulo="Gastos por categoría" filas={r.categorias.map((x) => ({ nombre: x.nombre, valor: Number(x.monto) }))} formato={bs} />{:else}<p>Sin gastos en este periodo.</p>{/if}
    </Panel>
  </Tablero>
{/if}
{/if}

{#snippet motivos(lista: Monto[])}<ul>{#each lista as x (x.nombre)}<li>{x.nombre}<b>{x.cantidad}</b></li>{/each}</ul>{/snippet}

<style>
  p { margin: 0; color: var(--texto-suave); }
  h3 { margin: var(--e4) 0 var(--e1); font-size: 0.875rem; font-weight: 600; }
  ul { margin: 0; padding: 0; list-style: none; }
  li { display: flex; justify-content: space-between; padding: var(--e1) 0; border-top: 1px solid var(--borde); }
</style>
