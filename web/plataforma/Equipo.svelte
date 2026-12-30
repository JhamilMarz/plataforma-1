<!-- El equipo de una empresa: personas, invitaciones pendientes y roles. -->
<script lang="ts">
  import { Avatar, Aviso, Cabecera, Campo, Confirmar, Menu, Opciones, Tabla, Ventana, comoError, type Api } from '@plataforma/ui'

  /** maneja: quien mira puede cambiarlo. Es la jerarquía, que decide el servidor. */
  interface Miembro { id: string; nombre: string; correo: string; roles: string[]; maneja: boolean }
  interface Invitacion { id: string; correo: string; roles: string[]; vence_en: string; maneja: boolean }
  interface Rol { id: string; nombre: string; administra: boolean; permisos: string[]; maneja: boolean }
  interface Datos {
    miembros: Miembro[]
    invitaciones: Invitacion[]
    roles: Rol[]
    soporte: { id: string; persona: string; motivo: string; desde: string; hasta: string }[]
    modulos: { nombre: string; permisos: { id: string; texto: string }[] }[]
  }

  let { api, usuario }: { api: Api; usuario: { id: string } } = $props()

  let datos = $state<Datos>()
  let vista = $state<'personas' | 'invitaciones' | 'roles' | 'soporte'>('personas')
  const vistas = $derived([
    { id: 'personas', texto: 'Personas', cuantas: datos?.miembros.length },
    { id: 'invitaciones', texto: 'Invitaciones', cuantas: datos?.invitaciones.length },
    { id: 'roles', texto: 'Roles', cuantas: datos?.roles.length },
    ...(datos?.soporte.length ? [{ id: 'soporte', texto: 'Soporte', cuantas: datos.soporte.length } as const] : []),
  ] as const)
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
  // Solo quien administra la empresa alcanza el rol que la administra.
  const administra = $derived(datos?.roles.some((r) => r.administra && r.maneja) ?? false)
  const opcionesRol = $derived(datos?.roles.filter((r) => r.maneja).map((r) => ({ id: r.id, texto: r.nombre })) ?? [])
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
  <Cabecera titulo="Equipo" accion={vista === 'roles' && administra
    ? { texto: 'Nuevo rol', onclick: () => (abierta = { tipo: 'rol', id: '', nombre: '', permisos: [] }) }
    : { texto: 'Invitar persona', onclick: () => (abierta = { tipo: 'invitar', correo: '', roles: [] }) }} />
  <div class="vistas" role="group" aria-label="Ver">
    {#each vistas as v (v.id)}
      <button type="button" aria-pressed={vista === v.id} onclick={() => (vista = v.id)}>{v.texto} <span>{v.cuantas}</span></button>
    {/each}
  </div>

  {#if vista === 'personas'}
    <Tabla columnas={['Nombre', 'Correo', 'Roles']}>
      {#each datos.miembros as p (p.id)}
        <tr>
          <td><span class="persona"><Avatar nombre={p.nombre} />{p.nombre}</span></td>
          <td>{p.correo}</td>
          <td>{nombres(p.roles)}</td>
          <td>
            {#if p.maneja}<Menu etiqueta="Acciones de {p.nombre}" opciones={[
              { texto: 'Cambiar roles', alElegir: () => (abierta = { tipo: 'miembro', miembro: p, roles: [...p.roles] }) },
              { texto: 'Quitar del equipo', peligro: true, alElegir: () => (porQuitar = {
                titulo: '¿Quitar a esta persona?', detalle: `${p.nombre} dejará de entrar a esta empresa. Lo que registró se conserva.`,
                accion: 'Quitar', ruta: `/miembros/${p.id}` }) },
            ]} />{/if}
          </td>
        </tr>
      {/each}
    </Tabla>
  {:else if vista === 'invitaciones'}
    {#if datos.invitaciones.length > 0}
      <Tabla columnas={['Correo', 'Roles', 'Vence']}>
        {#each datos.invitaciones as i (i.id)}
          <tr>
            <td>{i.correo}</td>
            <td>{nombres(i.roles)}</td>
            <td>{fecha.format(new Date(i.vence_en))}</td>
            <td>
              {#if i.maneja}<Menu etiqueta="Acciones de la invitación a {i.correo}" opciones={[{ texto: 'Anular invitación', peligro: true, alElegir: () => (porQuitar = {
                titulo: '¿Anular esta invitación?', detalle: `El enlace que recibió ${i.correo} dejará de funcionar.`,
                accion: 'Anular', ruta: `/invitaciones/${i.id}` }) }]} />{/if}
            </td>
          </tr>
        {/each}
      </Tabla>
    {:else}
      <Aviso>No hay invitaciones pendientes.</Aviso>
    {/if}
  {:else if vista === 'roles'}
    <p>{administra
      ? 'Un rol junta los permisos de un puesto, como caja o recepción. Quien puede invitar personas solo da roles con menos permisos que el suyo.'
      : 'Puedes dar los roles con menos permisos que el tuyo. Los cambia quien administra la empresa.'}</p>
    <Tabla columnas={['Rol', 'Permisos']}>
      {#each datos.roles as r (r.id)}
        <tr>
          <td>{r.nombre}</td>
          <td>
            {#if r.administra}Todo, y administra la empresa{:else}
              {datos.modulos.flatMap((m) => m.permisos).filter((p) => r.permisos.includes(p.id)).map((p) => p.texto).join(', ')}
            {/if}
          </td>
          <td>
            {#if administra && !r.administra}
              <Menu etiqueta="Acciones del rol {r.nombre}" opciones={[
                { texto: 'Modificar', alElegir: () => (abierta = { tipo: 'rol', id: r.id, nombre: r.nombre,
                  permisos: datos!.modulos.flatMap((m) => m.permisos.map((p) => p.id)).filter((p) => r.permisos.includes(p)) }) },
                { texto: 'Eliminar', peligro: true, alElegir: () => (porQuitar = {
                  titulo: '¿Eliminar este rol?', detalle: `«${r.nombre}» dejará de existir en esta empresa.`,
                  accion: 'Eliminar', ruta: `/roles/${r.id}` }) },
              ]} />
            {/if}
          </td>
        </tr>
      {/each}
    </Tabla>
  {:else}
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
  .vistas { display: flex; gap: var(--e2); margin: 0 calc(-1 * var(--margen)) var(--e4); padding: 2px var(--margen); overflow-x: auto; scrollbar-width: none; }
  .vistas button { flex: none; min-height: 2.25rem; padding: 0 var(--e3); border: 0; border-radius: 8px; background: var(--borde); font-weight: 500; cursor: pointer; }
  .vistas button[aria-pressed='true'] { background: var(--texto); color: var(--fondo); }
  .vistas span { opacity: 0.75; font-variant-numeric: tabular-nums; }
  .persona { display: flex; align-items: center; gap: var(--e3); }
  p { margin: 0 0 var(--e3); color: var(--texto-suave); }
</style>
