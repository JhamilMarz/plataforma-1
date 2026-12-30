<!-- Detalle de un turno de caja, abierto o cerrado. -->
<script lang="ts">
  import { Detalle, Indicador, Panel, Tablero, type ContextoModulo } from '@plataforma/ui'
  import { dinero } from './numeros.ts'
  import { cuando, medio } from './textos.ts'
  import type { FichaTurno } from './tipos.gen.ts'
  let { m, f }: { m: ContextoModulo; f: FichaTurno } = $props()
  const t = $derived(f.turno)
  const plata = (v: string) => dinero(m.empresa, v)
  const diferencia = $derived(Number(t.diferencia ?? 0))
</script>

<Tablero>
  <Indicador etiqueta="Con lo que empezó" valor={plata(t.inicial)} />
  {#if t.esperado != null}<Indicador etiqueta="Efectivo que {t.cerrado_en ? 'debía' : 'debe'} haber" valor={plata(t.esperado)} />{/if}
  {#if t.contado != null}
    <Indicador etiqueta="Efectivo contado" valor={plata(t.contado)} />
    <Indicador etiqueta={diferencia < 0 ? 'Faltó' : diferencia > 0 ? 'Sobró' : 'Diferencia'} valor={diferencia ? plata(String(Math.abs(diferencia))) : 'Cuadró'} />
  {/if}
  <Panel titulo="Cobros y pagos">
    {#if f.medios.length > 0}<Detalle datos={f.medios.map((x) => ({ nombre: medio(x.nombre), valor: plata(x.importe) }))} />{:else}Nada todavía.{/if}
    {#if t.esperado == null}<p>El efectivo se muestra al cerrar, después de contarlo.</p>{/if}
  </Panel>
  <Panel titulo="Gastos, retiros e ingresos">
    {#if f.movimientos.length > 0}<Detalle datos={f.movimientos.map((x) => ({ nombre: `${x.motivo} (${cuando(x.creado_en)})`, valor: plata(x.importe) }))} />{:else}Nada todavía.{/if}
  </Panel>
</Tablero>
{#if t.nota}<p>Nota: {t.nota}</p>{/if}

<style>p { margin: var(--e3) 0 0; color: var(--texto-suave); }</style>
