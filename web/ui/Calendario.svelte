<!-- Un mes para elegir un día. Para un campo de formulario, usa Fecha. -->
<script lang="ts">
  import { tick, untrack } from 'svelte'
  import Icono from './Icono.svelte'
  import { DIAS, MESES, escribirFecha, hoy, semanas, sumarDias, sumarMeses } from './fechas.ts'

  let { valor, min = '', max = '', alElegir }: { valor: string; min?: string; max?: string; alElegir: (fecha: string) => void } = $props()

  let foco = $state(untrack(() => valor) || hoy())
  let tabla: HTMLTableElement
  const anio = $derived(Number(foco.slice(0, 4)))
  const desde = $derived(min ? Number(min.slice(0, 4)) : anio - 100)
  const hasta = $derived(max ? Number(max.slice(0, 4)) : anio + 20)
  const permitido = (d: string) => (!min || d >= min) && (!max || d <= max)

  async function tecla(e: KeyboardEvent) {
    const saltos: Record<string, () => string> = {
      ArrowLeft: () => sumarDias(foco, -1), ArrowRight: () => sumarDias(foco, 1), ArrowUp: () => sumarDias(foco, -7), ArrowDown: () => sumarDias(foco, 7),
      PageUp: () => sumarMeses(foco, -1), PageDown: () => sumarMeses(foco, 1),
    }
    const salto = saltos[e.key]
    if (!salto) return
    e.preventDefault()
    foco = salto()
    await tick()
    tabla.querySelector<HTMLElement>('[tabindex="0"]')?.focus()
  }
  const irA = (a: number, m: number) => (foco = sumarMeses(foco, (a - anio) * 12 + m - Number(foco.slice(5, 7))))
</script>

<div class="calendario">
  <header>
    <button type="button" aria-label="Mes anterior" onclick={() => (foco = sumarMeses(foco, -1))}><Icono nombre="izquierda" /></button>
    <select aria-label="Mes" value={Number(foco.slice(5, 7))} onchange={(e) => irA(anio, Number(e.currentTarget.value))}>
      {#each MESES as m, i (m)}<option value={i + 1}>{m}</option>{/each}
    </select>
    <select aria-label="Año" value={anio} onchange={(e) => irA(Number(e.currentTarget.value), Number(foco.slice(5, 7)))}>
      {#each { length: Math.max(1, hasta - desde + 1) }, i (i)}<option value={hasta - i}>{hasta - i}</option>{/each}
    </select>
    <button type="button" aria-label="Mes siguiente" onclick={() => (foco = sumarMeses(foco, 1))}><Icono nombre="derecha" /></button>
  </header>
  <table bind:this={tabla} aria-label={escribirFecha(foco, 'mes')}>
    <thead><tr>{#each DIAS as d (d)}<th scope="col">{d}</th>{/each}</tr></thead>
    <tbody>
      {#each semanas(foco) as semana (semana[0])}
        <tr>
          {#each semana as d (d)}
            <td>
              <button type="button" class={{ dia: true, fuera: d.slice(0, 7) !== foco.slice(0, 7), hoy: d === hoy() }} aria-pressed={d === valor} aria-label={escribirFecha(d, 'larga')}
                tabindex={d === foco ? 0 : -1} disabled={!permitido(d)} onkeydown={tecla} onclick={() => { foco = d; alElegir(d) }}>{Number(d.slice(8))}</button>
            </td>
          {/each}
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<style>
  .calendario { width: 18.5rem; }
  header { display: flex; align-items: center; gap: var(--e1); margin-bottom: var(--e2); }
  header button { display: grid; place-items: center; flex: none; width: 2.25rem; height: 2.25rem; border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  header button:hover, .dia:hover:enabled { background: var(--borde); }
  select { flex: 1; min-width: 0; height: 2.25rem; padding: 0 var(--e1); border: 1px solid transparent; border-radius: var(--radio); background: var(--superficie); font-weight: 600; }
  select:hover { border-color: var(--borde); }
  table { width: 100%; border-collapse: collapse; table-layout: fixed; }
  th { padding: var(--e1) 0; color: var(--texto-suave); font-size: 0.8125rem; font-weight: 500; }
  td { padding: 1px; }
  .dia { width: 100%; height: 2.375rem; padding: 0; border: 1px solid transparent; border-radius: var(--radio); background: none; font-variant-numeric: tabular-nums; cursor: pointer; }
  .fuera { color: var(--texto-suave); }
  .hoy { border-color: var(--acento); }
  .dia[aria-pressed='true'] { background: var(--acento); color: var(--sobre-acento); font-weight: 600; }
  .dia:disabled { opacity: 0.4; cursor: default; }
</style>
