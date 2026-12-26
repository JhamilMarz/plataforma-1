<!-- Marco visual común: menú, empresa actual y la pantalla del módulo. Lo usan
     el modo aislado y, más adelante, la plataforma. -->
<script lang="ts">
  import { Aviso, comoError, crearApi, type ContextoModulo, type DefinicionModulo } from '@plataforma/ui'
  import { buscarPantalla, leerUrl } from './rutas.ts'

  type Contexto = Pick<ContextoModulo, 'empresa' | 'usuario'> & {
    permisos: string[]
    modulos: { id: string; nombre: string; menu: { texto: string; ruta: string }[] }[]
  }
  let { modulos, camino, navegar }: {
    modulos: DefinicionModulo[]
    camino: string
    navegar: (camino: string) => void
  } = $props()

  const url = $derived(leerUrl(camino))
  const empresa = $derived(url?.empresa)
  const cargando = $derived(empresa ? crearApi(`/api/t/${empresa}`).get<Contexto>('/contexto') : null)
  const encontrada = $derived.by(() => {
    const def = modulos.find((x) => x.id === url?.modulo)
    return url && def ? buscarPantalla(def.pantallas, url.ruta) : null
  })

  function direccion(slug: string, modulo: string, ruta: string) {
    return `/t/${slug}/m/${modulo}${ruta === '/' ? '' : ruta}`
  }

  function contexto(c: Contexto, params: Record<string, string>): ContextoModulo {
    const enlace = (ruta: string) => direccion(c.empresa.slug, url!.modulo, ruta)
    return {
      api: crearApi(`/api${enlace('/')}`),
      empresa: c.empresa,
      usuario: c.usuario,
      puede: (p) => c.permisos.includes(p),
      enlace,
      ir: (ruta) => navegar(enlace(ruta)),
      params,
    }
  }

  // Los enlaces internos cambian de pantalla sin recargar la página.
  function alPulsar(e: MouseEvent) {
    const a = (e.target as Element).closest('a')
    if (!a || a.target || a.origin !== location.origin || e.button || e.ctrlKey || e.metaKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    navegar(a.pathname + a.search)
  }
</script>

<svelte:document onclick={alPulsar} />

{#snippet enlace(href: string, texto: string, modulo: string)}
  <a {href} aria-current={camino === href ? 'page' : url?.modulo === modulo ? 'true' : undefined}>{texto}</a>
{/snippet}

{#if !cargando}
  <main><Aviso tipo="error">Esta página no existe.</Aviso></main>
{:else}
  {#await cargando}
    <main aria-busy="true"></main>
  {:then c}
    <header>
      <strong>{c.empresa.nombre}</strong>
      <nav aria-label="Módulos">
        {#each c.modulos as mod (mod.id)}
          {#each mod.menu as entrada (entrada.ruta)}
            {@render enlace(direccion(c.empresa.slug, mod.id, entrada.ruta), entrada.texto, mod.id)}
          {/each}
        {/each}
      </nav>
      <span>{c.usuario.nombre}</span>
    </header>
    <main>
      {#if encontrada}
        {#key camino}
          <encontrada.pantalla m={contexto(c, encontrada.params)} />
        {/key}
      {:else}
        <Aviso tipo="error">Esta página no existe.</Aviso>
      {/if}
    </main>
  {:catch e}
    <main><Aviso tipo="error">{comoError(e).message}</Aviso></main>
  {/await}
{/if}

<style>
  header {
    display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e5);
    padding: var(--e3) var(--e5); background: var(--superficie); border-bottom: 1px solid var(--borde);
  }
  nav { display: flex; flex-wrap: wrap; gap: var(--e4); flex: 1; }
  nav a { color: var(--texto-suave); text-decoration: none; padding-block: var(--e1); border-bottom: 2px solid transparent; }
  nav a:hover { color: var(--texto); }
  nav a[aria-current] { color: var(--texto); border-color: var(--acento); }
  span { color: var(--texto-suave); font-size: 0.875rem; }
  main { max-width: 64rem; margin: 0 auto; padding: var(--e5); }
</style>
