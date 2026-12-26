<!-- El equipo de una empresa: personas, invitaciones pendientes y roles. -->
<script lang="ts">
  import { Aviso, Boton, Campo, Confirmar, comoError, type Api } from '@plataforma/ui'
  import Opciones from './Opciones.svelte'
  import Tabla from './Tabla.svelte'
  import Ventana from './Ventana.svelte'

  interface Miembro { id: string; nombre: string; correo: string; roles: string[] }
  interface Invitacion { id: string; correo: string; roles: string[]; vence_en: string }
  interface Rol { id: string; nombre: string; administra: boolean; permisos: string[] }
  interface Datos {
    miembros: Miembro[]
    invitaciones: Invitacion[]
    roles: Rol[]
    soporte: { id: string; persona: string; motivo: string; desde: string; hasta: string }[]
    modulos: { nombre: string; permisos: { id: string; texto: string }[] }[]
  }

  let { api, usuario }: { api: Api; usuario: { id: string } } = $props()

  let datos = $state<Datos>()
  let error = $state('')
  type Abierta =
    | { tipo: 'invitar'; correo: string; roles: string[] }
    | { tipo: 'miembro'; miembro: Miembro; roles: string[] }
    | { tipo: 'rol'; id: string; nombre: string; permisos: string[] }
  let abierta = $state<Abierta | null>(null)
  let porQuitar = $state<{ titulo: string; detalle: string; accion: string; ruta: string } | null>(null)

  async function cargar() {
    try {
      datos = await api.get<Datos>('')
    } catch (e) {
      error = comoError(e).message
    }
  }
  cargar()

  const nombres = (ids: string[]) => datos!.roles.filter((r) => ids.includes(r.id)).map((r) => r.nombre).join(', ')
  const opcionesRol = $derived(datos?.roles.map((r) => ({ id: r.id, texto: r.nombre })) ?? [])
  const fecha = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'long' })

  const hora = new Intl.DateTimeFormat('es', { dateStyle: 'medium', timeStyle: 'short' })

  async function guardar() {
    const v = abierta!
    if (v.tipo === 'invitar') await api.post('/invitaciones', { correo: v.correo, roles: v.roles })
    else if (v.tipo === 'miembro') await api.put(`/miembros/${v.miembro.id}`, { roles: v.roles })
    else {
      const cuerpo = { nombre: v.nombre, permisos: v.permisos }
      await (v.id ? api.put(`/roles/${v.id}`, cuerpo) : api.post('/roles', cuerpo))
    }
    // Quien cambia su propio acceso necesita un menú nuevo.
    if (v.tipo === 'miembro' && v.miembro.id === usuario.id) return location.reload()
    await cargar()
    abierta = null
  }

  async function quitar() {
    await api.delete(porQuitar!.ruta)
    await cargar()
    porQuitar = null
  }
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if datos}
  <div class="cabecera">
    <h1>Equipo</h1>
    <Boton tono="principal" onclick={() => (abierta = { tipo: 'invitar', correo: '', roles: [] })}>Invitar persona</Boton>
  </div>
  <Tabla columnas={['Nombre', 'Correo', 'Roles']}>
    {#each datos.miembros as p (p.id)}
      <tr>
        <td>{p.nombre}</td>
        <td>{p.correo}</td>
        <td>{nombres(p.roles)}</td>
        <td>
          <Boton aria-label="Cambiar roles de {p.nombre}" onclick={() => (abierta = { tipo: 'miembro', miembro: p, roles: [...p.roles] })}>Cambiar roles</Boton>
          <Boton aria-label="Quitar a {p.nombre}" onclick={() => (porQuitar = {
            titulo: '¿Quitar a esta persona?', detalle: `${p.nombre} dejará de entrar a esta empresa. Lo que registró se conserva.`,
            accion: 'Quitar', ruta: `/miembros/${p.id}` })}>Quitar</Boton>
        </td>
      </tr>
    {/each}
  </Tabla>

  {#if datos.invitaciones.length > 0}
    <h2>Invitaciones pendientes</h2>
    <Tabla columnas={['Correo', 'Roles', 'Vence']}>
      {#each datos.invitaciones as i (i.id)}
        <tr>
          <td>{i.correo}</td>
          <td>{nombres(i.roles)}</td>
          <td>{fecha.format(new Date(i.vence_en))}</td>
          <td>
            <Boton aria-label="Anular la invitación a {i.correo}" onclick={() => (porQuitar = {
              titulo: '¿Anular esta invitación?', detalle: `El enlace que recibió ${i.correo} dejará de funcionar.`,
              accion: 'Anular', ruta: `/invitaciones/${i.id}` })}>Anular</Boton>
          </td>
        </tr>
      {/each}
    </Tabla>
  {/if}

  <div class="cabecera">
    <h2>Roles</h2>
    <Boton onclick={() => (abierta = { tipo: 'rol', id: '', nombre: '', permisos: [] })}>Nuevo rol</Boton>
  </div>
  <Tabla columnas={['Rol', 'Permisos']}>
    {#each datos.roles as r (r.id)}
      <tr>
        <td>{r.nombre}</td>
        <td>
          {#if r.administra}Todo, y administra el equipo{:else}
            {datos.modulos.flatMap((m) => m.permisos).filter((p) => r.permisos.includes(p.id)).map((p) => p.texto).join(', ')}
          {/if}
        </td>
        <td>
          {#if !r.administra}
            <Boton aria-label="Modificar {r.nombre}" onclick={() => (abierta = { tipo: 'rol', id: r.id, nombre: r.nombre,
              permisos: datos!.modulos.flatMap((m) => m.permisos.map((p) => p.id)).filter((p) => r.permisos.includes(p)) })}>Modificar</Boton>
            <Boton aria-label="Eliminar {r.nombre}" onclick={() => (porQuitar = {
              titulo: '¿Eliminar este rol?', detalle: `«${r.nombre}» dejará de existir en esta empresa.`,
              accion: 'Eliminar', ruta: `/roles/${r.id}` })}>Eliminar</Boton>
          {/if}
        </td>
      </tr>
    {/each}
  </Tabla>

  {#if datos.soporte.length > 0}
    <h2>Accesos de soporte</h2>
    <p>Quien administra la plataforma vio los datos de esta empresa, sin poder cambiarlos.</p>
    <Tabla columnas={['Persona', 'Motivo', 'Desde', 'Hasta']} acciones={false}>
      {#each datos.soporte as s (s.id)}
        <tr><td>{s.persona}</td><td>{s.motivo}</td><td>{hora.format(new Date(s.desde))}</td><td>{hora.format(new Date(s.hasta))}</td></tr>
      {/each}
    </Tabla>
  {/if}
{/if}

{#if abierta}
  <Ventana
    titulo={abierta.tipo === 'invitar' ? 'Invitar persona' : abierta.tipo === 'miembro' ? `Roles de ${abierta.miembro.nombre}` : abierta.id ? 'Modificar rol' : 'Nuevo rol'}
    accion={abierta.tipo === 'invitar' ? 'Enviar invitación' : 'Guardar'}
    alGuardar={guardar}
    alCerrar={() => (abierta = null)}
  >
    {#snippet children(campos)}
      {#if abierta?.tipo === 'rol'}
        <Campo etiqueta="Nombre" bind:valor={abierta.nombre} error={campos.nombre} autocomplete="off" />
        {#each datos!.modulos as m (m.nombre)}
          <Opciones titulo={m.nombre} opciones={m.permisos} bind:elegidas={abierta.permisos} />
        {/each}
        {#if campos.permisos}<Aviso tipo="error">{campos.permisos}</Aviso>{/if}
      {:else if abierta}
        {#if abierta.tipo === 'invitar'}
          <Campo etiqueta="Correo" type="email" bind:valor={abierta.correo} error={campos.correo} autocomplete="off" />
        {/if}
        <Opciones titulo="Roles" opciones={opcionesRol} bind:elegidas={abierta.roles} error={campos.roles} />
      {/if}
    {/snippet}
  </Ventana>
{/if}
{#if porQuitar}
  <Confirmar titulo={porQuitar.titulo} detalle={porQuitar.detalle} accion={porQuitar.accion} alConfirmar={quitar} alCerrar={() => (porQuitar = null)} />
{/if}

<style>
  .cabecera { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--e3); margin-block: var(--e5) var(--e3); }
  .cabecera:first-child { margin-top: 0; }
  p { margin: 0 0 var(--e3); color: var(--texto-suave); }
  h2 { margin: var(--e5) 0 var(--e3); font-size: 1.125rem; }
  .cabecera h2 { margin: 0; }
</style>
