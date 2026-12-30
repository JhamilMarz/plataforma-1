<!-- Pide el motivo antes de anular o cancelar algo que no se borra. -->
<script lang="ts">
  import { Campo, Ventana, crearFormulario, largo, requerido } from '@plataforma/ui'
  let { titulo, detalle, accion = 'Anular', sugeridos = [], obligatorio = true, alAnular, alCerrar }: {
    titulo: string
    detalle: string
    accion?: string
    /** Motivos comunes, que se eligen con un toque. */
    sugeridos?: string[]
    obligatorio?: boolean
    alAnular: (motivo: string) => Promise<void>
    alCerrar: () => void
  } = $props()
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({ motivo: '' }, { motivo: [...(obligatorio ? [requerido('Escribe o elige el motivo.')] : []), largo(0, 200)] }, (d) => alAnular(d.motivo))
</script>

<Ventana {titulo} {accion} {f} {alCerrar}>
  <p>{detalle}</p>
  {#if sugeridos.length > 0}
    <div role="group" aria-label="Motivos comunes">
      {#each sugeridos as s (s)}<button type="button" aria-pressed={f.valores.motivo === s} onclick={() => (f.valores.motivo = s)}>{s}</button>{/each}
    </div>
  {/if}
  <Campo etiqueta="Motivo" {obligatorio} autocomplete="off" bind:valor={f.valores.motivo} error={f.errores.motivo} />
</Ventana>

<style>
  p { margin: 0; color: var(--texto-suave); }
  div { display: flex; flex-wrap: wrap; gap: var(--e2); }
  button { min-height: 2.25rem; padding: 0 var(--e3); border: 1px solid var(--borde); border-radius: 1.5rem; background: var(--superficie); cursor: pointer; }
  button[aria-pressed='true'] { border-color: var(--acento); color: var(--acento); font-weight: 600; }
</style>
