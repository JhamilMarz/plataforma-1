<script lang="ts">
  import type { Snippet } from 'svelte'
  import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements'

  type Comun = { tono?: 'principal' | 'secundario' | 'peligro'; children: Snippet }
  type Props = Comun & (({ href: string } & HTMLAnchorAttributes) | ({ href?: undefined } & HTMLButtonAttributes))
  let { tono = 'secundario', children, ...resto }: Props = $props()
</script>

{#if resto.href !== undefined}
  <a class={tono} {...resto as HTMLAnchorAttributes}>{@render children()}</a>
{:else}
  <button type="button" class={tono} {...resto as HTMLButtonAttributes}>{@render children()}</button>
{/if}

<style>
  a, button {
    display: inline-flex; align-items: center; justify-content: center;
    min-height: var(--control); padding: 0 var(--e4);
    border: 1px solid var(--borde-control); border-radius: var(--radio);
    background: var(--superficie); color: var(--texto);
    font-weight: 550; text-decoration: none; white-space: nowrap; cursor: pointer;
  }
  .secundario:hover { border-color: var(--acento); color: var(--acento); }
  .principal { background: var(--acento); border-color: var(--acento); color: var(--sobre-acento); }
  .principal:hover { background: var(--acento-fuerte); border-color: var(--acento-fuerte); }
  .peligro { background: var(--peligro); border-color: var(--peligro); color: var(--sobre-peligro); }
  button:disabled { opacity: 0.55; cursor: default; }
</style>
