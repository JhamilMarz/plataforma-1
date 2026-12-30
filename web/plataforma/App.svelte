<!-- La plataforma: entrar, aceptar una invitación, elegir empresa y trabajar
     en ella. -->
<script lang="ts">
  import { Aviso, comoError } from '@plataforma/ui'
  import Marco, { type PaginaPropia } from '../marco/Marco.svelte'
  import Empresa from './Empresa.svelte'
  import Entrar from './Entrar.svelte'
  import Equipo from './Equipo.svelte'
  import Inicio from './Inicio.svelte'
  import Invitacion from './Invitacion.svelte'
  import Registro from './Registro.svelte'
  import { api, salir, type Yo } from './api.ts'
  import { leerUrl } from '../marco/rutas.ts'
  import { modulos } from './modulos.gen.ts'

  const paginas: Record<string, PaginaPropia> = {
    equipo: { texto: 'Equipo', icono: 'personas', permiso: 'plataforma.equipo', pantalla: Equipo },
    empresa: { texto: 'Empresa', icono: 'empresa', permiso: 'plataforma.empresa', pantalla: Empresa },
  }
  let camino = $state(location.pathname)
  const slug = $derived(leerUrl(camino)?.empresa)
  const publica = $derived(camino === '/entrar' || camino === '/invitacion' || camino === '/registro')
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
{:else if camino === '/registro'}
  <Registro />
{:else}
  {#await yo}
    <main aria-busy="true"></main>
  {:then quien}
    {#if quien && camino === '/'}
      <Inicio yo={quien} {navegar} />
    {:else if quien && /^\/admin(\/|$)/.test(camino)}
      {#await import('./admin/Admin.svelte') then { default: Admin }}
        <Admin yo={quien} {camino} {navegar} />
      {:catch}
        <Aviso tipo="error">No se pudo abrir esta parte. Recarga la página.</Aviso>
      {/await}
    {:else if quien}
      <Marco {modulos} {paginas} {camino} {navegar}
        avisos={quien.soporte.some((e) => e.slug === slug) ? ['Solo lectura'] : []}
        cambios={quien.empresas.filter((e) => e.slug !== slug).map((e) => ({ texto: e.nombre, href: `/t/${e.slug}` }))}
        cuenta={[
          ...(quien.super_admin === 'activo' ? [{ texto: 'Administración', href: '/admin' }] : []),
          { texto: 'Mis empresas', href: '/?elegir' },
          { texto: 'Salir', alElegir: salir },
        ]}
      />
    {/if}
  {:catch e}
    {#if comoError(e).estado !== 401}<Aviso tipo="error">{comoError(e).message}</Aviso>{/if}
  {/await}
{/if}
