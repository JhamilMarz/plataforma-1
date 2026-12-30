<!-- La portada, o un dibujo con el color del álbum si no tiene. -->
<script lang="ts">
  import { Icono, type NombreIcono } from '@plataforma/ui'
  import { biblioteca } from './biblioteca.svelte.ts'
  let { portada, nombre, redonda = false, icono = 'musica' }: { portada: string | null | undefined; /** Decide el color. */ nombre: string; redonda?: boolean; icono?: NombreIcono } = $props()
  let fallo = $state(false)
  const serie = $derived(([...nombre].reduce((t, x) => (t * 31 + x.codePointAt(0)!) % 997, 7) % 8) + 1)
</script>

<span class={{ redonda }} style:--tono="var(--serie-{serie})">
  {#if portada && !fallo}
    <img src={biblioteca.url(`/portadas/${portada}`)} alt="" draggable="false" loading="lazy" decoding="async" onerror={() => (fallo = true)} />
  {:else}<Icono nombre={icono} medida={24} lleno={icono === 'corazon'} />{/if}
</span>

<style>
  span {
    display: grid; place-items: center; flex: none; width: 100%; aspect-ratio: 1; overflow: hidden; border-radius: var(--radio);
    background: linear-gradient(145deg, var(--tono), color-mix(in oklab, var(--tono), var(--menu-fuerte) 55%)); color: var(--sobre-menu);
  }
  .redonda { border-radius: 50%; }
  img { width: 100%; height: 100%; object-fit: cover; }
  span > :global(svg) { width: min(45%, 5rem); height: auto; }
</style>
