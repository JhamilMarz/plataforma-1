<!-- Crear una lista, o cambiar una. -->
<script lang="ts">
  import { Area, Campo, Ventana } from '@plataforma/ui'
  import { biblioteca } from './biblioteca.svelte.ts'
  import type { Lista } from './tipos.gen.ts'
  let { lista, canciones = [], alCerrar, alGuardar }: { lista?: Lista; /** Para una nueva: con qué empieza. */ canciones?: string[]; alCerrar: () => void; alGuardar?: (l: Lista) => void } = $props()
  // svelte-ignore state_referenced_locally
  let d = $state({ nombre: lista?.nombre ?? '', descripcion: lista?.descripcion ?? '' })

  async function guardar() {
    if (lista) await biblioteca.cambiarLista(lista.id, d)
    else {
      const nueva = await biblioteca.crearLista(d, canciones)
      alGuardar?.(nueva)
    }
    alCerrar()
  }
</script>

<Ventana titulo={lista ? 'Cambiar lista' : 'Nueva lista'} accion={lista ? 'Guardar' : 'Crear'} alGuardar={guardar} {alCerrar}>
  {#snippet children(errores)}
    <Campo etiqueta="Nombre" obligatorio bind:valor={d.nombre} error={errores.nombre} maxlength={100} autocomplete="off" />
    <Area etiqueta="Descripción" bind:valor={d.descripcion} error={errores.descripcion} />
  {/snippet}
</Ventana>
