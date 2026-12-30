<!-- Formulario de ajustes: con enLinea, la etiqueta va a la izquierda en pantallas anchas. SeleccionBuscable busca en una lista larga, propia o del servidor. -->
<script lang="ts">
  import { Campo, Formulario, SeleccionBuscable, crearFormulario, notificar, requerido } from '@plataforma/ui'

  const ciudades = ['La Paz', 'El Alto', 'Cochabamba', 'Santa Cruz de la Sierra', 'Oruro', 'Potosí', 'Sucre', 'Tarija', 'Trinidad', 'Cobija']
  const f = crearFormulario({ nombre: 'Comercial Andina', ciudad: 'c0', cliente: '' }, {
    nombre: [requerido()], ciudad: [requerido()], cliente: [requerido('Elige un cliente.')],
  }, async () => notificar('Ajustes guardados'))

  // En un módulo: async (q) => (await m.api.get<Pagina<Cliente>>('/clientes', { q })).items.map(...)
  async function buscarCliente(q: string) {
    await new Promise((r) => setTimeout(r, 300))
    return ['Ana Rojas', 'Luis Mamani', 'Carla Suárez'].filter((n) => n.toLowerCase().includes(q.toLowerCase())).map((texto, i) => ({ id: texto, texto, detalle: `Código ${i + 1}` }))
  }
</script>

<Formulario {f} enLinea>
  <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} />
  <SeleccionBuscable etiqueta="Ciudad" obligatorio bind:valor={f.valores.ciudad} error={f.errores.ciudad} opciones={ciudades.map((texto, i) => ({ id: `c${i}`, texto }))} />
  <SeleccionBuscable etiqueta="Cliente principal" obligatorio bind:valor={f.valores.cliente} error={f.errores.cliente} buscar={buscarCliente} />
</Formulario>
