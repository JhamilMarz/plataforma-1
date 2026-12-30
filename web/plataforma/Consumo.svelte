<!-- Cuánto usa una empresa de lo que permite su plan. -->
<script lang="ts">
  import { Progreso } from '@plataforma/ui'
  import { AVISO, cantidad, medidas, porcentaje, type Medida } from './planes.ts'
  let { uso }: { uso: Medida[] } = $props()
  const texto = (id: string) => medidas.find((m) => m.id === id)!.texto
</script>

<div>
  {#each uso as m (m.id)}
    {#if m.limite === null}
      <p>{texto(m.id)}<span>{cantidad(m.id, m.usado)}, sin límite</span></p>
    {:else}
      <Progreso etiqueta={texto(m.id)} valor={m.usado} maximo={m.limite} alerta={porcentaje(m) >= AVISO}
        texto="{cantidad(m.id, m.usado)} de {cantidad(m.id, m.limite)} · {porcentaje(m)} %" />
    {/if}
  {/each}
</div>

<style>
  div { display: grid; gap: var(--e4); }
  p { display: flex; justify-content: space-between; gap: var(--e3); margin: 0; }
  span { color: var(--texto-suave); font-variant-numeric: tabular-nums; }
</style>
