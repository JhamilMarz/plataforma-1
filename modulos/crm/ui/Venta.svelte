<!-- Ficha de una venta: en qué etapa está, qué sigue y qué pasó. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Confirmar, Detalle, Estado, Menu, Panel, escribirFecha, hoy, type ContextoModulo } from '@plataforma/ui'
  import Contactar from './Contactar.svelte'
  import Historia from './Historia.svelte'
  import ListaTareas from './ListaTareas.svelte'
  import VentanaCierre from './VentanaCierre.svelte'
  import VentanaTarea from './VentanaTarea.svelte'
  import VentanaVenta from './VentanaVenta.svelte'
  import { usarBase } from './base.svelte.ts'
  import { crearFicha } from './ficha.svelte.ts'
  import { ESTADOS_COTIZACION, diaDe, diasEntre, dinero, espero, numeroLargo } from './formato.ts'
  import type { FichaOportunidad } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  const id = $derived(m.params.id!)
  const ficha = crearFicha(() => m.api.get<FichaOportunidad>(`/oportunidades/${id}`))
  let ventana = $state<'' | 'editar' | 'tarea' | 'eliminar' | 'ganada' | 'perdida'>('')
  const cerrar = () => (ventana = '')
  const listo = () => { cerrar(); ficha.recargar() }

  const o = $derived(ficha.valor?.oportunidad)
  const edita = $derived(m.puede('crm.editar'))
  const abierta = $derived(o?.estado === 'abierta')
  const puesto = $derived(base.etapas.findIndex((e) => e.id === o?.etapa_id))
  const dias = $derived(o ? diasEntre(diaDe(o.etapa_desde), hoy()) : 0)
  const mover = (etapa: string) => ficha.hacer(() => m.api.put(`/oportunidades/${id}/etapa`, { etapa_id: etapa }))
  const esperar = (espera: boolean) => ficha.hacer(() => m.api.put(`/oportunidades/${id}/espera`, { espera }))
  const opciones = $derived([
    ...(edita && abierta ? [...(o?.espera_desde ? [] : [{ texto: 'El cliente escribió, falta responder', alElegir: () => esperar(true) }]), { texto: 'Modificar', alElegir: () => { ventana = 'editar' } }] : []),
    ...(m.puede('crm.eliminar') ? [{ texto: 'Eliminar', peligro: true, alElegir: () => { ventana = 'eliminar' } }] : []),
  ])
</script>

{#if ficha.error}<Aviso tipo="error">{ficha.error}</Aviso>{/if}
{#if ficha.valor && o}
  <Cabecera titulo={o.titulo}>
    {#if edita && abierta}
      <Boton onclick={() => (ventana = 'perdida')}>Perdida</Boton>
      <Boton tono="principal" onclick={() => (ventana = 'ganada')}>Ganada</Boton>
    {:else if edita}<Boton onclick={() => mover(o.etapa_id)}>Reabrir</Boton>{/if}
    {#if opciones.length}<Menu etiqueta="Más acciones" {opciones} />{/if}
  </Cabecera>

  {#if abierta}
    <ol class="etapas" aria-label="Etapa">
      {#each base.etapas as e, i (e.id)}
        <li class={{ pasada: i < puesto, actual: i === puesto }}>
          <button type="button" disabled={!edita} aria-current={i === puesto ? 'step' : undefined} onclick={() => i !== puesto && mover(e.id)}>{e.nombre}</button>
        </li>
      {/each}
    </ol>
  {:else}
    <div class="cierre"><Aviso>
      <Estado tipo={o.estado === 'ganada' ? 'bien' : 'alerta'}>{o.estado === 'ganada' ? 'Ganada' : 'Perdida'}</Estado>
      el {escribirFecha(o.cerrada_el ?? '')}{o.motivo ? `. Motivo: ${o.motivo}` : ''}
    </Aviso></div>
  {/if}

  <div class="dos">
    <div>
      <Panel titulo={dinero(o.monto, base.moneda)} detalle={abierta && dias > 0 ? `${dias} ${dias === 1 ? 'día' : 'días'} en «${o.etapa}»` : undefined}>
        <p class="cliente"><a href={m.enlace(`/clientes/${o.contacto_id}`)}>{o.contacto}</a>{#if o.empresa}<small>{o.empresa}</small>{/if}</p>
        {#if o.espera_desde}
          <div class="espera"><strong>Espera respuesta hace {espero(o.espera_desde)}</strong>{#if edita}<Boton onclick={() => esperar(false)}>Ya le respondí</Boton>{/if}</div>
        {/if}
        <Contactar {m} cliente={o.contacto} telefono={o.telefono} venta={o.titulo} vinculo={{ oportunidad_id: id }} espera={Boolean(o.espera_desde)} alCambiar={ficha.recargar} />
        <Detalle datos={[{ nombre: 'Cierre previsto', valor: escribirFecha(o.cierre_previsto ?? '') }, { nombre: 'Responsable', valor: o.responsable_nombre }, { nombre: 'Creada', valor: escribirFecha(diaDe(o.creado_en)) }]} />
      </Panel>
      <Panel titulo="Próximo paso">
        {#snippet acciones()}{#if edita}<Boton onclick={() => (ventana = 'tarea')}>Nueva tarea</Boton>{/if}{/snippet}
        {#if ficha.valor.tareas.length}<ListaTareas {m} tareas={ficha.valor.tareas} conVinculo={false} alCambiar={ficha.recargar} />
        {:else}<p class={{ suave: !abierta, alerta: abierta }}>{abierta ? 'Nada agendado. Una venta sin próximo paso suele enfriarse.' : 'No hay tareas pendientes.'}</p>{/if}
      </Panel>
      <Panel titulo="Cotizaciones">
        {#snippet acciones()}{#if edita && abierta}<Boton href={m.enlace(`/ventas/${id}/cotizar`)}>Cotizar</Boton>{/if}{/snippet}
        {#each ficha.valor.cotizaciones as q (q.id)}
          {const e = $derived(ESTADOS_COTIZACION[q.estado]!)}
          <a class="cotizacion" href={m.enlace(`/cotizaciones/${q.id}`)}><span>N.º {numeroLargo(q.numero)} <Estado tipo={e.tipo}>{e.texto}</Estado></span><strong>{dinero(q.total, base.moneda)}</strong></a>
        {:else}<p class="suave">Todavía no hay cotizaciones.</p>{/each}
      </Panel>
    </div>
    <Historia {m} historia={ficha.valor.historia} vinculo={{ oportunidad_id: id }} alCambiar={ficha.recargar} />
  </div>

  {#if ventana === 'editar'}<VentanaVenta {m} venta={o} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'tarea'}<VentanaTarea {m} vinculo={{ oportunidad_id: id }} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'ganada' || ventana === 'perdida'}<VentanaCierre {m} venta={o} estado={ventana} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar esta venta?" detalle="«{o.titulo}» se borrará con sus cotizaciones, tareas y notas. Si el cliente no compró, márcala como perdida para no perder la historia." accion="Eliminar"
      alConfirmar={async () => { await m.api.delete(`/oportunidades/${id}`); m.ir('/ventas') }} alCerrar={cerrar} />
  {/if}
{:else if !ficha.error}<Cargando />{/if}

<style>
  .dos { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: var(--e4); }
  .dos > div { display: grid; gap: var(--e4); min-width: 0; }
  .etapas { display: flex; gap: 2px; margin: 0 0 var(--e4); padding: 0; overflow-x: auto; list-style: none; }
  li { flex: 1 0 auto; }
  .etapas button { width: 100%; min-height: var(--control); padding: 0 var(--e4); border: 0; border-bottom: 3px solid var(--borde); background: var(--tenue); color: var(--texto-suave); cursor: pointer; }
  .etapas button:disabled { cursor: default; }
  .pasada button { border-color: var(--acento); }
  .actual button { border-color: var(--acento); background: var(--acento); color: var(--sobre-acento); font-weight: 600; }
  .cierre { margin-bottom: var(--e4); }
  .cliente { margin: 0 0 var(--e3); font-size: 1.0625rem; }
  .cliente small { display: block; color: var(--texto-suave); }
  p { margin: 0; }
  .espera { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--e2); margin-bottom: var(--e3); }
  .espera strong { color: var(--peligro); font-weight: 600; }
  .suave { color: var(--texto-suave); }
  .alerta { color: var(--alerta); }
  .cotizacion { display: flex; justify-content: space-between; gap: var(--e3); padding: var(--e2) 0; border-bottom: 1px solid var(--borde); color: inherit; text-decoration: none; }
  .cotizacion:last-child { border-bottom: 0; }
  .cotizacion:hover strong { text-decoration: underline; }
  @media (max-width: 1023px) { .dos { grid-template-columns: minmax(0, 1fr); } }
</style>
