<script lang="ts">
  import { Aviso, Cabecera, Campo, Estado, Menu, Tabla, comoError, type Opcion } from '@plataforma/ui'
  import Opciones from '../Opciones.svelte'
  import Ventana from '../Ventana.svelte'
  import { api } from '../api.ts'

  interface Empresa {
    id: string; slug: string; nombre: string; activa: boolean; demo: boolean
    personas: number; modulos: string[]; soporte: string | null
  }
  interface Datos { empresas: Empresa[]; modulos: { id: string; nombre: string }[] }

  let datos = $state<Datos>()
  let error = $state('')
  type Abierta =
    | { tipo: 'nueva'; nombre: string; slug: string; administrador: string; modulos: string[] }
    | { tipo: 'cambiar'; empresa: Empresa; nombre: string; estado: string[]; modulos: string[] }
    | { tipo: 'administrador'; empresa: Empresa; correo: string }
    | { tipo: 'soporte'; empresa: Empresa; motivo: string }
  let abierta = $state<Abierta | null>(null)
  let enviada = $state('')

  async function cargar() {
    try {
      datos = await api.get<Datos>('/admin/empresas')
    } catch (e) {
      error = comoError(e).message
    }
  }
  cargar()

  const opciones = $derived(datos?.modulos.map((m) => ({ id: m.id, texto: m.nombre })) ?? [])
  const nombres = (ids: string[]) => datos!.modulos.filter((m) => ids.includes(m.id)).map((m) => m.nombre).join(', ')
  const hora = new Intl.DateTimeFormat('es', { timeStyle: 'short' })

  async function guardar() {
    const v = abierta!
    enviada = ''
    if (v.tipo === 'nueva') {
      await api.post('/admin/empresas', { nombre: v.nombre, slug: v.slug.trim(), administrador: v.administrador, modulos: v.modulos })
      enviada = v.administrador
    } else if (v.tipo === 'cambiar') {
      await api.put(`/admin/empresas/${v.empresa.id}`, { nombre: v.nombre, activa: v.estado.length > 0, modulos: v.modulos })
    } else if (v.tipo === 'administrador') {
      await api.post(`/admin/empresas/${v.empresa.id}/administrador`, { correo: v.correo })
      enviada = v.correo
    } else {
      await api.post(`/admin/empresas/${v.empresa.id}/soporte`, { motivo: v.motivo })
      return location.assign(`/t/${v.empresa.slug}`)
    }
    await cargar()
    abierta = null
  }

  async function cerrarSoporte(e: Empresa) {
    try {
      await api.delete(`/admin/empresas/${e.id}/soporte`)
      await cargar()
    } catch (e) {
      error = comoError(e).message
    }
  }

  function acciones(e: Empresa): Opcion[] {
    const modificar = { texto: 'Modificar', alElegir: () => {
      abierta = { tipo: 'cambiar', empresa: e, nombre: e.nombre, estado: e.activa ? ['activa'] : [], modulos: [...e.modulos] }
    } }
    if (e.demo) return [modificar]
    return [
      modificar,
      { texto: 'Invitar a quien administrará', alElegir: () => (abierta = { tipo: 'administrador', empresa: e, correo: '' }) },
      ...(e.soporte
        ? [
            { texto: `Ver datos (hasta ${hora.format(new Date(e.soporte))})`, href: `/t/${e.slug}` },
            { texto: 'Cerrar soporte', alElegir: () => cerrarSoporte(e) },
          ]
        : [{ texto: 'Abrir soporte', alElegir: () => (abierta = { tipo: 'soporte', empresa: e, motivo: '' }) }]),
    ]
  }

  const textos = {
    nueva: ['Nueva empresa', 'Crear e invitar'],
    cambiar: ['Modificar empresa', 'Guardar'],
    administrador: ['Invitar a quien administrará', 'Enviar invitación'],
    soporte: ['Ver los datos de esta empresa', 'Abrir por 1 hora'],
  } as const
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if datos}
  <Cabecera titulo="Empresas" accion={{ texto: 'Nueva empresa', onclick: () => (abierta = { tipo: 'nueva', nombre: '', slug: '', administrador: '', modulos: [] }) }} />
  {#if enviada}<p class="enviada"><Aviso>Enviamos la invitación a {enviada}. Vence en 7 días.</Aviso></p>{/if}
  <Tabla columnas={['Empresa', 'Dirección', 'Módulos', 'Personas', 'Estado']}>
    {#each datos.empresas as e (e.id)}
      <tr>
        <td>{e.nombre}</td>
        <td>/t/{e.slug}</td>
        <td>{nombres(e.modulos) || 'Ninguno'}</td>
        {#if e.demo}<td>Visitas</td>{:else}<td data-unidad={e.personas === 1 ? 'persona' : 'personas'}>{e.personas}</td>{/if}
        <td class="fin"><Estado tipo={e.activa ? 'bien' : 'inactivo'}>{e.activa ? 'Encendida' : 'Apagada'}</Estado></td>
        <td><Menu etiqueta="Acciones de {e.nombre}" opciones={acciones(e)} /></td>
      </tr>
    {/each}
  </Tabla>
{/if}

{#if abierta}
  <Ventana titulo={textos[abierta.tipo][0]} accion={textos[abierta.tipo][1]} alGuardar={guardar} alCerrar={() => (abierta = null)}>
    {#snippet children(campos)}
      {#if abierta?.tipo === 'nueva'}
        <Campo etiqueta="Nombre" bind:valor={abierta.nombre} error={campos.nombre} autocomplete="off" />
        <Campo etiqueta="Dirección" bind:valor={abierta.slug} error={campos.slug} ayuda="Va en el enlace y no se puede cambiar. Por ejemplo, clinica-sur." autocomplete="off" />
        <Campo etiqueta="Correo de quien la administrará" type="email" bind:valor={abierta.administrador} error={campos.administrador} autocomplete="off" />
        <Opciones titulo="Módulos" {opciones} bind:elegidas={abierta.modulos} error={campos.modulos} />
      {:else if abierta?.tipo === 'cambiar'}
        <Campo etiqueta="Nombre" bind:valor={abierta.nombre} error={campos.nombre} autocomplete="off" />
        <Opciones titulo="Estado" opciones={[{ id: 'activa', texto: abierta.empresa.demo ? 'Mostrar el botón Demo al entrar' : 'Encendida' }]} bind:elegidas={abierta.estado} />
        <Opciones titulo="Módulos" {opciones} bind:elegidas={abierta.modulos} error={campos.modulos} />
        <p>
          {abierta.empresa.demo
            ? 'Al guardar, los datos de la demo vuelven a los ejemplos. También se reinician cada noche.'
            : 'Apagar la empresa o un módulo quita el acceso al instante. Los datos se conservan.'}
        </p>
      {:else if abierta?.tipo === 'administrador'}
        <p>Tendrá todos los permisos en {abierta.empresa.nombre}.</p>
        <Campo etiqueta="Correo" type="email" bind:valor={abierta.correo} error={campos.correo} autocomplete="off" />
      {:else if abierta?.tipo === 'soporte'}
        <p>Podrás ver los datos de {abierta.empresa.nombre} durante una hora, sin cambiarlos. La empresa verá tu nombre y el motivo.</p>
        <Campo etiqueta="Motivo" bind:valor={abierta.motivo} error={campos.motivo} autocomplete="off" />
      {/if}
    {/snippet}
  </Ventana>
{/if}

<style>
  p { margin: 0; color: var(--texto-suave); }
  .enviada { margin-bottom: var(--e4); }
</style>
