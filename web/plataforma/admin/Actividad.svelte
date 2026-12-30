<script lang="ts">
  import { Aviso, Cabecera, Paginador, Tabla, crearLista, type Pagina } from '@plataforma/ui'
  import { api } from '../api.ts'

  interface Actividad { id: string; creado_en: string; accion: string; persona: string; empresa: string; detalle: string }

  const lista = crearLista((c) => api.get<Pagina<Actividad>>('/admin/actividad', c))
  const fecha = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' })
  const textos: Record<string, string> = {
    'sesion.iniciada': 'Entró',
    'invitacion.creada': 'Invitó',
    'invitacion.aceptada': 'Aceptó la invitación',
    'invitacion.anulada': 'Anuló la invitación',
    'empresa.creada': 'Creó la empresa',
    'empresa.renombrada': 'Cambió el nombre de la empresa',
    'empresa.apagada': 'Apagó la empresa',
    'empresa.encendida': 'Encendió la empresa',
    'empresa.modificada': 'Cambió los datos de la empresa',
    'empresa.sistemas_elegidos': 'Eligió los sistemas de la empresa',
    'empresa.plan_cambiado': 'Cambió el plan de la empresa',
    'plan.pedido': 'Pidió el plan',
    'plan.modificado': 'Modificó el plan',
    'oferta.modificada': 'Cambió qué se ofrece al registrarse',
    'modulo.activado': 'Encendió el módulo',
    'modulo.apagado': 'Apagó el módulo',
    'miembro.roles_cambiados': 'Cambió los roles',
    'miembro.quitado': 'Quitó del equipo',
    'rol.creado': 'Creó el rol',
    'rol.modificado': 'Modificó el rol',
    'rol.eliminado': 'Eliminó un rol',
    'persona.apagada': 'Apagó la cuenta',
    'persona.encendida': 'Encendió la cuenta',
    'soporte.abierto': 'Abrió soporte',
    'soporte.cerrado': 'Cerró soporte',
  }
</script>

<Cabecera titulo="Actividad" />
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Qué hizo', 'Quién', 'Empresa', 'Cuándo']} acciones={false}>
    {#each lista.items as a (a.id)}
      <tr>
        <td>{textos[a.accion] ?? a.accion}{a.detalle ? `: ${a.detalle}` : ''}</td>
        <td>{a.persona || 'Terminal del servidor'}</td>
        <td>{a.empresa}</td>
        <td>{fecha.format(new Date(a.creado_en))}</td>
      </tr>
    {/each}
  </Tabla>
{/if}
<Paginador {lista} />
