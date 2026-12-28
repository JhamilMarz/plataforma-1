<script lang="ts">
  import { Aviso, Boton, Campo, ErrorApi, comoError } from '@plataforma/ui'
  import Tarjeta from './Tarjeta.svelte'
  import { api } from './api.ts'

  interface Datos { correo: string; nueva: boolean; super_admin: boolean; empresa: string }

  const codigo = location.hash.slice(1)
  let datos = $state<Datos>()
  let google = $state(false)
  let passkey = $state(false)
  let nombre = $state('')
  let error = $state<ErrorApi>()
  let ocupado = $state(false)
  let enviado = $state(false)

  const porPasskey = $derived(passkey && !!datos?.super_admin)

  Promise.all([api.post<Datos>('/invitacion/ver', { codigo }), api.get<{ google: boolean; passkey: boolean }>('/opciones')]).then(
    ([d, o]) => {
      datos = d
      google = o.google
      passkey = o.passkey
    },
    (e) => (error = comoError(e)),
  )

  async function aceptar(metodo: 'clave' | 'google') {
    ocupado = true
    error = undefined
    try {
      const r = await api.post<{ paso: 'entrar' | 'correo'; url?: string }>('/invitacion/aceptar', { codigo, nombre, metodo })
      history.replaceState(null, '', '/invitacion') // el código ya no sirve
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
    <p>Te enviamos otro mensaje a <strong>{datos!.correo}</strong> con el enlace para {porPasskey ? 'crear tu passkey' : 'crear tu contraseña'}. Vence en 30 minutos.</p>
    <p>Si no llega, revisa la carpeta de spam{porPasskey ? '' : ', o pide un enlace nuevo en «¿Olvidaste tu contraseña?» al entrar'}.</p>
    <Boton href="/entrar">Ir a entrar</Boton>
  </Tarjeta>
{:else if datos}
  <Tarjeta titulo="Acepta tu invitación">
    <p>
      {#if datos.empresa}Te invitaron a <strong>{datos.empresa}</strong>.{/if}
      {datos.nueva ? 'Tu cuenta será' : 'Entrarás con tu cuenta'} <strong>{datos.correo}</strong>.
    </p>
    {#if error && !error.campos.nombre}<Aviso tipo="error">{error.message}</Aviso>{/if}
    {#if datos.nueva}
      <Campo etiqueta="Tu nombre" bind:valor={nombre} error={error?.campos.nombre} autocomplete="name" />
    {/if}
    {#if datos.super_admin}
      <p>
        Vas a administrar la plataforma.
        {porPasskey
          ? 'Necesitas una passkey: entrarás con la huella, el rostro o el PIN de tu teléfono o computadora. En el enlace, elige passkey y no contraseña.'
          : 'Necesitas una contraseña y una aplicación de códigos en tu teléfono.'}
      </p>
    {/if}
    {#if datos.nueva || datos.super_admin}
      <Boton tono="principal" disabled={ocupado} onclick={() => aceptar('clave')}>{porPasskey ? 'Crear una passkey' : 'Crear una contraseña'}</Boton>
      {#if google && !datos.super_admin}
        <Boton disabled={ocupado} onclick={() => aceptar('google')}>Continuar con Google</Boton>
      {/if}
    {:else}
      <Boton tono="principal" disabled={ocupado} onclick={() => aceptar('clave')}>Aceptar y entrar</Boton>
    {/if}
  </Tarjeta>
{:else if error}
  <Tarjeta titulo="No se puede abrir la invitación">
    <Aviso tipo="error">{error.message}</Aviso>
    <Boton href="/entrar">Ir a entrar</Boton>
  </Tarjeta>
{/if}

<style>
  p { margin: 0; overflow-wrap: anywhere; }
</style>
