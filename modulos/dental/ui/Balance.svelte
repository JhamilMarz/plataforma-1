<!-- El dinero de un año, mes por mes: de dónde vino, en qué se fue y cuánto queda. -->
<script lang="ts">
  import { Aviso, Boton, Cargando, comoError, type ContextoModulo } from '@plataforma/ui'
  import { centavos, deCentavos, dinero } from './comun.ts'
  import { descargar, paraExcel } from './csv.ts'
  import type { Balance } from './tipos.gen.ts'
  let { m, moneda, hoy }: { m: ContextoModulo; moneda: string; hoy: string } = $props()

  // svelte-ignore state_referenced_locally
  let anio = $state(Number(hoy.slice(0, 4)))
  let b = $state.raw<Balance>()
  let error = $state('')
  $effect(() => {
    const a = anio
    m.api.get<Balance>('/reportes/balance', { anio: a }).then((x) => { if (a === anio) [b, error] = [x, ''] }, (e) => (error = comoError(e).message))
  })
  const MESES = ['Ene', 'Feb', 'Mar', 'Abr', 'May', 'Jun', 'Jul', 'Ago', 'Sep', 'Oct', 'Nov', 'Dic']
  const actual = $derived(Number(hoy.slice(0, 4)))
  const cuantos = $derived(anio === actual ? Number(hoy.slice(5, 7)) : 12)
  const sumar = (a: number[], c: number[]) => a.map((x, i) => x + c[i]!)
  const t = $derived.by(() => {
    const vacio = () => Array<number>(cuantos).fill(0)
    const grupos: Record<string, number[]> = {}
    for (const f of b?.filas ?? []) {
      if (f.mes > cuantos) continue
      const signo = f.tipo === 'devolucion' ? -1 : 1
      ;(grupos[`${f.tipo}|${f.categoria}`] ??= vacio())[f.mes - 1]! += signo * centavos(f.monto)
    }
    const NOMBRES: Record<string, string> = { pago: 'Pagos de pacientes', devolucion: 'Devoluciones', ingreso: 'Otros ingresos' }
    const entra = ['pago', 'devolucion', 'ingreso'].filter((k) => grupos[`${k}|`]).map((k) => ({ nombre: NOMBRES[k]!, valores: grupos[`${k}|`]! }))
    const sale = Object.keys(grupos).filter((k) => k.startsWith('gasto|')).sort().map((k) => ({ nombre: k.slice(6), valores: grupos[k]! }))
    const ingresos = entra.reduce((s, f) => sumar(s, f.valores), vacio())
    const gastos = sale.reduce((s, f) => sumar(s, f.valores), vacio())
    const resultado = ingresos.map((x, i) => x - gastos[i]!)
    let saldo = centavos(b?.inicial ?? '0')
    return { entra, sale, ingresos, gastos, resultado, saldo: resultado.map((x) => (saldo += x)) }
  })
  const total = (v: number[]) => v.reduce((s, x) => s + x, 0)
  const corto = new Intl.NumberFormat('es', { maximumFractionDigits: 0, useGrouping: 'always' })
  const ver = (n: number) => (n ? corto.format(n / 100) : '–')
  function bajar() {
    const fila = (nombre: string, v: number[], suma = true) => [nombre, ...v.map((x) => paraExcel(deCentavos(x))), suma ? paraExcel(deCentavos(total(v))) : '']
    descargar(`balance-${anio}.csv`, [['', ...MESES.slice(0, cuantos), 'Total'], ...t.entra.map((f) => fila(f.nombre, f.valores)), fila('Ingresos', t.ingresos), ...t.sale.map((f) => fila(f.nombre, f.valores)), fila('Gastos', t.gastos), fila('Resultado', t.resultado), fila('Saldo acumulado', t.saldo, false)])
  }
</script>

{#snippet fila(nombre: string, v: number[], clase = '')}
  <tr class={clase}><th scope="row">{nombre}</th>{#each v as x, i (i)}<td class={{ menos: x < 0 }}>{ver(x)}</td>{/each}<td class={{ menos: total(v) < 0 }}>{ver(total(v))}</td></tr>
{/snippet}

<div class="barra">
  <Boton onclick={() => anio--}>{anio - 1}</Boton><strong>{anio}</strong>{#if anio < actual}<Boton onclick={() => anio++}>{anio + 1}</Boton>{/if}
  <span><Boton onclick={bajar} disabled={!b}>Descargar para Excel</Boton></span>
</div>
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !b}
  {#if !error}<Cargando />{/if}
{:else}
  <p>Montos en {moneda}, sin centavos. Al empezar {anio} había {dinero(b.inicial, moneda)}, según lo registrado aquí.</p>
  <div class="marco">
    <table>
      <thead><tr><th scope="col">Concepto</th>{#each MESES.slice(0, cuantos) as x (x)}<th scope="col">{x}</th>{/each}<th scope="col">Total</th></tr></thead>
      <tbody>
        {#each t.entra as f (f.nombre)}{@render fila(f.nombre, f.valores)}{/each}
        {@render fila('Ingresos', t.ingresos, 'suma')}
        {#each t.sale as f (f.nombre)}{@render fila(f.nombre, f.valores)}{/each}
        {@render fila('Gastos', t.gastos, 'suma')}
        {@render fila('Resultado', t.resultado, 'suma fuerte')}
        <tr class="suma"><th scope="row">Saldo acumulado</th>{#each t.saldo as x, i (i)}<td class={{ menos: x < 0 }}>{ver(x)}</td>{/each}<td></td></tr>
      </tbody>
    </table>
  </div>
{/if}

<style>
  .barra { display: flex; align-items: center; gap: var(--e3); margin-bottom: var(--e3); }
  .barra strong { font-size: 1.125rem; }
  .barra span { margin-left: auto; }
  p { margin: 0 0 var(--e3); color: var(--texto-suave); }
  .marco { overflow-x: auto; margin-inline: calc(-1 * var(--margen, 0px)); border-block: 1px solid var(--borde); }
  table { width: 100%; border-collapse: collapse; font-variant-numeric: tabular-nums; }
  th, td { padding: var(--e2) var(--e3); border-top: 1px solid var(--borde); text-align: right; white-space: nowrap; }
  thead th { border: 0; background: var(--tenue); color: var(--texto-suave); font-size: 0.8125rem; }
  th:first-child { position: sticky; left: 0; background: var(--fondo); font-weight: 450; text-align: left; }
  thead th:first-child { background: var(--tenue); }
  .suma :is(th, td) { background: var(--tenue); font-weight: 600; }
  .fuerte :is(th, td) { border-top: 2px solid var(--borde-control); }
  td.menos { color: var(--peligro); }
</style>
