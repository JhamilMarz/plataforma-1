<!-- Elegir empresa. Con una sola, entra directo. -->
<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import { salir, type Yo } from './api.ts'
  let { yo, navegar }: { yo: Yo; navegar: (camino: string, reemplazar?: boolean) => void } = $props()

  // Desde el menú de la cuenta se llega aquí para ver la lista aunque haya una sola.
  const elegir = new URLSearchParams(location.search).has('elegir')

  $effect(() => {
    if (yo.empresas.length === 1 && !yo.super_admin && !elegir) navegar(`/t/${yo.empresas[0]!.slug}`, true)
  })
</script>

<main>
  <h1>Hola, {yo.nombre}</h1>
  {#if yo.super_admin === 'falta_codigo'}
    <Aviso>Para administrar la plataforma, entra con tu segundo factor: tu passkey o tu código de verificación.</Aviso>
    <div><Boton tono="principal" href="/auth/entrar?metodo=codigo">Entrar de nuevo</Boton></div>
  {/if}
  {#if yo.super_admin === 'activo'}
    <div><Boton tono="principal" href="/admin">Administrar la plataforma</Boton></div>
  {/if}
  {#if yo.empresas.length > 0}
    <h2>Tus empresas</h2>
    <ul>
      {#each yo.empresas as e (e.slug)}<li><Boton href="/t/{e.slug}">{e.nombre}</Boton></li>{/each}
    </ul>
  {:else if !yo.super_admin}
    <Aviso>Todavía no perteneces a ninguna empresa.</Aviso>
  {/if}
  {#if yo.registro}<div><Boton href="/registro">Registrar una empresa</Boton></div>{/if}
  <div><Boton onclick={salir}>Salir</Boton></div>
</main>

<style>
  main { display: grid; gap: var(--e4); max-width: 40rem; margin: 0 auto; padding: var(--e6) var(--e5); }
  h2 { margin: 0; font-size: 1rem; }
  ul { display: flex; flex-wrap: wrap; gap: var(--e2); margin: 0; padding: 0; list-style: none; }
</style>
