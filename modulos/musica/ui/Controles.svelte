<!-- Botones y avance de la canción. Los usan la barra y Sonando ahora. -->
<script lang="ts">
  import { Icono } from '@plataforma/ui'
  import BotonTocar from './BotonTocar.svelte'
  import Deslizador from './Deslizador.svelte'
  import { reloj } from './catalogo.ts'
  import { reproductor as r } from './reproductor.svelte.ts'
  let { grande = false }: { grande?: boolean } = $props()
  // Mientras se arrastra, la música sigue donde estaba.
  let arrastre = $state<number | null>(null)
  const posicion = $derived(arrastre ?? r.posicion)
  const repite = { no: 'Repetir', todas: 'Repetir una', una: 'No repetir' }
</script>

<div class={['controles', { grande }]}>
  <div class="botones">
    <button type="button" class={{ si: r.aleatorio }} aria-pressed={r.aleatorio} aria-label="Orden aleatorio" title="Orden aleatorio" onclick={r.cambiarAleatorio}><Icono nombre="aleatorio" medida={grande ? 24 : 20} /></button>
    <button type="button" aria-label="Anterior" title="Anterior" onclick={r.anterior}><Icono nombre="anterior" medida={grande ? 32 : 22} lleno /></button>
    <BotonTocar etiqueta="Reproducir" sonando={r.sonando} medida={grande ? 4 : 2.375} onclick={r.alternar} />
    <button type="button" aria-label="Siguiente" title="Siguiente" onclick={r.siguiente}><Icono nombre="siguiente" medida={grande ? 32 : 22} lleno /></button>
    <button type="button" class={{ si: r.repetir !== 'no' }} aria-label={repite[r.repetir]} title={repite[r.repetir]} onclick={r.cambiarRepetir}><Icono nombre="repetir" medida={grande ? 24 : 20} />{#if r.repetir === 'una'}<i>1</i>{/if}</button>
  </div>
  <div class="avance">
    <span>{reloj(posicion)}</span>
    <Deslizador etiqueta="Avance de la canción" valor={posicion} maximo={r.duracion} paso={1} texto="{reloj(posicion)} de {reloj(r.duracion)}" alMover={(v) => (arrastre = v)} alSoltar={(v) => { arrastre = null; r.adelantar(v) }} />
    <span>{reloj(r.duracion)}</span>
  </div>
</div>

<style>
  .controles { display: grid; gap: 2px; min-width: 0; }
  .botones { display: flex; align-items: center; justify-content: center; gap: var(--e2); }
  button { position: relative; display: grid; place-items: center; width: 2.25rem; height: 2.25rem; padding: 0; border: 0; border-radius: 50%; background: none; color: var(--texto-suave); cursor: pointer; }
  button:hover { color: var(--texto); }
  .si, .si:hover { color: var(--acento); }
  i { position: absolute; right: 0; top: 0; display: grid; place-items: center; width: 0.9375rem; height: 0.9375rem; border-radius: 50%; background: var(--acento); color: var(--sobre-acento); font: 700 0.625rem/1 var(--letra); }
  .avance { display: grid; grid-template-columns: 2.75rem 1fr 2.75rem; align-items: center; gap: var(--e2); }
  span { color: var(--texto-suave); font-size: 0.75rem; font-variant-numeric: tabular-nums; }
  span:first-child { text-align: right; }
  .grande { gap: var(--e4); }
  .grande .botones { order: 1; justify-content: space-between; }
  .grande button { width: 3rem; height: 3rem; }
  .grande .avance { grid-template-columns: 1fr 1fr; gap: 0; }
  .grande .avance > :global(input) { grid-column: 1 / -1; order: -1; }
  .grande span:first-child { text-align: left; }
  .grande span:last-child { text-align: right; }
</style>
