<!-- Tabla de movimientos de dinero, para la caja y las finanzas. -->
<script lang="ts">
  import { Estado, Tabla, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { METODOS, TIPOS, dinero, entra, texto } from './comun.ts'
  import type { Movimiento } from './tipos.gen.ts'
  let { m, items, moneda }: { m: ContextoModulo; items: Movimiento[]; moneda: string } = $props()
</script>

<Tabla acciones={false} columnas={['Detalle', 'Recibo', 'Fecha', 'Tipo', 'Forma de pago', { texto: 'Monto', numero: true }]}>
  {#each items as x (x.id)}
    <tr>
      <td>{#if x.paciente_id || m.puede('dental.finanzas')}<a href={m.enlace(`/caja/recibos/${x.id}`)}>{x.paciente || x.concepto}</a>{:else}{x.concepto}{/if}</td>
      <td>N.º {x.numero}</td><td>{escribirFecha(x.fecha)}</td>
      <td>{#if x.anulado_en}<Estado tipo="inactivo">Anulado</Estado>{:else}{TIPOS[x.tipo]}{x.categoria ? `: ${x.categoria}` : ''}{/if}</td>
      <td>{texto(METODOS, x.metodo)}</td>
      <td class={['numero fin', { anulado: x.anulado_en }]}>{entra(x.tipo) ? '' : '−'}{dinero(x.monto, moneda)}</td>
    </tr>
  {/each}
</Tabla>

<style>.anulado { text-decoration: line-through; }</style>
