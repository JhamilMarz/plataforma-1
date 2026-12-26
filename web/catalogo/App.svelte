<!-- Muestra cada archivo de ejemplos/ funcionando, junto a su código. El nombre
     del archivo es grupo.orden.nombre.svelte y su primer comentario lo explica. -->
<script lang="ts">
  import type { Component } from 'svelte'
  import { notificar, type NombreIcono } from '@plataforma/ui'
  import Armazon from '../marco/Armazon.svelte'

  const pantallas = import.meta.glob<Component>('./ejemplos/*.svelte', { eager: true, import: 'default' })
  const codigos = import.meta.glob<string>('./ejemplos/*.svelte', { eager: true, query: '?raw', import: 'default' })
  const grupos: { id: string; texto: string; icono: NombreIcono }[] = [
    { id: 'pantalla', texto: 'Pantalla y tablas', icono: 'menu' },
    { id: 'formularios', texto: 'Formularios', icono: 'listo' },
    { id: 'acciones', texto: 'Acciones y mensajes', icono: 'mas' },
    { id: 'agenda', texto: 'Agenda', icono: 'calendario' },
    { id: 'dashboard', texto: 'Dashboard', icono: 'actividad' },
  ]
  const ejemplos = Object.entries(pantallas).map(([ruta, Pantalla]) => {
    const [grupo = '', , nombre = ''] = ruta.replace('./ejemplos/', '').split('.')
    const [, intro = '', codigo = ''] = codigos[ruta]!.match(/^<!--\s*(.*?)\s*-->\n(.*)$/s) ?? []
    const [titulo = nombre, ...texto] = intro.replace(/\s+/g, ' ').split(': ')
    return { grupo, nombre, titulo, texto: texto.join(': '), codigo, Pantalla }
  })

  let camino = $state(location.hash || '#pantalla')
  const actual = $derived(grupos.find((g) => `#${g.id}` === camino) ?? grupos[0]!)

  async function copiar(codigo: string) {
    try {
      await navigator.clipboard.writeText(codigo)
      notificar('Código copiado')
    } catch {
      notificar('No se pudo copiar. Selecciónalo a mano.', { tipo: 'error' })
    }
  }
</script>

<svelte:window onhashchange={() => { camino = location.hash || '#pantalla'; scrollTo(0, 0) }} />

<Armazon titulo="Catálogo" etiqueta="Componentes" usuario="Ana Rojas" {camino} secciones={grupos.map((g) => ({ texto: g.texto, icono: g.icono, entradas: [{ texto: g.texto, href: `#${g.id}` }] }))}>
  {#key actual.id}
    {#each ejemplos.filter((e) => e.grupo === actual.id) as e (e.nombre)}
      <section>
        <header><h2>{e.titulo}</h2>{#if e.texto}<p>{e.texto}</p>{/if}</header>
        <e.Pantalla />
        <details>
          <summary>Ver código</summary>
          <button type="button" onclick={() => copiar(e.codigo)}>Copiar</button>
          <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
          <pre tabindex="0">{e.codigo}</pre>
        </details>
      </section>
    {/each}
  {/key}
</Armazon>

<style>
  section { margin-bottom: 3rem; }
  header { margin-bottom: var(--e4); padding-bottom: var(--e2); border-bottom: 2px solid var(--texto); }
  h2 { margin: 0; font-size: 1.125rem; }
  p { max-width: 44rem; margin: var(--e1) 0 0; color: var(--texto-suave); }
  p::first-letter { text-transform: uppercase; }
  details { position: relative; margin-top: var(--e4); }
  summary { width: max-content; padding: var(--e2) 0; color: var(--acento); font-weight: 550; cursor: pointer; }
  button { position: absolute; top: 3.25rem; right: var(--e2); min-height: 2.25rem; padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); cursor: pointer; }
  pre { max-height: 28rem; margin: 0; padding: var(--e4); overflow: auto; border-radius: var(--radio); background: var(--tenue); font-size: 0.8125rem; line-height: 1.5; }
</style>
