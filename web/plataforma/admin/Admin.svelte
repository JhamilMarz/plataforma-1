<!-- Panel del super admin. -->
<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import Armazon, { type Seccion } from '../../marco/Armazon.svelte'
  import { alPulsar } from '../../marco/rutas.ts'
  import { salir, type Yo } from '../api.ts'
  import Actividad from './Actividad.svelte'
  import Empresas from './Empresas.svelte'
  import Personas from './Personas.svelte'
  import Planes from './Planes.svelte'

  let { yo, camino, navegar }: { yo: Yo; camino: string; navegar: (camino: string) => void } = $props()

  const paginas = [
    { ruta: '/admin', texto: 'Empresas', icono: 'empresa', pantalla: Empresas },
    { ruta: '/admin/planes', texto: 'Planes', icono: 'plan', pantalla: Planes },
    { ruta: '/admin/personas', texto: 'Personas', icono: 'personas', pantalla: Personas },
    { ruta: '/admin/actividad', texto: 'Actividad', icono: 'actividad', pantalla: Actividad },
  ] as const
  const secciones: Seccion[] = paginas.map((p) => ({ texto: p.texto, icono: p.icono, entradas: [{ texto: p.texto, href: p.ruta }] }))
  const actual = $derived(paginas.find((p) => p.ruta === camino))
</script>

<svelte:document onclick={(e) => alPulsar(e, navegar)} />

{#if yo.super_admin !== 'activo'}
  <main>
    {#if yo.super_admin}
      <Aviso>Para administrar la plataforma, entra con tu segundo factor: tu passkey o tu código de verificación.</Aviso>
      <p><Boton tono="principal" href="/auth/entrar?metodo=codigo&volver=/admin">Entrar de nuevo</Boton></p>
    {:else}
      <Aviso tipo="error">Esta página no existe.</Aviso>
    {/if}
  </main>
{:else}
  <Armazon titulo="Administración" etiqueta="Administración" {secciones} {camino} usuario={yo.nombre} cuenta={[
    ...(yo.empresas.length > 0 ? [{ texto: 'Mis empresas', href: '/' }] : []),
    { texto: 'Salir', alElegir: salir },
  ]}>
    {#if actual}<actual.pantalla />{:else}<Aviso tipo="error">Esta página no existe.</Aviso>{/if}
  </Armazon>
{/if}

<style>
  main { max-width: 40rem; margin: 0 auto; padding: var(--e5); }
</style>
