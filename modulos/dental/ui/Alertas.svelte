<!-- Lo que hay que saber antes de atender: alergias, medicamentos, condiciones. -->
<script lang="ts">
  import type { Antecedentes } from './tipos.gen.ts'
  let { a, alEditar }: { a: Antecedentes; alEditar?: () => void } = $props()
</script>

<div class={{ falta: !a.revisado }}>
  {#if !a.revisado}<span>Faltan los antecedentes médicos.</span>
  {:else}
    {#if a.alergias}<strong>Alergias: {a.alergias}</strong>{:else}<span>Sin alergias conocidas</span>{/if}
    {#each a.condiciones as c (c)}<b>{c}</b>{/each}
    {#if a.medicamentos}<span>Toma: {a.medicamentos}</span>{/if}
    {#if a.observaciones}<span>{a.observaciones}</span>{/if}
  {/if}
  {#if alEditar}<button type="button" onclick={alEditar}>{a.revisado ? 'Modificar' : 'Completar'}</button>{/if}
</div>

<style>
  div { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e4); margin-bottom: var(--e4); padding: var(--e2) var(--e3); border: 1px solid var(--borde); border-left: 4px solid var(--peligro); border-radius: var(--radio); }
  .falta { border-left-color: var(--alerta); }
  strong { color: var(--peligro); }
  b { padding: 0 var(--e2); border: 1px solid var(--alerta); border-radius: 1rem; color: var(--alerta); font-size: 0.875rem; font-weight: 550; }
  span { color: var(--texto-suave); overflow-wrap: anywhere; }
  button { min-height: 1.75rem; margin-left: auto; padding: 0; border: 0; background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
</style>
