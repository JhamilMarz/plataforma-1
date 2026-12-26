<!-- Crea un producto en /nuevo o lo modifica en /:id. -->
<script lang="ts">
  import { Aviso, Cabecera, Campo, Formulario, comoError, crearFormulario, largo, numero, requerido, type ContextoModulo } from '@plataforma/ui'
  import type { DatosProducto, Producto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id)

  const f = crearFormulario<Datos>({ sku: '', nombre: '', precio: '' }, {
    sku: [requerido(), largo(1, 40)],
    nombre: [requerido(), largo(1, 200)],
    precio: [requerido(), numero({ min: 0 })],
  }, async (datos) => {
    await (id ? m.api.put(`/${id}`, datos) : m.api.post('/', datos))
    m.ir('/')
  })
  type Datos = Pick<DatosProducto, 'sku' | 'nombre' | 'precio'>

  let listo = $state(false)
  let error = $state('')
  $effect(() => {
    if (!id) {
      listo = true
      return
    }
    m.api.get<Producto>(`/${id}`).then(
      ({ sku, nombre, precio }) => {
        f.valores = { sku, nombre, precio }
        listo = true
      },
      (e) => (error = comoError(e).message),
    )
  })
</script>

<Cabecera titulo={id ? 'Modificar producto' : 'Nuevo producto'} />

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if listo}
  <Formulario {f} cancelar={m.enlace('/')}>
    <Campo etiqueta="SKU" obligatorio bind:valor={f.valores.sku} error={f.errores.sku} ayuda="Código propio, sin repetir." autocomplete="off" />
    <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" />
    <Campo etiqueta="Precio" obligatorio bind:valor={f.valores.precio} error={f.errores.precio} inputmode="decimal" autocomplete="off" />
  </Formulario>
{/if}
