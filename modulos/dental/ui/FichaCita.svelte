<!-- Una cita con lo que se puede hacer: avanzar su estado, atender, avisar. -->
<script lang="ts">
  import { Aviso, Boton, Estado, Icono, Menu, comoError, escribirFecha, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import Anular from './Anular.svelte'
  import { ESTADOS, PARA_CANCELAR, hora, whatsapp } from './comun.ts'
  import type { Cita } from './tipos.gen.ts'
  let { m, base, cita, alCambiar, alEditar, alCerrar }: { m: ContextoModulo; base: Base; cita: Cita; alCambiar: (c: Cita) => void; alEditar: () => void; alCerrar: () => void } = $props()

  let ventana: HTMLDialogElement
  let error = $state('')
  let ocupado = $state(false)
  let cancelando = $state(false)
  $effect(() => ventana.showModal())

  const e = $derived(ESTADOS[cita.estado]!)
  const quien = $derived(base.especialistas.find((p) => p.id === cita.especialista_id)?.nombre ?? '')
  const aviso = $derived(whatsapp(cita.telefono, base.ajustes, `Hola, ${cita.paciente}. Te recordamos tu cita en ${m.empresa.nombre} el ${escribirFecha(cita.fecha, 'larga')} a las ${hora(cita.inicio)}. ¿Confirmas tu asistencia?`))
  const siguiente = $derived(({ programada: ['confirmada', 'Confirmar'], confirmada: ['en_sala', 'Ya llegó'], no_asistio: ['programada', 'Volver a programar'], cancelada: ['programada', 'Volver a programar'] } as Record<string, [string, string]>)[cita.estado])
  const abierta = $derived(['programada', 'confirmada', 'en_sala'].includes(cita.estado))
  const mas = $derived<Opcion[]>([
    ...(cita.estado === 'programada' ? [{ texto: 'Ya llegó', alElegir: () => pasar('en_sala') }] : []),
    ...(abierta ? [{ texto: 'Marcar como atendida', alElegir: () => pasar('atendida') }, { texto: 'No asistió', alElegir: () => pasar('no_asistio') }, { texto: 'Cancelar cita', peligro: true, alElegir: () => { cancelando = true } }] : []),
    ...(cita.estado === 'atendida' ? [{ texto: 'Volver a en sala', alElegir: () => pasar('en_sala') }] : []),
  ])

  async function pasar(estado: string) {
    ocupado = true
    error = ''
    try {
      alCambiar(await m.api.put<Cita>(`/citas/${cita.id}/estado`, { estado }))
    } catch (x) {
      error = comoError(x).message
    } finally {
      ocupado = false
    }
  }
</script>

<dialog bind:this={ventana} aria-labelledby="titulo-cita" onclose={alCerrar} onclick={(x) => x.target === ventana && ventana.close()}>
  <div class="todo">
    <header><h2 id="titulo-cita"><a href={m.enlace(`/pacientes/${cita.paciente_id}`)}>{cita.paciente}</a></h2><button type="button" aria-label="Cerrar" onclick={() => ventana.close()}><Icono nombre="cerrar" /></button></header>
    <p>{escribirFecha(cita.fecha, 'larga')}, {hora(cita.inicio)} a {hora(cita.inicio + cita.minutos)}</p>
    <p>{quien}{#if cita.motivo}. {cita.motivo}{/if}</p>
    <p><Estado tipo={e.tipo}>{e.texto}</Estado>{#if cita.telefono}{' '}<span>{cita.telefono}</span>{/if}</p>
    {#if cita.motivo_cancelacion}<p>Se canceló por: {cita.motivo_cancelacion}</p>{/if}
    {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
    <footer>
      {#if m.puede('dental.atender') && abierta}<Boton tono="principal" href={m.enlace(`/agenda/${cita.id}/atender`)}>Atender</Boton>{/if}
      {#if m.puede('dental.agendar')}
        {#if siguiente}<Boton tono={m.puede('dental.atender') && abierta ? 'secundario' : 'principal'} disabled={ocupado} onclick={() => pasar(siguiente[0])}>{siguiente[1]}</Boton>{/if}
        {#if cita.estado !== 'atendida'}<Boton onclick={alEditar}>Cambiar</Boton>{/if}
      {/if}
      {#if aviso && abierta}<Boton href={aviso} target="_blank" rel="noopener">WhatsApp</Boton>{/if}
      {#if m.puede('dental.agendar') && mas.length > 0}<Menu etiqueta="Más acciones" opciones={mas} />{/if}
    </footer>
  </div>
</dialog>
{#if cancelando}
  <Anular titulo="¿Cancelar esta cita?" detalle="Su hora queda libre para otro paciente." accion="Sí, cancelarla" sugeridos={PARA_CANCELAR} alCerrar={() => (cancelando = false)}
    alAnular={async (motivo) => { const c = await m.api.put<Cita>(`/citas/${cita.id}/estado`, { estado: 'cancelada', motivo }); cancelando = false; alCambiar(c) }} />
{/if}

<style>
  dialog { width: min(29rem, calc(100vw - 2rem)); padding: 0; border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); box-shadow: var(--sombra); }
  dialog::backdrop { background: var(--velo); }
  .todo { padding: var(--e4) var(--e5) var(--e5); }
  header { display: flex; align-items: start; justify-content: space-between; gap: var(--e3); }
  h2 { margin: var(--e1) 0 0; font-size: 1.1875rem; }
  header button { display: grid; place-items: center; width: 2.25rem; height: 2.25rem; padding: 0; border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  header button:hover { background: var(--tenue); }
  p { margin: var(--e2) 0; }
  p::first-letter { text-transform: uppercase; }
  span { color: var(--texto-suave); }
  footer { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e2); margin-top: var(--e4); }
</style>
