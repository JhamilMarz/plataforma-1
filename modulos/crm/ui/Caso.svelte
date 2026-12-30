<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Confirmar, Detalle, Estado, Menu, Panel, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import Contactar from './Contactar.svelte'
  import Historia from './Historia.svelte'
  import ListaTareas from './ListaTareas.svelte'
  import VentanaCaso from './VentanaCaso.svelte'
  import VentanaTarea from './VentanaTarea.svelte'
  import { crearFicha } from './ficha.svelte.ts'
  import { ESTADOS_CASO, PRIORIDADES, diaDe } from './formato.ts'
  import type { FichaCaso } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id!)
  const ficha = crearFicha(() => m.api.get<FichaCaso>(`/casos/${id}`))
  let ventana = $state<'' | 'editar' | 'tarea' | 'eliminar'>('')
  const cerrar = () => (ventana = '')
  const listo = () => { cerrar(); ficha.recargar() }

  const c = $derived(ficha.valor?.caso)
  const estado = $derived(ESTADOS_CASO[c?.estado ?? 'nuevo']!)
  const edita = $derived(m.puede('crm.editar'))
  const mover = (e: string, bien: string) => ficha.hacer(() => m.api.put(`/casos/${id}/estado`, { estado: e }), bien)
  const opciones = $derived([
    ...(edita ? [{ texto: 'Modificar', alElegir: () => { ventana = 'editar' } }] : []),
    ...(m.puede('crm.eliminar') ? [{ texto: 'Eliminar', peligro: true, alElegir: () => { ventana = 'eliminar' } }] : []),
  ])
</script>

{#if ficha.error}<Aviso tipo="error">{ficha.error}</Aviso>{/if}
{#if ficha.valor && c}
  <Cabecera titulo="#{c.numero} {c.asunto}">
    {#if edita}
      {#if c.estado === 'resuelto'}<Boton onclick={() => mover('en_curso', 'Caso reabierto')}>Reabrir</Boton>
      {:else}
        {#if c.estado === 'en_curso' && c.responsable}<Boton onclick={() => mover('esperando', 'El caso espera al cliente')}>Esperar al cliente</Boton>
        {:else}<Boton onclick={() => mover('en_curso', 'Caso en curso')}>Atender</Boton>{/if}
        <Boton tono="principal" onclick={() => mover('resuelto', 'Caso resuelto')}>Resolver</Boton>
      {/if}
    {/if}
    {#if opciones.length}<Menu etiqueta="Más acciones" {opciones} />{/if}
  </Cabecera>

  <div class="dos">
    <div>
      <Panel titulo={c.contacto}>
        {#snippet acciones()}<Estado tipo={estado.tipo}>{estado.texto}</Estado>{/snippet}
        {#if c.descripcion}<p class="texto">{c.descripcion}</p>{/if}
        <Contactar {m} cliente={c.contacto} telefono={c.telefono} vinculo={{ caso_id: id }} alCambiar={ficha.recargar} />
        <Detalle datos={[{ nombre: 'Prioridad', valor: PRIORIDADES.find((p) => p.id === c.prioridad)?.texto }, { nombre: 'Responsable', valor: c.responsable_nombre ?? 'En la cola' }, { nombre: 'Creado', valor: escribirFecha(diaDe(c.creado_en)) }, ...(c.resuelto_en ? [{ nombre: 'Resuelto', valor: escribirFecha(diaDe(c.resuelto_en)) }] : [])]} />
        <a href={m.enlace(`/clientes/${c.contacto_id}`)}>Ver la ficha del cliente</a>
      </Panel>
      <Panel titulo="Tareas">
        {#snippet acciones()}{#if edita}<Boton onclick={() => (ventana = 'tarea')}>Nueva tarea</Boton>{/if}{/snippet}
        {#if ficha.valor.tareas.length}<ListaTareas {m} tareas={ficha.valor.tareas} conVinculo={false} alCambiar={ficha.recargar} />{:else}<p>No hay tareas pendientes.</p>{/if}
      </Panel>
    </div>
    <Historia {m} historia={ficha.valor.historia} vinculo={{ caso_id: id }} alCambiar={ficha.recargar} />
  </div>

  {#if ventana === 'editar'}<VentanaCaso {m} caso={c} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'tarea'}<VentanaTarea {m} vinculo={{ caso_id: id }} alGuardar={listo} alCerrar={cerrar} />
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar este caso?" detalle="El caso #{c.numero} se borrará con sus tareas y notas, y no se podrá recuperar." accion="Eliminar"
      alConfirmar={async () => { await m.api.delete(`/casos/${id}`); m.ir('/casos') }} alCerrar={cerrar} />
  {/if}
{:else if !ficha.error}<Cargando />{/if}

<style>
  .dos { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: start; gap: var(--e4); }
  .dos > div { display: grid; gap: var(--e4); min-width: 0; }
  p { margin: 0; color: var(--texto-suave); }
  .texto { margin-bottom: var(--e3); color: var(--texto); white-space: pre-wrap; overflow-wrap: anywhere; }
  @media (max-width: 1023px) { .dos { grid-template-columns: minmax(0, 1fr); } }
</style>
