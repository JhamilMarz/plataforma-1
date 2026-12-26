<script lang="ts">
  import { Aviso, Boton } from '@plataforma/ui'
  import Tabla from '../Tabla.svelte'
  import { crearLista } from './lista.svelte.ts'

  interface Actividad { id: string; creado_en: string; accion: string; persona: string; empresa: string; detalle: string }

  const lista = crearLista<Actividad>('/admin/actividad')
  lista.cargar()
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

<h1>Actividad</h1>
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Cuándo', 'Quién', 'Qué hizo', 'Empresa']} acciones={false}>
    {#each lista.items as a (a.id)}
      <tr>
        <td>{fecha.format(new Date(a.creado_en))}</td>
        <td>{a.persona || 'Terminal del servidor'}</td>
        <td>{textos[a.accion] ?? a.accion}{a.detalle ? `: ${a.detalle}` : ''}</td>
        <td>{a.empresa}</td>
      </tr>
    {/each}
  </Tabla>
{/if}
{#if lista.siguiente}
  <p><Boton disabled={lista.cargando} onclick={() => lista.cargar({}, lista.siguiente)}>Ver más</Boton></p>
{/if}

<style>
  h1 { margin-bottom: var(--e4); }
</style>
