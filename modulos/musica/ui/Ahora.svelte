<!-- Sonando ahora y lo que sigue. En el celular ocupa toda la pantalla. -->
<script lang="ts">
  import { Icono, Menu, type Opcion } from '@plataforma/ui'
  import Caratula from './Caratula.svelte'
  import Controles from './Controles.svelte'
  import MeGusta from './MeGusta.svelte'
  import { biblioteca, ventanas } from './biblioteca.svelte.ts'
  import { claveAlbum, nombreArtista, simple } from './catalogo.ts'
  import { reproductor as r } from './reproductor.svelte.ts'
  let { alCerrar }: { alCerrar: () => void } = $props()

  const c = $derived(r.actual)
  const PASO = 50
  let visibles = $state(PASO)
  const siguientes = $derived(r.proximas.slice(0, visibles).map((id, i) => ({ i, c: biblioteca.porId.get(id) })))
  const manuales = $derived(r.cola.manual.length)
  const enlace = (ruta: string) => biblioteca.m.enlace(ruta)
  const dormir = (min: number): Opcion => ({ texto: `En ${min} minutos`, alElegir: () => (r.apagado = Date.now() + min * 60_000) })
  const ir = (ruta: string) => { alCerrar(); biblioteca.m.ir(ruta) }
</script>

<dialog aria-label="Sonando ahora" onclose={alCerrar} onclick={(e) => { if (e.target === e.currentTarget) alCerrar() }} {@attach (d) => { d.showModal(); return () => d.close() }}>
  <div class="todo">
    <div class="tope">
      <button type="button" aria-label="Cerrar" onclick={alCerrar}><Icono nombre="abajo" medida={26} /></button>
      <span>{#if r.origen}Desde <strong>{r.origen.nombre}</strong>{:else}Sonando ahora{/if}</span>
      {#if c}<Menu etiqueta="Más opciones" opciones={[
        { texto: 'Agregar a una lista', alElegir: () => { ventanas.elegirLista = [c.id] } },
        { texto: 'Ir al artista', alElegir: () => ir(`/artistas/${encodeURIComponent(simple(nombreArtista(c)))}`) },
        ...(c.album ? [{ texto: 'Ir al álbum', alElegir: () => ir(`/albumes/${encodeURIComponent(claveAlbum(c))}`) }] : []),
      ]} />{/if}
    </div>
    {#if c}
      <div class="tapa"><Caratula portada={c.portada} nombre={c.album || c.titulo} /></div>
      <div class="nombre">
        <div><strong>{c.titulo}</strong><span>{nombreArtista(c)}</span></div>
        <MeGusta {c} />
      </div>
      <Controles grande />
      <div class="extra">
        <span>MP3 · {c.kbps} kbps</span>
        <Menu etiqueta="Apagar solo" titulo="Apagar la música" opciones={[
          dormir(15), dormir(30), dormir(60),
          { texto: 'Al terminar esta canción', alElegir: () => (r.apagado = 'cancion') },
          ...(r.apagado ? [{ texto: 'No apagar', alElegir: () => (r.apagado = null) }] : []),
        ]}><span class={['dormir', { si: r.apagado }]}><Icono nombre="actividad" medida={18} />
          {r.apagado === 'cancion' ? 'Se apaga al terminar' : r.apagado ? `Se apaga ${new Date(r.apagado).toLocaleTimeString('es', { hour: 'numeric', minute: '2-digit' })}` : 'Apagar solo'}</span></Menu>
      </div>
    {/if}
    <h2>A continuación</h2>
    {#if siguientes.length === 0}<p>{r.repetir === 'no' ? 'No hay más canciones en la cola.' : 'Vuelve a empezar al terminar.'}</p>{/if}
    <ol>
      {#each siguientes as { i, c } (i)}
        {#if c}
          <li>
            {#if manuales > 0 && i === 0}<small>Agregadas a la cola</small>{/if}
            {#if manuales > 0 && i === manuales}<small>Sigue {r.origen?.nombre ?? 'la reproducción'}</small>{/if}
            <div class="fila">
              <button type="button" class="elegir" onclick={() => r.saltar(i)} aria-label="Pasar a «{c.titulo}»">
                <span class="mini"><Caratula portada={c.portada} nombre={c.album || c.titulo} /></span>
                <span class="texto"><b>{c.titulo}</b><span>{nombreArtista(c)}</span></span>
              </button>
              <Menu etiqueta="Opciones de «{c.titulo}» en la cola" opciones={[
                ...(i > 0 ? [{ texto: 'Que suene primero', alElegir: () => r.mover(i, 0) }, { texto: 'Subir', alElegir: () => r.mover(i, i - 1) }] : []),
                ...(i < r.proximas.length - 1 ? [{ texto: 'Bajar', alElegir: () => r.mover(i, i + 1) }] : []),
                { texto: 'Quitar de la cola', alElegir: () => r.quitar(i) },
              ]} />
            </div>
          </li>
        {/if}
      {/each}
    </ol>
    {#if visibles < r.proximas.length}<button type="button" class="mas" onclick={() => (visibles += PASO)}>Ver más</button>{/if}
  </div>
</dialog>

<style>
  dialog { width: min(26rem, 100vw); max-width: none; height: 100dvh; max-height: none; margin: 0 0 0 auto; padding: 0; border: 0; background: var(--superficie); color: var(--texto); box-shadow: var(--sombra); }
  dialog::backdrop { background: var(--velo); }
  .todo { display: grid; align-content: start; gap: var(--e4); min-height: 100%; padding: var(--e3) var(--e5) var(--e6); }
  .tope { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: var(--e2); margin: 0 calc(-1 * var(--e3)); text-align: center; font-size: 0.875rem; }
  .tope > span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .tope > button { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: 50%; background: none; cursor: pointer; }
  .tapa { width: min(100%, 48dvh); margin: 0 auto; }
  .tapa > :global(span) { border-radius: 10px; box-shadow: var(--sombra); }
  .nombre { display: flex; align-items: center; gap: var(--e3); }
  .nombre > div { flex: 1; display: grid; min-width: 0; }
  .nombre strong { overflow-wrap: anywhere; font-size: 1.375rem; line-height: 1.2; }
  .nombre span, p { color: var(--texto-suave); }
  p { margin: 0; }
  .extra { display: flex; align-items: center; justify-content: space-between; color: var(--texto-suave); font-size: 0.8125rem; }
  .dormir { display: flex; align-items: center; gap: var(--e1); }
  .si { color: var(--acento); }
  h2 { margin: var(--e3) 0 0; font-size: 1.0625rem; }
  ol { margin: calc(-1 * var(--e2)) calc(-1 * var(--e2)) 0; padding: 0; list-style: none; }
  small { display: block; padding: var(--e2); color: var(--texto-suave); }
  .fila { display: flex; align-items: center; border-radius: var(--radio); }
  .fila:hover { background: var(--tenue); }
  .elegir { flex: 1; display: flex; align-items: center; gap: var(--e3); min-width: 0; padding: var(--e2); border: 0; background: none; text-align: left; cursor: pointer; }
  .mini { flex: none; width: 2.5rem; }
  .texto { display: grid; min-width: 0; }
  .texto > * { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .texto b { font-weight: 550; }
  .texto span { color: var(--texto-suave); font-size: 0.8125rem; }
  .mas { min-height: var(--control); border: 1px solid var(--borde-control); border-radius: var(--radio); background: none; cursor: pointer; }
</style>
