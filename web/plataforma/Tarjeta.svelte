<!-- Página con un solo asunto, para lo que se ve antes de entrar. -->
<script lang="ts">
  import type { Snippet } from 'svelte'
  import { Icono } from '@plataforma/ui'
  let { titulo, children }: { titulo: string; children: Snippet } = $props()
</script>

<div class="pagina">
  <header>
    <a class="marca" href="/"><Icono nombre="sol" medida={24} />Sol Nacional</a>
    <p>Una sola cuenta para todas tus empresas.</p>
  </header>
  <main>
    <h1>{titulo}</h1>
    {@render children()}
  </main>
</div>

<style>
  .pagina { display: grid; grid-template-columns: 5fr 6fr; min-height: 100dvh; }
  header { display: flex; flex-direction: column; justify-content: space-between; gap: var(--e6); padding: var(--e6); background: var(--menu); color: var(--sobre-menu); }
  .marca { align-self: start; color: inherit; text-decoration: none; font-weight: 700; display: flex; align-items: center; gap: var(--e3); font-size: 1.125rem; }
  header p { max-width: 20rem; margin: 0; font-size: 1.625rem; line-height: 1.2; font-weight: 650; }
  main { display: grid; align-content: center; justify-self: center; gap: var(--e4); width: min(22.5rem, 100% - 2rem); padding-block: var(--e6); }
  h1 { font-size: 1.5rem; }
  @media (max-width: 767px) {
    .pagina { grid-template-columns: 1fr; grid-template-rows: auto 1fr; }
    header { padding: var(--e5) var(--e4); }
    main { align-content: start; }
  }
</style>
