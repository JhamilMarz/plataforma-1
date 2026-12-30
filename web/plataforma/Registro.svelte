<!-- Registrar una empresa. Quien ya entró solo escribe los datos de la empresa. -->
<script lang="ts">
  import { Aviso, Boton, Campo, ErrorApi, Opciones, Seleccion, comoError } from '@plataforma/ui'
  import Tarjeta from './Tarjeta.svelte'
  import { api, type Yo } from './api.ts'
  import type { Plan } from './planes.ts'
  import { opcionesPais, paisProbable, regionDe } from './regiones.ts'

  const zona = Intl.DateTimeFormat().resolvedOptions().timeZone
  let publicos = $state<{ registro: boolean; sistemas: { id: string; nombre: string }[]; planes: Plan[] }>()
  let yo = $state<Yo | null>(null)
  let google = $state(false)
  let empresa = $state('')
  let nombre = $state('')
  let correo = $state('')
  let pais = $state(paisProbable(zona, navigator.language))
  let modulos = $state<string[]>([])
  let error = $state<ErrorApi>()
  let ocupado = $state(false)
  let enviado = $state(false)

  const demo = $derived(publicos?.planes.find((p) => p.id === 'demo'))
  const campos = $derived(error?.campos ?? {})

  Promise.all([
    api.get<NonNullable<typeof publicos>>('/planes'),
    api.get<{ google: boolean }>('/opciones'),
    api.get<Yo>('/yo').catch(() => null), // sin sesión se registra también la persona
  ]).then(([p, o, quien]) => {
    const pedido = new URLSearchParams(location.search).get('sistema')
    modulos = p.sistemas.length === 1 ? [p.sistemas[0]!.id] : p.sistemas.filter((s) => s.id === pedido).map((s) => s.id)
    publicos = p
    google = o.google
    yo = quien
  }, (e) => (error = comoError(e)))

  async function registrar(metodo: 'clave' | 'google') {
    error = undefined
    if (!pais) return void (error = new ErrorApi(422, 'datos_invalidos', 'Revisa los datos ingresados.', { pais: 'Elige tu país.' }))
    ocupado = true
    try {
      const r = await api.post<{ paso: 'listo' | 'entrar' | 'correo'; url?: string }>('/registro',
        { empresa, modulos, nombre, correo, metodo, ...regionDe(pais, zona) })
      if (r.paso === 'correo') enviado = true
      else location.assign(r.url!)
    } catch (e) {
      error = comoError(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#if enviado}
  <Tarjeta titulo="Revisa tu correo">
    <p>Enviamos un mensaje a <strong>{correo}</strong>. Abre el enlace, crea tu contraseña y entra: tu empresa estará lista.</p>
    <p>Si no llega en unos minutos, revisa la carpeta de spam.</p>
    <Boton href="/entrar">Ir a entrar</Boton>
    <Boton onclick={() => (enviado = false)}>Corregir mis datos</Boton>
  </Tarjeta>
{:else if publicos && !publicos.registro}
  <Tarjeta titulo="Registra tu empresa">
    <Aviso>Por ahora no se pueden registrar empresas nuevas.</Aviso>
    <Boton href="/entrar">Ir a entrar</Boton>
  </Tarjeta>
{:else if publicos}
  <Tarjeta titulo="Registra tu empresa">
    <p>Prueba gratis {demo?.dias ?? 14} días, sin tarjeta.</p>
    {#if error}<Aviso tipo="error">{error.message}</Aviso>{/if}
    <form novalidate onsubmit={(e) => { e.preventDefault(); registrar('clave') }}>
      <Campo etiqueta="Nombre de la empresa" bind:valor={empresa} error={campos.empresa} autocomplete="organization" />
      {#if publicos.sistemas.length > 1}
        <Opciones titulo="Qué quieres usar" opciones={publicos.sistemas.map((s) => ({ id: s.id, texto: s.nombre }))} bind:elegidas={modulos} error={campos.modulos} />
      {/if}
      <Seleccion etiqueta="País" bind:valor={pais} opciones={opcionesPais} error={campos.pais ?? campos.moneda ?? campos.zona} />
      {#if yo}
        <Boton tono="principal" type="submit" disabled={ocupado}>Crear empresa</Boton>
        <Boton href="/">Volver</Boton>
      {:else}
        {#if google}
          <Boton disabled={ocupado} onclick={() => registrar('google')}>Continuar con Google</Boton>
          <p class="o"><span>o con tu correo</span></p>
        {/if}
        <Campo etiqueta="Tu nombre" bind:valor={nombre} error={campos.nombre} autocomplete="name" />
        <Campo etiqueta="Tu correo" type="email" bind:valor={correo} error={campos.correo} autocomplete="email" />
        <Boton tono="principal" type="submit" disabled={ocupado}>{ocupado ? 'Enviando…' : 'Crear mi cuenta'}</Boton>
      {/if}
    </form>
    {#if !yo}<p>¿Ya tienes una cuenta? <a href="/entrar?volver=/registro">Entra</a></p>{/if}
  </Tarjeta>
{:else if error}
  <Tarjeta titulo="Registra tu empresa"><Aviso tipo="error">{error.message}</Aviso></Tarjeta>
{/if}

<style>
  form { display: grid; gap: var(--e4); }
  p { margin: 0; color: var(--texto-suave); overflow-wrap: anywhere; }
  .o { display: flex; align-items: center; gap: var(--e3); font-size: 0.875rem; }
  .o::before, .o::after { content: ''; flex: 1; border-top: 1px solid var(--borde); }
</style>
