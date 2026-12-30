<!-- Las horas de un día para una cita: las libres se tocan y las ocupadas se ven. -->
<script lang="ts">
  import { comoError, type ContextoModulo } from '@plataforma/ui'
  import type { Base } from './base.ts'
  import { deHora, hora, minutoEn, turnos } from './comun.ts'
  import type { Cita } from './tipos.gen.ts'
  let { m, base, especialista, fecha, minutos, cita, proponer = false, valor = $bindable() }: {
    m: ContextoModulo
    base: Base
    especialista: string
    fecha: string
    minutos: number
    /** La que se está cambiando: su propia hora no la ocupa. */
    cita?: string
    /** Pone la primera libre mientras la persona no elija otra. */
    proponer?: boolean
    valor: string
  } = $props()

  let citas = $state.raw<{ fecha: string; lista: Cita[] }>()
  let error = $state('')
  let puesta = ''
  $effect(() => {
    const f = fecha
    if (!f) return
    let vigente = true
    m.api.get<Cita[]>('/citas', { desde: f, hasta: f }).then((lista) => { if (vigente) [citas, error] = [{ fecha: f, lista }, ''] }, (e) => { if (vigente) error = comoError(e).message })
    return () => { vigente = false }
  })
  const lista = $derived(citas?.fecha !== fecha ? [] : turnos(citas.lista, {
    especialista, minutos, abre: base.ajustes.abre, cierra: base.ajustes.cierra, sillones: base.ajustes.sillones, cita, desde: fecha === base.hoy ? minutoEn(m.empresa.zona) : fecha < base.hoy ? 1440 : 0,
  }))
  const POR_QUE = { libre: 'Libre', especialista: 'Ocupada', sillones: 'Sin sillón libre', paso: 'Ya pasó' }
  // Al cambiar de día, especialista o duración busca otra, salvo que la persona haya elegido.
  $effect(() => {
    if (!proponer || lista.length === 0 || (puesta && valor !== puesta)) return
    const actual = lista.find((t) => t.inicio === deHora(valor))
    const libre = actual?.estado === 'libre' ? actual : lista.find((t) => t.estado === 'libre')
    if (libre) valor = puesta = hora(libre.inicio)
  })
</script>

{#if error}<p role="alert">{error}</p>
{:else if lista.length > 0}
  <div role="group" aria-label="Horas del día">
    {#each lista as t (t.inicio)}
      {#if t.estado !== 'paso'}
        <button type="button" disabled={t.estado !== 'libre'} aria-pressed={valor === hora(t.inicio)} title={POR_QUE[t.estado]} onclick={() => (valor = hora(t.inicio))}>{hora(t.inicio)}</button>
      {/if}
    {/each}
  </div>
  {#if !lista.some((t) => t.estado === 'libre')}<p>No queda ninguna hora libre ese día para esa duración.</p>{/if}
{/if}

<style>
  div { display: grid; grid-template-columns: repeat(auto-fill, minmax(4.25rem, 1fr)); gap: var(--e1); max-height: 10rem; overflow-y: auto; }
  button { min-height: 2.25rem; padding: 0; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); font-variant-numeric: tabular-nums; cursor: pointer; }
  button:hover:enabled { border-color: var(--acento); }
  button[aria-pressed='true'] { border-color: var(--acento); background: var(--acento); color: var(--sobre-acento); font-weight: 600; }
  button:disabled { border-color: transparent; background: var(--tenue); color: var(--texto-suave); text-decoration: line-through; cursor: default; }
  p { margin: 0; color: var(--texto-suave); }
</style>
