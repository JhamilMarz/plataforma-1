<!-- La plataforma: entrar, aceptar una invitación, elegir empresa y trabajar
     en ella. -->
<script lang="ts">
  import { Aviso, Boton, comoError } from '@plataforma/ui'
  import Marco, { type PaginaPropia } from '../marco/Marco.svelte'
  import Entrar from './Entrar.svelte'
  import Equipo from './Equipo.svelte'
  import Inicio from './Inicio.svelte'
  import Invitacion from './Invitacion.svelte'
  import { api, salir, type Yo } from './api.ts'
  import { modulos } from './modulos.gen.ts'

  const paginas: Record<string, PaginaPropia> = {
    equipo: { texto: 'Equipo', permiso: 'plataforma.equipo', pantalla: Equipo },
  }
  let camino = $state(location.pathname)
  const publica = $derived(camino === '/entrar' || camino === '/invitacion')
  const yo = $derived(publica ? null : api.get<Yo>('/yo'))

  function navegar(destino: string, reemplazar = false) {
    history[reemplazar ? 'replaceState' : 'pushState'](null, '', destino)
    camino = location.pathname
  }

  function pedirIngreso() {
    if (publica) return
    const volver = camino === '/' ? '' : `?volver=${encodeURIComponent(camino + location.search)}`
    location.replace(`/entrar${volver}`)
  }
  $effect(() => {
    addEventListener('sin-sesion', pedirIngreso)
    return () => removeEventListener('sin-sesion', pedirIngreso)
  })
</script>

<svelte:window onpopstate={() => (camino = location.pathname)} />

{#if camino === '/entrar'}
  <Entrar />
{:else if camino === '/invitacion'}
  <Invitacion />
{:else}
  {#await yo}
    <main aria-busy="true"></main>
  {:then quien}
    {#if quien && camino === '/'}
      <Inicio yo={quien} {navegar} />
    {:else if quien}
      <Marco {modulos} {paginas} {camino} {navegar}>
        {#snippet cuenta()}
          {#if quien.empresas.length > 1}<a href="/">Cambiar de empresa</a>{/if}
          <Boton onclick={salir}>Salir</Boton>
        {/snippet}
      </Marco>
    {/if}
  {:catch e}
    {#if comoError(e).estado !== 401}<Aviso tipo="error">{comoError(e).message}</Aviso>{/if}
  {/await}
{/if}
