<script lang="ts">
  import { Aviso, Cabecera, Cargando, comoError, type ContextoModulo } from '@plataforma/ui'
  import Movimientos from './Movimientos.svelte'
  import TotalesCaja from './TotalesCaja.svelte'
  import { pedirBase } from './comun.ts'
  import type { Base, MiCaja } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  let base = $state.raw<Base>()
  let r = $state.raw<MiCaja>()
  let error = $state('')
  // svelte-ignore state_referenced_locally
  Promise.all([pedirBase(m), m.api.get<MiCaja>(`/cajas/${m.params.id}`)]).then(([b, x]) => { [base, r] = [b, x] }, (e) => (error = comoError(e).message))
  const f = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' })
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if base && r?.caja}
  <Cabecera titulo="Caja de {r.caja.responsable}" />
  <p>{f.format(new Date(r.caja.abierta_en))} – {r.caja.cerrada_en ? f.format(new Date(r.caja.cerrada_en)) : 'sigue abierta'}{#if r.caja.nota}. {r.caja.nota}{/if}</p>
  <TotalesCaja caja={r.caja} moneda={base.ajustes.moneda} />
  <Movimientos {m} items={r.movimientos} moneda={base.ajustes.moneda} />
{:else if !error}<Cargando />{/if}

<style>p { margin: 0 0 var(--e4); color: var(--texto-suave); }</style>
