<!-- De quién se mira el trabajo. Solo aparece para quien dirige el equipo. -->
<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  import { mirada, usarBase } from './base.svelte.ts'
  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
</script>

{#if m.puede('crm.equipo') && base.equipo.length > 1}
  <select aria-label="De quién" bind:value={mirada.quien}>
    <option value="">Todo el equipo</option>
    {#each base.equipo as p (p.id)}<option value={p.id}>{p.id === m.usuario.id ? 'Solo lo mío' : p.nombre}</option>{/each}
  </select>
{/if}

<style>
  select { max-width: 12rem; min-height: var(--control); padding: 0 var(--e2); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); }
</style>
