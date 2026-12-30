<!-- Menú lateral, barra superior y contenido. En tablet el menú son iconos; en
     el celular se abre desde la barra. -->
<script module lang="ts">
  import type { NombreIcono } from '@plataforma/ui'

  export interface Seccion {
    texto: string
    /** Sin icono se muestra la inicial. */
    icono?: NombreIcono
    /** Con una sola entrada, la sección es el enlace. */
    entradas: { texto: string; href: string }[]
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Avatar, Icono, Menu, Notificaciones, type Opcion } from '@plataforma/ui'
  import { cambiarTema, menuPlegado, recordar } from './tema.svelte.ts'

  let { titulo, etiqueta, secciones, camino, usuario, avisos = [], cambios = [], cuenta = [], children }: {
    /** Dónde está la persona: el nombre de la empresa. */
    titulo: string
    etiqueta: string
    secciones: Seccion[]
    camino: string
    usuario: string
    /** Etiquetas junto al título, por ejemplo "Solo lectura". */
    avisos?: string[]
    /** Otras empresas a las que puede pasar. */
    cambios?: Opcion[]
    /** Opciones de su cuenta, por ejemplo Salir. */
    cuenta?: Opcion[]
    children: Snippet
  } = $props()

  let cajon: HTMLDialogElement
  let plegado = $state(menuPlegado())
  let grupo = $state<string | null>(null)

  const varias = (s: Seccion) => s.entradas.length > 1
  const dentro = (href: string) => camino === href || camino.startsWith(`${href}/`)
  // Gana la entrada más específica: /m/x/listas antes que /m/x.
  const actual = $derived(
    secciones.flatMap((s) => s.entradas.map((e) => e.href)).filter(dentro).sort((a, b) => b.length - a.length)[0],
  )
  const activa = $derived(secciones.find((s) => s.entradas.some((e) => e.href === actual)))
  const abierto = $derived(secciones.find((s) => s.texto === grupo))
  const opciones = $derived<Opcion[]>([{ texto: 'Cambiar tema', alElegir: cambiarTema }, ...cuenta])

  function plegar() {
    plegado = !plegado
    recordar('menu', plegado ? 'plegado' : 'abierto')
  }
  function abrir() {
    grupo = activa && varias(activa) ? activa.texto : null
    cajon.showModal()
  }
</script>

{#snippet marca(s: Seccion)}
  {#if s.icono}<Icono nombre={s.icono} />{:else}<span class="inicial" aria-hidden="true">{[...s.texto][0]}</span>{/if}
{/snippet}
{#snippet enlace(e: { texto: string; href: string })}
  <a class="item" href={e.href} aria-current={e.href === actual ? (camino === actual ? 'page' : 'true') : undefined}>{e.texto}</a>
{/snippet}

<div class={['armazon', { plegado }]}>
  <aside>
    <div class="marca"><Icono nombre="empresa" medida={24} /><span class="texto">Plataforma</span></div>
    <nav aria-label={etiqueta}>
      {#each secciones as s (s.texto)}
        <a class={['item', { abierta: varias(s) && s === activa }]} href={s.entradas[0]!.href} title={s.texto} aria-current={!varias(s) && s === activa ? 'page' : undefined}>
          {@render marca(s)}<span class="texto">{s.texto}</span>
          {#if varias(s)}<span class="texto final"><Icono nombre={s === activa ? 'abajo' : 'derecha'} medida={16} /></span>{/if}
        </a>
        {#if varias(s) && s === activa}
          <div class="entradas">{#each s.entradas as e (e.href)}{@render enlace(e)}{/each}</div>
        {/if}
      {/each}
    </nav>
    <button type="button" class="item plegar" onclick={plegar} aria-expanded={!plegado} aria-label="Menú lateral" title={plegado ? 'Abrir el menú' : undefined}>
      <Icono nombre="plegar" /><span class="texto">Plegar menú</span>
    </button>
  </aside>

  <div class="centro">
    <header>
      <button type="button" class="abrir" aria-label="Abrir el menú" onclick={abrir}><Icono nombre="menu" /></button>
      <div class="buscador" data-buscador></div>
      <div class="lugar">
        {#each avisos as a (a)}<span class="aviso">{a}</span>{/each}
        {#if cambios.length > 0}
          <Menu etiqueta="{titulo}. Cambiar de empresa" titulo="Cambiar de empresa" opciones={cambios}><span class="titulo">{titulo}</span><Icono nombre="abajo" medida={16} /></Menu>
        {:else}<strong class="titulo">{titulo}</strong>{/if}
      </div>
      <Menu etiqueta="Tu cuenta" titulo={usuario} {opciones}><Avatar nombre={usuario} /></Menu>
    </header>
    <main>{@render children()}</main>
  </div>
</div>

<Notificaciones />

<!-- Se cierra al tocar fuera o al elegir un enlace. -->
<dialog bind:this={cajon} aria-label="Menú" onclick={(e) => { if (e.target === cajon || (e.target as Element).closest('a')) cajon.close() }}>
  <div class="cajon">
    <div class="tope">
      <strong>{titulo}</strong>
      <button type="button" class="abrir" aria-label="Cerrar el menú" onclick={() => cajon.close()}><Icono nombre="cerrar" /></button>
    </div>
    <nav aria-label={abierto?.texto ?? etiqueta}>
      {#if abierto}
        <button type="button" class="item" onclick={() => (grupo = null)}><Icono nombre="atras" />Menú principal</button>
        <div class="entradas">{#each abierto.entradas as e (e.href)}{@render enlace(e)}{/each}</div>
      {:else}
        {#each secciones as s (s.texto)}
          {#if varias(s)}
            <button type="button" class="item" onclick={() => (grupo = s.texto)}>{@render marca(s)}{s.texto}<span class="final"><Icono nombre="derecha" medida={18} /></span></button>
          {:else}
            <a class="item" href={s.entradas[0]!.href} aria-current={s === activa ? 'page' : undefined}>{@render marca(s)}{s.texto}</a>
          {/if}
        {/each}
      {/if}
    </nav>
    <button type="button" class="tema" onclick={cambiarTema}>Cambiar tema</button>
  </div>
</dialog>

<style>
  .armazon { --margen: 1.25rem; display: flex; }
  aside { position: sticky; top: 0; flex: none; display: flex; flex-direction: column; width: 14.75rem; height: calc(100dvh - var(--pie, 0px)); overflow-y: auto; background: var(--menu); color: var(--sobre-menu-suave); }
  .marca { display: flex; align-items: center; gap: var(--e3); flex: none; height: var(--barra); padding: 0 1.25rem; background: var(--menu-fuerte); color: var(--sobre-menu); font-size: 1.125rem; }
  nav { display: grid; gap: 3px; padding: var(--e3) 0.625rem; }
  .item {
    display: flex; align-items: center; gap: var(--e3); width: 100%; min-height: var(--control); padding: 0 var(--e3);
    border: 0; border-radius: var(--radio); background: none; color: inherit; text-align: left; text-decoration: none; cursor: pointer;
  }
  .item:hover, .abierta { background: var(--menu-activo); color: var(--sobre-menu); }
  .item[aria-current] { background: var(--menu-actual); color: var(--sobre-menu); }
  .entradas { display: grid; gap: 3px; }
  .entradas .item { padding-left: 2.75rem; }
  .final { display: flex; margin-left: auto; }
  .inicial { display: grid; place-items: center; flex: none; width: 20px; height: 20px; border: 1.5px solid currentColor; border-radius: 5px; font-size: 0.75rem; font-weight: 650; text-transform: uppercase; }
  .plegar { width: auto; margin: auto 0.625rem 0.625rem; }
  aside :focus-visible { outline-color: var(--sobre-menu); outline-offset: -2px; }

  .centro { flex: 1; min-width: 0; }
  header { position: sticky; top: 0; z-index: 2; display: flex; align-items: center; gap: var(--e3); height: var(--barra); padding: 0 var(--margen); background: var(--tenue); border-bottom: 1px solid var(--borde); }
  .buscador { flex: 1; min-width: 0; }
  .lugar { display: flex; align-items: center; gap: var(--e3); min-width: 0; }
  .titulo { overflow: hidden; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
  .aviso { flex: none; padding: 2px var(--e2); border: 1px solid currentColor; border-radius: var(--radio); color: var(--alerta); font-size: 0.8125rem; }
  .abrir { display: grid; place-items: center; flex: none; width: 2.75rem; height: 2.75rem; border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  header .abrir { display: none; }
  main { padding: var(--e4) var(--margen) calc(var(--e6) + var(--pie, 0px)); }

  dialog { width: min(21.5rem, calc(100vw - 3rem)); max-width: none; height: 100dvh; max-height: none; margin: 0; padding: 0; border: 0; background: var(--tenue); color: var(--texto); }
  dialog::backdrop { background: rgb(0 0 0 / 0.45); }
  .cajon { display: flex; flex-direction: column; min-height: 100%; padding: var(--e2) var(--e3) var(--e4); }
  .tope { display: flex; align-items: center; padding-left: var(--e4); }
  .tope strong { flex: 1; min-width: 0; overflow-wrap: anywhere; font-size: 1.0625rem; font-weight: 600; }
  .cajon nav { padding: var(--e2) 0; }
  .cajon .item { min-height: 3.25rem; gap: var(--e4); padding-inline: var(--e4); border-radius: 1.625rem; font-weight: 500; }
  .cajon .item:hover { background: var(--borde); color: var(--texto); }
  .cajon .item[aria-current] { background: var(--acento); color: var(--sobre-acento); }
  .cajon .entradas .item { padding-left: 3.25rem; }
  .tema { align-self: center; margin-top: auto; min-height: 2.75rem; padding: 0 var(--e5); border: 1px solid var(--borde-control); border-radius: 1.5rem; background: none; font-weight: 550; cursor: pointer; }

  /* Menú de solo iconos: plegado a mano, o siempre en tablet. */
  @media (min-width: 1024px) {
    .plegado aside { width: 4rem; }
    .plegado :is(.texto, .entradas) { display: none; }
    .plegado .item { justify-content: center; padding: 0; }
  }
  @media (max-width: 1023px) {
    aside { width: 4rem; }
    aside :is(.texto, .entradas), .plegar { display: none; }
    aside .item { justify-content: center; padding: 0; }
    header .abrir { display: grid; margin-left: -0.75rem; }
  }
  @media (max-width: 599px) {
    .armazon { --margen: 1rem; }
    aside { display: none; }
    header { gap: var(--e1); background: var(--fondo); border-bottom-color: transparent; }
    .lugar { flex: 1; order: -1; }
    header .abrir { order: -2; }
    .buscador { flex: none; }
    main { padding: var(--e2) var(--margen) calc(6rem + var(--pie, 0px)); }
  }
</style>
