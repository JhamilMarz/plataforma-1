<!-- Modo aislado: el marco común más una barra para cambiar de empresa y de
     persona simulada. -->
<script lang="ts">
  import modulo from '@modulo'
  import { Aviso, comoError, crearApi } from '@plataforma/ui'
  import Marco from '../marco/Marco.svelte'
  import { leerUrl } from '../marco/rutas.ts'

  interface Estado {
    modulo: string
    empresas: { slug: string; nombre: string }[]
    personas: { id: string; rol: string }[]
    persona: string
  }
  const devkit = crearApi('/devkit')
  let estado = $state<Estado>()
  let error = $state('')
  let camino = $state(location.pathname)
  // Cambia con cada persona, para volver a pedir permisos y datos.
  let vuelta = $state(0)
  const empresa = $derived(leerUrl(camino)?.empresa)

  function navegar(destino: string, reemplazar = false) {
    history[reemplazar ? 'replaceState' : 'pushState'](null, '', destino)
    camino = location.pathname
  }
  const inicio = (slug: string) => `/t/${slug}/m/${modulo.id}`

  devkit.get<Estado>('/estado').then(
    (e) => {
      estado = e
      if (camino === '/') {
        history.replaceState(null, '', inicio(e.empresas[0]!.slug))
        camino = location.pathname
      }
    },
    (e) => (error = comoError(e).message),
  )

  async function cambiarPersona(id: string) {
    try {
      await devkit.post(`/persona/${id}`, {})
      estado!.persona = id
      vuelta++
    } catch (e) {
      error = comoError(e).message
    }
  }
</script>

<svelte:window onpopstate={() => (camino = location.pathname)} />

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if estado}
  <div class="barra" role="region" aria-label="Identidad simulada">
    <strong>Identidad simulada</strong>
    <label>Empresa
      <select value={empresa} onchange={(e) => navegar(inicio(e.currentTarget.value))}>
        {#each estado.empresas as e (e.slug)}<option value={e.slug}>{e.nombre}</option>{/each}
      </select>
    </label>
    <label>Rol
      <select value={estado.persona} onchange={(e) => cambiarPersona(e.currentTarget.value)}>
        {#each estado.personas as p (p.id)}<option value={p.id}>{p.rol}</option>{/each}
      </select>
    </label>
  </div>
  {#key vuelta}<Marco modulos={{ [modulo.id]: async () => ({ default: modulo }) }} {camino} {navegar} />{/key}
{/if}

<style>
  .barra {
    display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2) var(--e5);
    padding: var(--e2) var(--e5); background: var(--menu-fuerte); color: var(--sobre-menu); font-size: 0.875rem;
  }
  label { display: flex; align-items: center; gap: var(--e2); }
  select { background: var(--superficie); color: var(--texto); border: 0; border-radius: var(--radio); padding: var(--e1) var(--e2); }
</style>
