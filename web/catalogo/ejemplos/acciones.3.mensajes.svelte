<!-- Mensajes: Aviso queda en la pantalla, notificar() se va solo, Vacio dice qué hacer cuando no hay nada, y Cargando guarda el lugar. -->
<script lang="ts">
  import { Aviso, Cargando, Estado, Progreso, Vacio } from '@plataforma/ui'
</script>

<div>
  <Aviso>El inventario se cierra el viernes.</Aviso>
  <Aviso tipo="error">No hay conexión con el servidor. Revisa tu internet e intenta de nuevo.</Aviso>
</div>
<p><Estado tipo="bien">Activo</Estado> <Estado tipo="alerta">Por vencer</Estado> <Estado tipo="inactivo">Apagado</Estado></p>
<Progreso etiqueta="Pedidos preparados" valor={18} maximo={24} texto="18 de 24" />
<Progreso etiqueta="Espacio usado" valor={92} texto="92 %" alerta />
<Vacio icono="calendario" titulo="Todavía no hay citas" detalle="Cuando agendes la primera, aparecerá aquí." accion={{ texto: 'Nueva cita', href: '#acciones' }} />
<Cargando filas={3} />

<style>
  div { display: grid; gap: var(--e2); }
  p { display: flex; gap: var(--e3); }
</style>
