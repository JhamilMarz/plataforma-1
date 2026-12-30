<script lang="ts">
  import { Icono } from '@plataforma/ui'
  import { biblioteca } from './biblioteca.svelte.ts'
  import type { Cancion } from './tipos.gen.ts'
  let { c }: { c: Cancion } = $props()
</script>

<button type="button" class={{ si: c.favorita }} aria-pressed={!!c.favorita} aria-label="Me gusta «{c.titulo}»" title={c.favorita ? 'Quitar de Tus me gusta' : 'Agregar a Tus me gusta'} onclick={() => biblioteca.gusta(c)}>
  <Icono nombre="corazon" lleno={!!c.favorita} />
</button>

<style>
  button { display: grid; place-items: center; flex: none; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: 50%; background: none; color: var(--texto-suave); cursor: pointer; }
  button:hover { color: var(--texto); }
  .si, .si:hover { color: var(--acento); }
</style>
