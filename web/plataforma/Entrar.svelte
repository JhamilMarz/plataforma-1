<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import Tarjeta from './Tarjeta.svelte'
  import { api } from './api.ts'

  const avisos: Record<string, string> = {
    sin_cuenta: 'Esa cuenta no tiene acceso. Pide una invitación a quien administra tu empresa, o registra la tuya.',
    limite_demos: 'Ya registraste el máximo de empresas en demo. Entra a una de ellas y pide un plan.',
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

  let opciones = $state({ google: false, registro: false })
  // Si falla, queda el ingreso con correo, que siempre está.
  api.get<typeof opciones>('/opciones').then((o) => (opciones = o), () => {})
</script>

<Tarjeta titulo="Entrar">
  {#if aviso}<Aviso tipo="error">{aviso}</Aviso>{/if}
  <Boton tono="principal" href={enlace('')}>Entrar con correo</Boton>
  {#if opciones.google}<Boton href={enlace('google')}>Entrar con Google</Boton>{/if}
  {#if opciones.registro}
    <p>¿Tu empresa es nueva aquí? <a href="/registro">Regístrala y pruébala gratis</a></p>
  {:else}
    <p>Las cuentas se crean por invitación.</p>
  {/if}
</Tarjeta>

<style>
  p { margin: 0; color: var(--texto-suave); font-size: 0.875rem; }
</style>
