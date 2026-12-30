<!-- Encender o apagar algo que se aplica al instante. En un formulario que se
     guarda, usa Opciones. -->
<script lang="ts">
  let { etiqueta, valor = $bindable(), ayuda, disabled, alCambiar }: { etiqueta: string; valor: boolean; ayuda?: string; disabled?: boolean; alCambiar?: (valor: boolean) => void } = $props()
</script>

<label>
  <span>{etiqueta}{#if ayuda}<small>{ayuda}</small>{/if}</span>
  <input type="checkbox" role="switch" bind:checked={valor} {disabled} onchange={() => alCambiar?.(valor)} />
</label>

<style>
  label { display: flex; align-items: center; justify-content: space-between; gap: var(--e4); min-height: var(--control); cursor: pointer; }
  small { display: block; color: var(--texto-suave); }
  input { position: relative; flex: none; width: 2.5rem; height: 1.5rem; margin: 0; appearance: none; border-radius: 1rem; background: var(--borde-control); cursor: pointer; transition: background 0.15s; }
  input::before { content: ''; position: absolute; top: 3px; left: 3px; width: 1.125rem; height: 1.125rem; border-radius: 50%; background: var(--superficie); transition: translate 0.15s; }
  input:checked { background: var(--acento); }
  input:checked::before { translate: 1rem; }
  input:disabled { opacity: 0.5; cursor: default; }
  @media (prefers-reduced-motion: reduce) { input, input::before { transition: none; } }
</style>
