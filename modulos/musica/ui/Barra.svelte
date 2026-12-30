<!-- El reproductor al pie. Sigue al cambiar de pantalla, de módulo y de empresa. -->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import { Confirmar, Icono, notificar, type ContextoModulo } from '@plataforma/ui'
  import Ahora from './Ahora.svelte'
  import Caratula from './Caratula.svelte'
  import Controles from './Controles.svelte'
  import Deslizador from './Deslizador.svelte'
  import EditarCancion from './EditarCancion.svelte'
  import ElegirLista from './ElegirLista.svelte'
  import EstadoSubidas from './EstadoSubidas.svelte'
  import MeGusta from './MeGusta.svelte'
  import { biblioteca, ventanas } from './biblioteca.svelte.ts'
  import { nombreArtista } from './catalogo.ts'
  import { reproductor as r } from './reproductor.svelte.ts'

  let { m }: { m: ContextoModulo } = $props()
  let abierta = $state(false)
  const c = $derived(r.actual)
  onDestroy(() => r.detener())

  // Solo dentro de música, para no estorbar en los demás módulos.
  function atajo(e: KeyboardEvent) {
    const en = e.target as Element
    if (!c || !location.pathname.startsWith(m.enlace('/')) || e.ctrlKey || e.metaKey || e.altKey) return
    if (en.closest('input:not([type=range]), textarea, select, dialog, [popover]') || (e.key === ' ' && en.closest('button, a'))) return
    const accion = e.key === ' ' ? r.alternar : e.key.toLowerCase() === 'm' && !e.shiftKey ? r.silenciar : e.shiftKey && e.key === 'ArrowRight' ? r.siguiente : e.shiftKey && e.key === 'ArrowLeft' ? r.anterior : null
    if (!accion) return
    e.preventDefault()
    accion()
  }

  async function eliminar() {
    const { id, titulo } = ventanas.eliminar!
    await biblioteca.eliminar(id)
    r.olvidar(id)
    ventanas.eliminar = null
    notificar(`Se eliminó «${titulo}»`)
  }
</script>

<svelte:window onkeydown={atajo} />

<EstadoSubidas />
{#if c}
  <section aria-label="Reproductor">
    <div class="linea" style:width="{r.duracion ? (r.posicion / r.duracion) * 100 : 0}%"></div>
    <div class="cancion">
      <button type="button" class="abrir" aria-label="Abrir sonando ahora: «{c.titulo}», de {nombreArtista(c)}" onclick={() => (abierta = true)}>
        <span class="tapa"><Caratula portada={c.portada} nombre={c.album || c.titulo} /></span>
        <span class="texto"><strong>{c.titulo}</strong><span>{nombreArtista(c)}</span></span>
      </button>
      <MeGusta {c} />
    </div>
    <div class="centro"><Controles /></div>
    <div class="lado">
      <button type="button" aria-label="Lo que sigue" title="Lo que sigue" onclick={() => (abierta = true)}><Icono nombre="cola" /></button>
      <button type="button" aria-label={r.silencio ? 'Activar el sonido' : 'Silenciar'} title={r.silencio ? 'Activar el sonido' : 'Silenciar'} onclick={r.silenciar}><Icono nombre={r.silencio ? 'silencio' : 'volumen'} /></button>
      <div class="volumen"><Deslizador etiqueta="Volumen" valor={r.silencio ? 0 : r.volumen} maximo={1} paso={0.01} texto="{Math.round((r.silencio ? 0 : r.volumen) * 100)} %" alMover={(v) => r.ponerVolumen(v)} /></div>
    </div>
    <div class="movil">
      <button type="button" aria-label={r.sonando ? 'Pausar' : 'Reproducir'} onclick={r.alternar}><Icono nombre={r.sonando ? 'pausar' : 'reproducir'} medida={28} lleno /></button>
      <button type="button" aria-label="Siguiente" onclick={r.siguiente}><Icono nombre="siguiente" medida={26} lleno /></button>
    </div>
  </section>
{/if}

{#if abierta && c}<Ahora alCerrar={() => (abierta = false)} />{/if}
{#if ventanas.elegirLista}<ElegirLista canciones={ventanas.elegirLista} alCerrar={() => (ventanas.elegirLista = null)} />{/if}
{#if ventanas.editar}<EditarCancion c={ventanas.editar} alCerrar={() => (ventanas.editar = null)} />{/if}
{#if ventanas.eliminar}
  <Confirmar titulo="¿Eliminar esta canción?" detalle="«{ventanas.eliminar.titulo}» se borrará para todos, también de sus listas. Para recuperarla habría que subirla otra vez." accion="Eliminar" alConfirmar={eliminar} alCerrar={() => (ventanas.eliminar = null)} />
{/if}

<style>
  section { position: relative; display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.4fr) minmax(0, 1fr); align-items: center; gap: var(--e4); padding: var(--e2) var(--e4); border-top: 1px solid var(--borde); background: var(--tenue); }
  .cancion { display: flex; align-items: center; gap: var(--e1); min-width: 0; }
  .abrir { display: flex; align-items: center; gap: var(--e3); min-width: 0; padding: 0; border: 0; border-radius: var(--radio); background: none; text-align: left; cursor: pointer; }
  .tapa { flex: none; width: 3.5rem; }
  .texto { display: grid; min-width: 0; }
  .texto > * { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .texto span { color: var(--texto-suave); font-size: 0.8125rem; }
  .lado { display: flex; align-items: center; justify-content: flex-end; }
  .lado button, .movil button { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: 50%; background: none; color: var(--texto-suave); cursor: pointer; }
  .lado button:hover { color: var(--texto); }
  .volumen { display: grid; width: 7rem; }
  .linea, .movil { display: none; }
  @media (max-width: 1023px) { .volumen { display: none; } }
  @media (max-width: 767px) {
    section { grid-template-columns: minmax(0, 1fr) auto; gap: var(--e2); padding: var(--e2) var(--e2) calc(var(--e2) + env(safe-area-inset-bottom)) var(--e3); }
    .centro, .lado { display: none; }
    .abrir { flex: 1; }
    .tapa { width: 2.75rem; }
    .movil { display: flex; }
    .movil button { color: var(--texto); }
    .linea { position: absolute; top: -1px; left: 0; display: block; height: 2px; background: var(--acento); }
  }
</style>
