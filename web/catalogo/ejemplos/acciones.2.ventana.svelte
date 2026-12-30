<!-- Ventana: un formulario corto sin salir de la pantalla. Con lado ocupa el costado, para formularios largos. -->
<script lang="ts">
  import { Boton, Campo, Fecha, Ventana, crearFormulario, notificar, requerido } from '@plataforma/ui'
  let abierta = $state<'centro' | 'lado' | null>(null)
  const f = crearFormulario({ nombre: '', fecha: '' }, { nombre: [requerido()], fecha: [requerido('Elige una fecha.')] }, async (datos) => {
    abierta = null
    notificar(`Cita creada para ${datos.nombre}`)
  })
  function abrir(donde: 'centro' | 'lado') {
    f.reiniciar()
    abierta = donde
  }
</script>

<p><Boton onclick={() => abrir('centro')}>Abrir ventana</Boton> <Boton onclick={() => abrir('lado')}>Abrir al costado</Boton></p>
{#if abierta}
  <Ventana titulo="Nueva cita" accion="Crear cita" lado={abierta === 'lado'} {f} alCerrar={() => (abierta = null)}>
    <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} />
    <Fecha etiqueta="Fecha" obligatorio bind:valor={f.valores.fecha} error={f.errores.fecha} />
  </Ventana>
{/if}
