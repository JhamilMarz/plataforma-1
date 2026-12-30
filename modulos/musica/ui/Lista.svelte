<script lang="ts">
  import { Confirmar, Vacio, notificar, type ContextoModulo } from '@plataforma/ui'
  import EditarLista from './EditarLista.svelte'
  import Ficha from './Ficha.svelte'
  import Pantalla from './Pantalla.svelte'
  import { biblioteca } from './biblioteca.svelte.ts'
  let { m }: { m: ContextoModulo } = $props()
  let editar = $state(false)
  let eliminar = $state(false)
  const lista = $derived(biblioteca.listas.find((l) => l.id === m.params.id))
  const canciones = $derived(biblioteca.buscar(lista?.canciones ?? []))

  async function borrar() {
    const { id, nombre } = lista!
    await biblioteca.eliminarLista(id)
    notificar(`Se eliminó «${nombre}»`)
    m.ir('/listas')
  }
</script>

<Pantalla {m} siempre>
  {#if lista}
    <Ficha
      tipo="Lista tuya" titulo={lista.nombre} detalle={lista.descripcion} portada={canciones.find((c) => c.portada)?.portada} icono="cola"
      ruta="/listas/{lista.id}" {canciones} {lista}
      opciones={[{ texto: 'Cambiar nombre', alElegir: () => (editar = true) }, { texto: 'Eliminar lista', peligro: true, alElegir: () => (eliminar = true) }]}
    />
    {#if canciones.length === 0}<Vacio icono="musica" titulo="Esta lista está vacía" detalle="En los tres puntos de una canción, elige «Agregar a una lista»." accion={{ texto: 'Ver canciones', href: m.enlace('/canciones') }} />{/if}
  {:else}<Vacio icono="cola" titulo="Esta lista ya no está" accion={{ texto: 'Ver tus listas', href: m.enlace('/listas') }} />{/if}
</Pantalla>
{#if editar && lista}<EditarLista {lista} alCerrar={() => (editar = false)} />{/if}
{#if eliminar && lista}<Confirmar titulo="¿Eliminar esta lista?" detalle="Se borrará «{lista.nombre}». Las canciones seguirán en la biblioteca." accion="Eliminar" alConfirmar={borrar} alCerrar={() => (eliminar = false)} />{/if}
