<script lang="ts">
  import { Aviso, Boton, comoError, crearApi } from '@plataforma/ui'
  import Tarjeta from './Tarjeta.svelte'
  import { api } from './api.ts'

  const avisos: Record<string, string> = {
    sin_cuenta: 'Esa cuenta no tiene acceso. Pide una invitación a quien administra tu empresa.',
    cancelado: 'No se completó el ingreso. Intenta de nuevo.',
    reintentar: 'El ingreso venció o se abrió en otra pestaña. Intenta de nuevo.',
  }
  const consulta = new URLSearchParams(location.search)
  const aviso = avisos[consulta.get('aviso') ?? '']
  const volver = consulta.get('volver') ?? ''

  function enlace(metodo: string) {
    const q = new URLSearchParams({ ...(metodo && { metodo }), ...(volver && { volver }) })
    return `/auth/entrar${q.size ? `?${q}` : ''}`
  }

  let opciones = $state({ google: false, demo: false })
  let error = $state(aviso ?? '')
  // Si falla, queda el ingreso con correo, que siempre está.
  api.get<typeof opciones>('/opciones').then((o) => (opciones = o), () => {})

  async function demo() {
    try {
      const { url } = await crearApi('/auth').post<{ url: string }>('/demo', {})
      location.assign(url)
    } catch (e) {
      error = comoError(e).message
    }
  }
</script>

<Tarjeta titulo="Entrar">
  {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
  <Boton tono="principal" href={enlace('')}>Entrar con correo</Boton>
  {#if opciones.google}<Boton href={enlace('google')}>Entrar con Google</Boton>{/if}
  {#if opciones.demo}<Boton onclick={demo}>Probar la demo</Boton>{/if}
  <p>Las cuentas se crean por invitación.</p>
</Tarjeta>

<style>
  p { margin: 0; color: var(--texto-suave); font-size: 0.875rem; }
</style>
