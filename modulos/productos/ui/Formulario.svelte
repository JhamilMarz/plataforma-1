<!-- Crea un producto en /nuevo o lo modifica en /:id. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, ErrorApi, comoError, type ContextoModulo } from '@plataforma/ui'
  import type { DatosProducto, Producto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id)

  let datos = $state<DatosProducto>({ sku: '', nombre: '', precio: '' })
  let listo = $state(false)
  let guardando = $state(false)
  let error = $state<ErrorApi>()

  $effect(() => {
    if (!id) {
      listo = true
      return
    }
    m.api.get<Producto>(`/${id}`).then(
      ({ sku, nombre, precio }) => {
        datos = { sku, nombre, precio }
        listo = true
      },
      (e) => (error = comoError(e)),
    )
  })

  async function guardar(e: SubmitEvent) {
    e.preventDefault()
    guardando = true
    error = undefined
    try {
      await (id ? m.api.put(`/${id}`, datos) : m.api.post('/', datos))
      m.ir('/')
    } catch (e) {
      error = comoError(e)
    } finally {
      guardando = false
    }
  }
</script>

<Cabecera titulo={id ? 'Modificar producto' : 'Nuevo producto'} />

{#if error}<Aviso tipo="error">{error.message}</Aviso>{/if}
{#if listo}
  <form onsubmit={guardar} novalidate>
    <Campo etiqueta="SKU" bind:valor={datos.sku} error={error?.campos.sku} ayuda="Código propio, sin repetir." autocomplete="off" />
    <Campo etiqueta="Nombre" bind:valor={datos.nombre} error={error?.campos.nombre} autocomplete="off" />
    <Campo etiqueta="Precio" bind:valor={datos.precio} error={error?.campos.precio} inputmode="decimal" autocomplete="off" />
    <div>
      <Boton tono="principal" type="submit" disabled={guardando}>Guardar</Boton>
      <Boton href={m.enlace('/')}>Cancelar</Boton>
    </div>
  </form>
{/if}

<style>
  form { display: grid; gap: var(--e4); max-width: 28rem; }
  div { display: flex; gap: var(--e2); }
</style>
