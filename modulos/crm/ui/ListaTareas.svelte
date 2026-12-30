<!-- Tareas con su casilla para terminarlas. Se usa en Inicio, Tareas y fichas. -->
<script lang="ts">
  import { Area, Confirmar, Menu, Ventana, comoError, escribirFecha, hoy, notificar, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import VentanaTarea from './VentanaTarea.svelte'
  import { usarBase } from './base.svelte.ts'
  import { TIPOS_TAREA, cercano, whatsapp } from './formato.ts'
  import type { Tarea } from './tipos.gen.ts'

  let { m, tareas, conVinculo = true, conCliente = true, alCambiar }: {
    m: ContextoModulo
    tareas: Tarea[]
    /** Muestra de qué cliente, venta o caso es. En su propia ficha sobra. */
    conVinculo?: boolean
    conCliente?: boolean
    alCambiar: () => void
  } = $props()

  const base = usarBase(() => m)
  let editando = $state<Tarea | null>(null)
  let contando = $state<Tarea | null>(null)
  let eliminando = $state<Tarea | null>(null)
  let resultado = $state('')
  // Se marca al instante, sin esperar al servidor.
  let ocupadas = $state<Record<string, boolean>>({})

  const enviar = (t: Tarea, hecha: boolean, texto = '') => m.api.put(`/tareas/${t.id}/hecha`, { hecha, resultado: texto })
  async function marcar(t: Tarea, hecha: boolean) {
    if (ocupadas[t.id] !== undefined) return
    ocupadas[t.id] = hecha
    try {
      await enviar(t, hecha)
      if (hecha) notificar('Tarea terminada', { accion: { texto: 'Deshacer', alElegir: () => enviar(t, false).then(alCambiar, fallo) } })
      alCambiar()
    } catch (e) {
      fallo(e)
    } finally {
      delete ocupadas[t.id]
    }
  }
  const fallo = (e: unknown) => notificar(comoError(e).message, { tipo: 'error' })

  function opciones(t: Tarea): Opcion[] {
    const wa = whatsapp(t.telefono ?? '', '', base.codigoPais)
    return [
      ...(wa ? [{ texto: 'Escribir por WhatsApp', alElegir: () => window.open(wa, '_blank', 'noopener') }] : []),
      ...(t.hecha_en ? [] : [
        ...(t.contacto_id ? [{ texto: 'Terminar con un resultado', alElegir: () => { resultado = ''; contando = t } }] : []),
        { texto: 'Modificar', alElegir: () => (editando = t) },
      ]),
      { texto: 'Eliminar', peligro: true, alElegir: () => (eliminando = t) },
    ]
  }
  const tipo = (t: Tarea) => TIPOS_TAREA.find((x) => x.id === t.tipo)?.texto
</script>

<ul>
  {#each tareas as t (t.id)}
    {const hecha = $derived(ocupadas[t.id] ?? Boolean(t.hecha_en))}
    {const atrasada = $derived(!t.hecha_en && t.vence < hoy())}
    <li class={{ hecha }}>
      <input type="checkbox" aria-label="Terminar: {t.titulo}" checked={hecha} disabled={!m.puede('crm.editar')} onchange={(e) => marcar(t, e.currentTarget.checked)} />
      <div>
        <strong>{t.titulo}</strong>
        <p>
          <span class={{ atrasada }}>{cercano(t.vence, hoy()) || escribirFecha(t.vence)}{t.hora ? `, ${t.hora}` : ''}</span>
          · {tipo(t)}
          {#if conVinculo}
            {#if t.oportunidad_id}· <a href={m.enlace(`/ventas/${t.oportunidad_id}`)}>{t.oportunidad}</a>
            {:else if t.caso_id}· <a href={m.enlace(`/casos/${t.caso_id}`)}>{t.caso}</a>{/if}
            {#if conCliente && t.contacto_id}· <a href={m.enlace(`/clientes/${t.contacto_id}`)}>{t.contacto}</a>{/if}
          {/if}
          {#if t.responsable !== m.usuario.id}· {t.responsable_nombre}{/if}
        </p>
      </div>
      {#if m.puede('crm.editar')}<Menu etiqueta="Acciones de {t.titulo}" opciones={opciones(t)} />{/if}
    </li>
  {/each}
</ul>

{#if editando}<VentanaTarea {m} tarea={editando} alGuardar={() => { editando = null; alCambiar() }} alCerrar={() => (editando = null)} />{/if}
{#if contando}
  {const t = $derived(contando)}
  <Ventana titulo="¿Cómo te fue?" accion="Terminar tarea" alGuardar={async () => { await enviar(t, true, resultado); contando = null; alCambiar() }} alCerrar={() => (contando = null)}>
    {#snippet children(errores)}<Area etiqueta={t.titulo} bind:valor={resultado} error={errores.resultado} ayuda="Queda en la historia del cliente." />{/snippet}
  </Ventana>
{/if}
{#if eliminando}
  {const t = $derived(eliminando)}
  <Confirmar titulo="¿Eliminar esta tarea?" detalle="«{t.titulo}» se borrará y no se podrá recuperar." accion="Eliminar" alConfirmar={async () => { await m.api.delete(`/tareas/${t.id}`); eliminando = null; alCambiar() }} alCerrar={() => (eliminando = null)} />
{/if}

<style>
  ul { display: grid; margin: 0; padding: 0; list-style: none; }
  li { display: flex; align-items: center; gap: var(--e3); padding: var(--e2) 0; border-bottom: 1px solid var(--borde); }
  li:last-child { border-bottom: 0; }
  input { flex: none; width: 1.25rem; height: 1.25rem; margin: 0; accent-color: var(--acento); cursor: pointer; }
  div { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  strong { font-weight: 550; }
  p { margin: 0; color: var(--texto-suave); font-size: 0.875rem; }
  a { color: inherit; }
  .atrasada { color: var(--peligro); font-weight: 600; }
  .hecha strong { color: var(--texto-suave); text-decoration: line-through; }
</style>
