<!-- Barras horizontales para ordenar nombres largos: productos más vendidos. -->
<script lang="ts">
  import { entero, type Formato } from './escala.ts'
  let { titulo, filas, formato = entero }: { titulo: string; /** En el orden en que se muestran. */ filas: { nombre: string; valor: number; href?: string }[]; formato?: Formato } = $props()
  const maximo = $derived(Math.max(...filas.map((f) => f.valor), 0))
</script>

<ol aria-label={titulo}>
  {#each filas as f (f.nombre)}
    <li>
      {#if f.href}<a href={f.href}>{f.nombre}</a>{:else}<span>{f.nombre}</span>{/if}
      <b>{formato(f.valor)}</b>
      <i style:width="{maximo ? Math.max(0, (f.valor / maximo) * 100) : 0}%"></i>
    </li>
  {/each}
</ol>

<style>
  ol { display: grid; gap: var(--e3); margin: 0; padding: 0; list-style: none; }
  li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--e1) var(--e3); }
  span, a { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  b { font-weight: 600; font-variant-numeric: tabular-nums; }
  i { grid-column: 1 / -1; min-width: 2px; height: 0.5rem; border-radius: 0 4px 4px 0; background: var(--serie-1); }
</style>
