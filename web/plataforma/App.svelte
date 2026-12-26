<!-- La plataforma: entrar, aceptar una invitación y la página de inicio. -->
<script lang="ts">
  import { Aviso, comoError } from '@plataforma/ui'
  import Entrar from './Entrar.svelte'
  import Inicio from './Inicio.svelte'
  import Invitacion from './Invitacion.svelte'
  import { api, type Yo } from './api.ts'

  const camino = location.pathname

  async function quienSoy(): Promise<Yo | null> {
    try {
      return await api.get<Yo>('/yo')
    } catch (e) {
      if (comoError(e).estado !== 401) throw e
      const volver = camino === '/' ? '' : `?volver=${encodeURIComponent(camino + location.search)}`
      location.replace(`/entrar${volver}`)
      return null
    }
  }
</script>

{#if camino === '/entrar'}
  <Entrar />
{:else if camino === '/invitacion'}
  <Invitacion />
{:else}
  {#await quienSoy()}
    <main aria-busy="true"></main>
  {:then yo}
    {#if yo}<Inicio {yo} />{/if}
  {:catch e}
    <Aviso tipo="error">{comoError(e).message}</Aviso>
  {/await}
{/if}
