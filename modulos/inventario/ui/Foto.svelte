<!-- Foto de un producto, o su inicial. -->
<script lang="ts">
  import type { ContextoModulo } from '@plataforma/ui'
  let { m, imagen, nombre, medida = 36 }: { m: ContextoModulo; imagen?: string; nombre: string; medida?: number } = $props()
</script>

<span class="foto" data-avatar style:width="{medida}px" style:height="{medida}px">
  {#if imagen}<img src={m.api.url(`/imagenes/${imagen}`)} alt="" loading="lazy" decoding="async" />{:else}{[...nombre][0]?.toUpperCase()}{/if}
</span>

<style>
  .foto { display: inline-grid; place-items: center; flex: none; overflow: hidden; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--tenue); color: var(--texto-suave); font-weight: 550; vertical-align: middle; }
  img { width: 100%; height: 100%; object-fit: cover; }
</style>
