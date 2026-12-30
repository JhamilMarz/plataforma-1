<!-- Lo que debe un paciente, o el adelanto que tiene. -->
<script lang="ts">
  import { centavos, dinero } from './comun.ts'
  let { saldo, moneda }: { saldo: string; moneda: string } = $props()
  const c = $derived(centavos(saldo))
</script>

{#if c > 0}<span class="debe">Debe {dinero(saldo, moneda)}</span>{:else if c < 0}<span class="favor">A favor {dinero(-c / 100, moneda)}</span>{:else}<span>Al día</span>{/if}

<style>
  span { color: var(--texto-suave); white-space: nowrap; }
  .debe { color: var(--peligro); font-weight: 550; }
  .favor { color: var(--bien); }
</style>
