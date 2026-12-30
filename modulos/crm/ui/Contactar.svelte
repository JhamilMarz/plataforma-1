<!-- Escribir o llamar a un cliente con un toque. Un mensaje listo abre WhatsApp
     ya escrito, y queda en la historia. -->
<script lang="ts">
  import { Boton, Menu, comoError, notificar, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import { completar, whatsapp } from './formato.ts'
  import type { Vinculo } from './tipos.gen.ts'

  let { m, cliente, telefono, correo = '', venta = '', vinculo, espera = false, breve = false, alCambiar }: {
    m: ContextoModulo
    /** Su nombre, para los mensajes listos. */
    cliente: string
    telefono: string
    correo?: string
    venta?: string
    vinculo: Partial<Vinculo>
    /** Si espera respuesta, abrir WhatsApp cuenta como responderle. */
    espera?: boolean
    /** Solo WhatsApp, para una lista. */
    breve?: boolean
    alCambiar: () => void
  } = $props()

  const base = usarBase(() => m)
  const edita = $derived(m.puede('crm.editar'))
  const wa = $derived(whatsapp(telefono, '', base.codigoPais))
  const datos = $derived({ cliente: cliente.split(' ')[0]!, venta, vendedor: m.usuario.nombre, negocio: m.empresa.nombre })
  const listos = $derived(base.plantillas.flatMap((p) => {
    const texto = completar(p.texto, datos)
    return texto === null ? [] : [{ texto: p.nombre, alElegir: () => { window.open(whatsapp(telefono, texto, base.codigoPais), '_blank', 'noopener'); anotar(`Escribió por WhatsApp: ${p.nombre}`) } }]
  }))

  async function anotar(texto: string) {
    if (!edita) return
    try {
      await m.api.post('/seguimientos', { tipo: 'mensaje', texto, vinculo: { contacto_id: '', oportunidad_id: '', caso_id: '', ...vinculo } })
      alCambiar()
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    }
  }
</script>

{#if telefono || correo}
  <div class={['contactar', { breve }]}>
    {#if wa}
      {#if !breve || listos.length === 0}<Boton tono={espera ? 'principal' : 'secundario'} href={wa} target="_blank" rel="noopener" onclick={() => { if (espera) anotar('Respondió por WhatsApp') }}>WhatsApp</Boton>{/if}
      {#if listos.length}<Menu etiqueta="Mensajes listos para {cliente}" titulo="Abrir WhatsApp con" opciones={listos}><span class="listos">{breve ? 'Escribir' : 'Mensaje listo'}</span></Menu>{/if}
    {/if}
    {#if !breve}
      {#if telefono}<Boton href="tel:{telefono.replace(/[^+\d]/g, '')}" target="_self">Llamar</Boton>{/if}
      {#if correo}<Boton href="mailto:{correo}" target="_self">Correo</Boton>{/if}
    {/if}
  </div>
  {#if telefono && !wa && !breve && base.lista}<p>Para usar WhatsApp, agrega el código de país al teléfono{m.puede('crm.configurar') ? ' o escríbelo una vez en Ajustes' : ''}.</p>{/if}
{/if}

<style>
  .contactar { display: flex; flex-wrap: wrap; gap: var(--e2); margin-bottom: var(--e3); }
  .breve { flex: none; margin: 0; }
  .listos { display: flex; align-items: center; min-height: calc(var(--control) - 2px); padding: 0 var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); font-weight: 550; }
  .listos:hover { background: var(--tenue); }
  p { margin: 0 0 var(--e3); color: var(--texto-suave); font-size: 0.875rem; }
</style>
