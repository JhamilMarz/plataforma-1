<script lang="ts">
  import { dinero } from './comun.ts'
  import type { Caja } from './tipos.gen.ts'
  let { caja, moneda }: { caja: Caja; moneda: string } = $props()
  const falta = $derived(Number(caja.diferencia || 0))
</script>

<dl>
  <div><dt>Empezó con</dt><dd>{dinero(caja.inicial, moneda)}</dd></div>
  <div><dt>Entró en efectivo</dt><dd>{dinero(caja.entradas, moneda)}</dd></div>
  <div><dt>Salió en efectivo</dt><dd>{dinero(caja.salidas, moneda)}</dd></div>
  <div class="fuerte"><dt>{caja.cerrada_en ? 'Debía haber' : 'Debe haber en efectivo'}</dt><dd>{dinero(caja.esperado, moneda)}</dd></div>
  <div><dt>QR, transferencia y tarjeta</dt><dd>{dinero(caja.otros, moneda)}</dd></div>
  {#if caja.cerrada_en}<div><dt>Contado</dt><dd>{dinero(caja.contado, moneda)}</dd></div><div class={{ mal: falta !== 0 }}><dt>{falta < 0 ? 'Faltó' : falta > 0 ? 'Sobró' : 'Diferencia'}</dt><dd>{dinero(Math.abs(falta), moneda)}</dd></div>
    <div><dt>Se retiró</dt><dd>{dinero(caja.retiro, moneda)}</dd></div><div><dt>Quedó para el siguiente turno</dt><dd>{dinero(caja.queda, moneda)}</dd></div>{/if}
</dl>

<style>
  dl { display: grid; grid-template-columns: repeat(auto-fit, minmax(9rem, 1fr)); gap: var(--e3); margin: 0 0 var(--e5); }
  div { padding: var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); }
  .fuerte { border-color: var(--acento); }
  .mal dd { color: var(--peligro); }
  dt { color: var(--texto-suave); font-size: 0.8125rem; }
  dd { margin: 0; font-size: 1.1875rem; font-weight: 550; font-variant-numeric: tabular-nums; }
</style>
