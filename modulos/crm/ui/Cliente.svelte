<!-- Ficha de un cliente, con todo lo que pasó con él. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Confirmar, Detalle, Estado, Menu, Panel, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import Contactar from './Contactar.svelte'
  import Historia from './Historia.svelte'
  import ListaTareas from './ListaTareas.svelte'
  import VentanaCaso from './VentanaCaso.svelte'
  import VentanaContacto from './VentanaContacto.svelte'
  import VentanaTarea from './VentanaTarea.svelte'
  import VentanaVenta from './VentanaVenta.svelte'
  import { usarBase } from './base.svelte.ts'
  import { crearFicha } from './ficha.svelte.ts'
  import { ESTADOS_CASO, diaDe, dinero, redondo } from './formato.ts'
  import type { FichaContacto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  const id = $derived(m.params.id!)
  const ficha = crearFicha(() => m.api.get<FichaContacto>(`/contactos/${id}`))
  let ventana = $state<'' | 'editar' | 'venta' | 'caso' | 'tarea' | 'eliminar'>('')
  const cerrar = () => (ventana = '')
  const listo = () => { cerrar(); ficha.recargar() }

  const c = $derived(ficha.valor?.contacto)
  const edita = $derived(m.puede('crm.editar'))
  const comprado = $derived((ficha.valor?.oportunidades ?? []).filter((o) => o.estado === 'ganada').reduce((t, o) => t + Number(o.monto), 0))
  const opciones = $derived([
    ...(edita ? [{ texto: 'Modificar', alElegir: () => { ventana = 'editar' } }] : []),
    ...(m.puede('crm.eliminar') ? [{ texto: 'Eliminar', peligro: true, alElegir: () => { ventana = 'eliminar' } }] : []),
  ])
</script>

{#if ficha.error}<Aviso tipo="error">{ficha.error}</Aviso>{/if}
{#if ficha.valor && c}
  <Cabecera titulo={c.nombre}>
    {#if edita}
      <Boton onclick={() => (ventana = 'caso')}>Nuevo caso</Boton>
      <Boton tono="principal" onclick={() => (ventana = 'venta')}>Nueva venta</Boton>
    {/if}
    {#if opciones.length}<Menu etiqueta="Más acciones" {opciones} />{/if}
  </Cabecera>

  <div class="dos">
    <div>
      <Panel titulo={c.empresa || 'Datos'} detalle={comprado ? `Compró ${redondo(comprado, base.moneda)}` : undefined}>
        <Contactar {m} cliente={c.nombre} telefono={c.telefono} correo={c.correo} vinculo={{ contacto_id: id }} alCambiar={ficha.recargar} />
        <Detalle datos={[{ nombre: 'Teléfono', valor: c.telefono }, { nombre: 'Correo', valor: c.correo }, { nombre: 'Cargo', valor: c.cargo }, { nombre: 'Por dónde llegó', valor: c.origen }, { nombre: 'Desde', valor: escribirFecha(diaDe(c.creado_en)) }]} />
        {#if c.notas}<p class="notas">{c.notas}</p>{/if}
      </Panel>
      <Panel titulo="Tareas">
        {#snippet acciones()}{#if edita}<Boton onclick={() => (ventana = 'tarea')}>Nueva tarea</Boton>{/if}{/snippet}
        {#if ficha.valor.tareas.length}<ListaTareas {m} tareas={ficha.valor.tareas} conCliente={false} alCambiar={ficha.recargar} />{:else}<p>No hay tareas pendientes.</p>{/if}
      </Panel>
      <Panel titulo="Ventas">
        {#each ficha.valor.oportunidades as o (o.id)}
          <a class="fila" href={m.enlace(`/ventas/${o.id}`)}>
            <span>{o.titulo}<small><Estado tipo={o.estado === 'ganada' ? 'bien' : o.estado === 'perdida' ? 'inactivo' : 'alerta'}>{o.estado === 'abierta' ? o.etapa : o.estado === 'ganada' ? 'Ganada' : 'Perdida'}</Estado></small></span>
            <strong>{dinero(o.monto, base.moneda)}</strong>
          </a>
        {:else}<p>Todavía no hay ventas.</p>{/each}
      </Panel>
      <Panel titulo="Atención">
        {#each ficha.valor.casos as x (x.id)}
          {const e = $derived(ESTADOS_CASO[x.estado]!)}
          <a class="fila" href={m.enlace(`/casos/${x.id}`)}><span>#{x.numero} {x.asunto}<small><Estado tipo={e.tipo}>{e.texto}</Estado></small></span></a>
        {:else}<p>No tuvo casos.</p>{/each}
      </Panel>
    </div>
    <Historia {m} historia={ficha.valor.historia} vinculo={{ contacto_id: id }} conVinculo alCambiar={ficha.recargar} />
  </div>

  {#if ventana === 'editar'}<VentanaContacto {m} contacto={c} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'venta'}<VentanaVenta {m} cliente={c} alGuardar={(x) => m.ir(`/ventas/${x}`)} alCerrar={cerrar} />
  {:else if ventana === 'caso'}<VentanaCaso {m} cliente={c} alGuardar={(x) => m.ir(`/casos/${x}`)} alCerrar={cerrar} />
  {:else if ventana === 'tarea'}<VentanaTarea {m} vinculo={{ contacto_id: id }} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar este cliente?" detalle="{c.nombre} se borrará con sus notas y tareas, y no se podrá recuperar." accion="Eliminar"
      alConfirmar={async () => { await m.api.delete(`/contactos/${id}`); m.ir('/clientes') }} alCerrar={cerrar} />
  {/if}
{:else if !ficha.error}<Cargando />{/if}

<style>
  .dos { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: var(--e4); }
  .dos > div { display: grid; gap: var(--e4); min-width: 0; }
  p { margin: 0; color: var(--texto-suave); }
  .notas { margin-top: var(--e3); white-space: pre-wrap; overflow-wrap: anywhere; color: var(--texto); }
  .fila { display: flex; justify-content: space-between; gap: var(--e3); padding: var(--e2) 0; border-bottom: 1px solid var(--borde); color: inherit; text-decoration: none; }
  .fila:last-child { border-bottom: 0; }
  .fila:hover span { text-decoration: underline; }
  .fila span { min-width: 0; overflow-wrap: anywhere; }
  strong { flex: none; }
  small { display: block; }
  @media (max-width: 1023px) { .dos { grid-template-columns: minmax(0, 1fr); } }
</style>
