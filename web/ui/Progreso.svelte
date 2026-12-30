<!-- Avance de algo con un final conocido, o uso de un límite. -->
<script lang="ts">
  let { etiqueta, valor, maximo = 100, texto, alerta = false }: { etiqueta: string; valor: number; maximo?: number; /** Sin texto muestra el porcentaje. */ texto?: string; /** Cerca del límite: cambia de color. */ alerta?: boolean } = $props()
  const id = $props.id()
</script>

<div>
  <label for={id}>{etiqueta}</label><span>{texto ?? `${Math.round((valor / maximo) * 100)} %`}</span>
  <progress class={{ alerta }} {id} max={maximo} value={valor}></progress>
</div>

<style>
  div { display: grid; grid-template-columns: 1fr auto; gap: var(--e1) var(--e3); }
  span { color: var(--texto-suave); font-variant-numeric: tabular-nums; }
  progress { grid-column: 1 / -1; width: 100%; height: 0.5rem; appearance: none; border: 0; border-radius: 1rem; overflow: hidden; background: var(--borde); }
  progress::-webkit-progress-bar { background: var(--borde); }
  progress::-webkit-progress-value { background: var(--acento); border-radius: 1rem; }
  progress::-moz-progress-bar { background: var(--acento); border-radius: 1rem; }
  .alerta::-webkit-progress-value { background: var(--alerta); }
  .alerta::-moz-progress-bar { background: var(--alerta); }
</style>
