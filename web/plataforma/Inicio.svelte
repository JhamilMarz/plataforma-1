<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import { salir, type Yo } from './api.ts'
  let { yo }: { yo: Yo } = $props()
</script>

<main>
  <h1>Hola, {yo.nombre}</h1>
  {#if yo.super_admin === 'falta_codigo'}
    <Aviso>Para administrar la plataforma, entra con tu contraseña y tu código de verificación.</Aviso>
    <div><Boton tono="principal" href="/auth/entrar?metodo=codigo">Entrar con código</Boton></div>
  {/if}
  <Aviso>Todavía no perteneces a ninguna empresa.</Aviso>
  <div><Boton onclick={salir}>Salir</Boton></div>
</main>

<style>
  main { display: grid; gap: var(--e4); max-width: 40rem; margin: 0 auto; padding: var(--e6) var(--e5); }
</style>
