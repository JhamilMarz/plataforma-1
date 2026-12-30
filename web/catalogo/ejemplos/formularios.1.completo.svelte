<!-- Formulario con validación: las reglas van en crearFormulario. Los errores salen al guardar y se corrigen al escribir. Los que manda el servidor aparecen en el mismo lugar: prueba con el SKU CAF-1. -->
<script lang="ts">
  import { Area, Campo, ErrorApi, Fecha, Formulario, Seleccion, correo, crearFormulario, entreFechas, hoy, largo, notificar, numero, requerido } from '@plataforma/ui'

  const f = crearFormulario({ sku: '', precio: '', categoria: '', vence: '', correo: '', notas: '' }, {
    sku: [requerido(), largo(1, 40)],
    precio: [requerido('Escribe el precio.'), numero({ min: 0 })],
    categoria: [requerido('Elige una categoría.')],
    vence: [entreFechas(hoy(), '', 'Elige una fecha desde hoy.')],
    correo: [correo()],
    notas: [largo(0, 200)],
  }, async (datos) => {
    // En un módulo: await m.api.post('/', datos)
    if (datos.sku === 'CAF-1') throw new ErrorApi(422, 'datos_invalidos', 'Revisa los datos marcados.', { sku: 'Ya existe un producto con este SKU.' })
    notificar('Producto guardado')
  })
</script>

<Formulario {f} cancelar="#formularios">
  <Campo etiqueta="SKU" obligatorio bind:valor={f.valores.sku} error={f.errores.sku} ayuda="Código propio, sin repetir." autocomplete="off" />
  <Campo etiqueta="Precio" obligatorio prefijo="Bs" inputmode="decimal" bind:valor={f.valores.precio} error={f.errores.precio} />
  <Seleccion etiqueta="Categoría" obligatorio bind:valor={f.valores.categoria} error={f.errores.categoria} opciones={[{ id: 'cafe', texto: 'Café' }, { id: 'te', texto: 'Té' }]} />
  <Fecha etiqueta="Vence" bind:valor={f.valores.vence} error={f.errores.vence} min={hoy()} />
  <Campo etiqueta="Correo del proveedor" type="email" bind:valor={f.valores.correo} error={f.errores.correo} />
  <Area etiqueta="Notas" bind:valor={f.valores.notas} error={f.errores.notas} />
</Formulario>
