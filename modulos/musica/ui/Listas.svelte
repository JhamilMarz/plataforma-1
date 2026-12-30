<script lang="ts">
  import { Boton, Icono, Vacio, type ContextoModulo } from '@plataforma/ui'
  import EditarLista from './EditarLista.svelte'
  import Pantalla from './Pantalla.svelte'
  import Tarjetas from './Tarjetas.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  import { deLista } from './tarjetas.ts'
  let { m }: { m: ContextoModulo } = $props()
  let nueva = $state(false)
</script>

<Pantalla {m} titulo="Tus listas" siempre>
  {#snippet acciones()}<Boton tono="principal" onclick={() => (nueva = true)}><Icono nombre="mas" medida={18} /><span>Nueva lista</span></Boton>{/snippet}
  {#if biblioteca.listas.length > 0}<Tarjetas tarjetas={biblioteca.listas.map(deLista)} />
  {:else}<Vacio icono="cola" titulo="Crea tu primera lista" detalle="Junta canciones para un viaje, para trabajar o para lo que quieras. Solo tú ves tus listas." />{/if}
</Pantalla>
{#if nueva}<EditarLista alCerrar={() => (nueva = false)} alGuardar={(l) => m.ir(`/listas/${l.id}`)} />{/if}

<style>
  span { margin-left: var(--e2); }
</style>
