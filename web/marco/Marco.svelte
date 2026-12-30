<!-- Marco visual común: menú, empresa actual y la pantalla del módulo. Lo usan
     el modo aislado y la plataforma. -->
<script module lang="ts">
  import type { Component } from 'svelte'

  /** Pantalla de la plataforma dentro de una empresa, en /t/{empresa}/{pagina}. */
  export interface PaginaPropia {
    texto: string
    permiso: string
    pantalla: Component<{ api: Api; usuario: { id: string } }>
  }
</script>

<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Aviso, comoError, crearApi, type Api, type ContextoModulo, type DefinicionModulo } from '@plataforma/ui'
  import Encabezado from './Encabezado.svelte'
  import { alPulsar, buscarPantalla, leerUrl, type Registro } from './rutas.ts'

  type Contexto = Pick<ContextoModulo, 'empresa' | 'usuario'> & {
    permisos: string[]
    modulos: { id: string; nombre: string; menu: { texto: string; ruta: string }[] }[]
  }
  let { modulos, paginas = {}, cuenta, camino, navegar }: {
    modulos: Registro
    paginas?: Record<string, PaginaPropia>
    /** Lo que va al final del encabezado, por ejemplo Salir. */
    cuenta?: Snippet
    camino: string
    navegar: (camino: string, reemplazar?: boolean) => void
  } = $props()

  const url = $derived(leerUrl(camino))
  const empresa = $derived(url?.empresa)
  const cargando = $derived(empresa ? crearApi(`/api/t/${empresa}`).get<Contexto>('/contexto') : null)
  // Lo último que se supo del acceso, si cambió con la pantalla abierta.
  let reciente = $state.raw<Contexto | null>(null)
  let revisando = false

  /** Vuelve a pedir el menú y los permisos sin cerrar la pantalla, para no
      perder lo que la persona estaba escribiendo. */
  async function revisar() {
    if (!cargando || revisando) return
    revisando = true
    try {
      const inicial = await cargando.catch(() => null)
      if (!inicial) return // la empresa no llegó a abrirse: ya se ve el motivo
      const { slug } = inicial.empresa
      const nuevo = await crearApi(`/api/t/${slug}`).get<Contexto>('/contexto')
      const antes = reciente?.empresa.slug === slug ? reciente : inicial
      if (JSON.stringify(nuevo) !== JSON.stringify(antes)) reciente = nuevo
    } catch (e) {
      if (comoError(e).estado === 403) location.reload() // ya no entra a la empresa
    } finally {
      revisando = false
    }
  }
  $effect(() => {
    addEventListener('sin-acceso', revisar)
    return () => removeEventListener('sin-acceso', revisar)
  })
  const pagina = $derived(paginas[url?.pagina ?? ''])
  const definicion = $derived(modulos[url?.modulo ?? '']?.())

  // La portada de la empresa es la primera entrada del menú.
  $effect(() => {
    if (!url || url.modulo || url.pagina) return
    cargando?.then((c) => {
      const mod = c.modulos.find((x) => x.menu.length > 0)
      if (mod) navegar(direccion(c.empresa.slug, mod.id, mod.menu[0]!.ruta), true)
    }, () => {})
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
</script>

<svelte:document onclick={(e) => alPulsar(e, navegar)} onvisibilitychange={() => document.visibilityState === 'visible' && revisar()} />

{#snippet enlace(href: string, texto: string, modulo: string)}
  <a {href} aria-current={camino === href ? 'page' : modulo && url?.modulo === modulo ? 'true' : undefined}>{texto}</a>
{/snippet}

{#snippet pantalla(c: Contexto, encontrada: ReturnType<typeof buscarPantalla<DefinicionModulo['pantallas'][string]>>)}
  {#if encontrada}
    {#key camino}
      <encontrada.pantalla m={contexto(c, encontrada.params)} />
    {/key}
  {:else}
    {@render noExiste()}
  {/if}
{/snippet}
{#snippet noExiste()}<Aviso tipo="error">Esta página no existe.</Aviso>{/snippet}

{#if !cargando}
  <main><Aviso tipo="error">Esta página no existe.</Aviso></main>
{:else}
  {#await cargando}
    <main aria-busy="true"></main>
  {:then inicial}
    {const c = $derived(reciente?.empresa.slug === inicial.empresa.slug ? reciente : inicial)}
    <Encabezado titulo={c.empresa.nombre} etiqueta="Módulos">
      {#each c.modulos as mod (mod.id)}
        {#each mod.menu as entrada (entrada.ruta)}
          {@render enlace(direccion(c.empresa.slug, mod.id, entrada.ruta), entrada.texto, mod.id)}
        {/each}
      {/each}
      {#each Object.entries(paginas) as [id, pagina] (id)}
        {#if c.permisos.includes(pagina.permiso)}
          {@render enlace(`/t/${c.empresa.slug}/${id}`, pagina.texto, '')}
        {/if}
      {/each}
      {#snippet final()}
        <span>{c.usuario.nombre}</span>
        {@render cuenta?.()}
      {/snippet}
    </Encabezado>
    <main>
      {#if url!.pagina}
        {#if pagina && c.permisos.includes(pagina.permiso)}
          <pagina.pantalla api={crearApi(`/api/t/${c.empresa.slug}/${url!.pagina}`)} usuario={c.usuario} />
        {:else}
          {@render noExiste()}
        {/if}
      {:else if url!.modulo}
        {#await definicion then def}
          {@render pantalla(c, def ? buscarPantalla(def.default.pantallas, url!.ruta) : null)}
        {:catch}
          <Aviso tipo="error">No se pudo abrir esta parte. Recarga la página.</Aviso>
        {/await}
      {:else if !c.modulos.some((x) => x.menu.length > 0)}
        <Aviso>Todavía no tienes acceso a ningún módulo de esta empresa. Pídelo a quien la administra.</Aviso>
      {/if}
    </main>
  {:catch e}
    <main><Aviso tipo="error">{comoError(e).message}</Aviso></main>
  {/await}
{/if}

<style>
  main { max-width: 64rem; margin: 0 auto; padding: var(--e5); }
</style>
