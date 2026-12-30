<!-- Historia de un cliente, una venta o un caso, con el lugar para anotar. -->
<script lang="ts">
  import { Area, Boton, Icono, Panel, Seleccion, comoError, notificar, type ContextoModulo, type NombreIcono } from '@plataforma/ui'
  import { diaDe } from './formato.ts'
  import type { Seguimiento, Vinculo } from './tipos.gen.ts'

  let { m, historia, vinculo, conVinculo = false, alCambiar }: { m: ContextoModulo; historia: Seguimiento[]; vinculo: Partial<Vinculo>; conVinculo?: boolean; alCambiar: () => Promise<void> } = $props()

  let texto = $state('')
  let tipo = $state('nota')
  let ocupado = $state(false)
  let error = $state('')
  const TIPOS = [{ id: 'nota', texto: 'Nota' }, { id: 'llamada', texto: 'Llamada' }, { id: 'mensaje', texto: 'Mensaje' }, { id: 'reunion', texto: 'Reunión' }]
  const iconos: Record<string, NombreIcono> = { nota: 'menu', llamada: 'volumen', mensaje: 'subir', reunion: 'personas', tarea: 'listo', cambio: 'actividad' }
  const momento = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
  const conAnio = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', year: 'numeric' })
  const cuando = (t: string) => (diaDe(t).slice(0, 4) === diaDe(new Date().toISOString()).slice(0, 4) ? momento : conAnio).format(new Date(t))

  async function guardar(e: SubmitEvent) {
    e.preventDefault()
    if (!texto.trim()) return void (error = 'Escribe algo para guardar.')
    ocupado = true
    error = ''
    try {
      await m.api.post('/seguimientos', { tipo, texto, vinculo: { contacto_id: '', oportunidad_id: '', caso_id: '', ...vinculo } })
      texto = ''
      tipo = 'nota'
      await alCambiar()
    } catch (e) {
      const f = comoError(e)
      error = f.campos.texto ?? f.message
    } finally {
      ocupado = false
    }
  }
  async function eliminar(s: Seguimiento) {
    try {
      await m.api.delete(`/seguimientos/${s.id}`)
      // Se borra al instante, así que se puede volver a escribir.
      notificar('Nota eliminada', { accion: { texto: 'Deshacer', alElegir: () => { texto = s.texto; tipo = s.tipo } } })
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    }
    await alCambiar()
  }
</script>

<Panel titulo="Historia">
  {#if m.puede('crm.editar')}
    <form onsubmit={guardar} novalidate>
      <Area etiqueta="Anotar algo" bind:valor={texto} {error} rows={2} placeholder="Qué dijo el cliente, qué acordaron…" />
      <div>
        <Seleccion etiqueta="Tipo" obligatorio bind:valor={tipo} opciones={TIPOS} />
        <Boton type="submit" disabled={ocupado}>Guardar nota</Boton>
      </div>
    </form>
  {/if}
  <ol>
    {#each historia as s (s.id)}
      <li class={{ cambio: s.tipo === 'cambio' }}>
        <span class="icono"><Icono nombre={iconos[s.tipo] ?? 'menu'} medida={16} /></span>
        <div>
          <p>{s.texto}</p>
          <small>
            {s.autor} · {cuando(s.creado_en)}
            {#if conVinculo && s.oportunidad_id}· <a href={m.enlace(`/ventas/${s.oportunidad_id}`)}>{s.oportunidad}</a>{/if}
            {#if conVinculo && s.caso_id}· <a href={m.enlace(`/casos/${s.caso_id}`)}>{s.caso}</a>{/if}
            {#if s.propia && m.puede('crm.editar')}· <button type="button" onclick={() => eliminar(s)}>Eliminar</button>{/if}
          </small>
        </div>
      </li>
    {:else}<li><small>Todavía no hay nada anotado.</small></li>{/each}
  </ol>
</Panel>

<style>
  form { display: grid; gap: var(--e3); margin-bottom: var(--e4); }
  form div { display: flex; align-items: end; justify-content: space-between; gap: var(--e3); }
  ol { display: grid; gap: var(--e3); margin: 0; padding: 0; list-style: none; }
  li { display: flex; gap: var(--e3); min-width: 0; }
  li > div { min-width: 0; }
  .icono { display: grid; place-items: center; flex: none; width: 1.75rem; height: 1.75rem; border-radius: 50%; background: var(--tenue); color: var(--texto-suave); }
  p { margin: 0; white-space: pre-wrap; overflow-wrap: anywhere; }
  .cambio p, small { color: var(--texto-suave); }
  a { color: inherit; }
  button { padding: 0; border: 0; background: none; color: var(--texto-suave); text-decoration: underline; cursor: pointer; }
</style>
