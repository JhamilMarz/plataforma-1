<!-- Elegir una de pocas opciones, todas a la vista. -->
<script lang="ts">
  let { titulo, opciones, valor = $bindable(), error }: {
    titulo: string
    opciones: { id: string; texto: string; detalle?: string }[]
    valor: string
    error?: string
  } = $props()
  const nombre = $props.id()
</script>

<fieldset data-error={error ? '' : undefined}>
  <legend>{titulo}</legend>
  {#each opciones as o (o.id)}
    <label><input type="radio" name={nombre} value={o.id} bind:group={valor} /><span>{o.texto}{#if o.detalle}<small>{o.detalle}</small>{/if}</span></label>
  {/each}
  {#if error}<p role="alert">{error}</p>{/if}
</fieldset>

<style>
  fieldset { display: grid; gap: var(--e2); margin: 0; padding: 0; border: 0; min-width: 0; }
  legend { padding: 0 0 var(--e1); font-weight: 550; }
  label { display: flex; align-items: baseline; gap: var(--e2); }
  input { accent-color: var(--acento); width: 1.125rem; height: 1.125rem; flex: none; margin: 0; align-self: start; margin-top: 0.125rem; }
  small { display: block; color: var(--texto-suave); }
  p { margin: 0; color: var(--peligro); font-size: 0.875rem; }
</style>
