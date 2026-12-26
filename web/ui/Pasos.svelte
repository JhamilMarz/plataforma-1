<!-- Dónde va la persona en un proceso de varios pasos. -->
<script lang="ts">
  import Icono from './Icono.svelte'
  let { pasos, actual }: { pasos: string[]; /** Desde 0. */ actual: number } = $props()
</script>

<ol>
  {#each pasos as p, i (p)}
    <li class={{ hecho: i < actual }} aria-current={i === actual ? 'step' : undefined}>
      <b>{#if i < actual}<Icono nombre="listo" medida={16} />{:else}{i + 1}{/if}</b><span>{p}</span>
    </li>
  {/each}
</ol>

<style>
  ol { display: flex; gap: var(--e2); margin: 0 0 var(--e5); padding: 0; list-style: none; }
  li { display: flex; align-items: center; gap: var(--e2); min-width: 0; color: var(--texto-suave); }
  li:not(:last-child) { flex: 1; }
  li:not(:last-child)::after { content: ''; flex: 1; min-width: var(--e3); height: 1px; background: var(--borde-control); }
  b { display: grid; place-items: center; flex: none; width: 1.75rem; height: 1.75rem; border: 1px solid var(--borde-control); border-radius: 50%; font-size: 0.875rem; }
  .hecho b { border-color: var(--acento); color: var(--acento); }
  [aria-current] { color: var(--texto); font-weight: 600; }
  [aria-current] b { border-color: var(--acento); background: var(--acento); color: var(--sobre-acento); }
  @media (max-width: 599px) { li:not([aria-current]) span { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; } }
</style>
