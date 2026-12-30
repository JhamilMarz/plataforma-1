<!-- Lista de casillas: elige varias. -->
<script lang="ts">
  let { titulo, opciones, elegidas = $bindable(), error }: {
    titulo: string
    opciones: { id: string; texto: string }[]
    elegidas: string[]
    error?: string
  } = $props()

  // Sin bind:group, que borraría lo elegido en otra lista que comparte `elegidas`.
  const cambiar = (id: string, marcada: boolean) =>
    (elegidas = marcada ? [...elegidas, id] : elegidas.filter((e) => e !== id))
</script>

<fieldset data-error={error ? '' : undefined}>
  <legend>{titulo}</legend>
  {#each opciones as o (o.id)}
    <label><input type="checkbox" value={o.id} bind:checked={() => elegidas.includes(o.id), (v) => cambiar(o.id, v)} /> {o.texto}</label>
  {/each}
  {#if error}<p role="alert">{error}</p>{/if}
</fieldset>

<style>
  fieldset { display: grid; gap: var(--e2); margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0 0 var(--e1); font-weight: 550; }
  label { display: flex; align-items: center; gap: var(--e2); }
  input { flex: none; accent-color: var(--acento); width: 1.125rem; height: 1.125rem; }
  p { margin: 0; color: var(--peligro); font-size: 0.875rem; }
</style>
