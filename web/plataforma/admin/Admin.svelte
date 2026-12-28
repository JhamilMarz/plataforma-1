<!-- Panel del super admin. -->
<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import Encabezado from '../../marco/Encabezado.svelte'
  import { alPulsar } from '../../marco/rutas.ts'
  import { salir, type Yo } from '../api.ts'
  import Actividad from './Actividad.svelte'
  import Empresas from './Empresas.svelte'
  import Personas from './Personas.svelte'

  let { yo, camino, navegar }: { yo: Yo; camino: string; navegar: (camino: string) => void } = $props()

  const paginas = [
    { ruta: '/admin', texto: 'Empresas', pantalla: Empresas },
    { ruta: '/admin/personas', texto: 'Personas', pantalla: Personas },
    { ruta: '/admin/actividad', texto: 'Actividad', pantalla: Actividad },
  ]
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
  <Encabezado titulo="Plataforma" etiqueta="Administración">
    {#each paginas as p (p.ruta)}
      <a href={p.ruta} aria-current={p === actual ? 'page' : undefined}>{p.texto}</a>
    {/each}
    {#snippet final()}
      <span>{yo.nombre}</span>
      {#if yo.empresas.length > 0}<a href="/">Mis empresas</a>{/if}
      <Boton onclick={salir}>Salir</Boton>
    {/snippet}
  </Encabezado>
  <main>
    {#if actual}<actual.pantalla />{:else}<Aviso tipo="error">Esta página no existe.</Aviso>{/if}
  </main>
{/if}

<style>
  main { max-width: 72rem; margin: 0 auto; padding: var(--e5); }
</style>
