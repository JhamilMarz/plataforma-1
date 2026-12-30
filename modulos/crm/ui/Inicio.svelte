<!-- Qué hacer hoy y cómo va el mes. -->
<script lang="ts">
  import { Aviso, Barras, Boton, Cabecera, Cargando, Indicador, Panel, Progreso, Ranking, Tablero, escribirFecha, hoy, type ContextoModulo } from '@plataforma/ui'
  import Contactar from './Contactar.svelte'
  import ListaTareas from './ListaTareas.svelte'
  import Quien from './Quien.svelte'
  import VentanaTarea from './VentanaTarea.svelte'
  import VentanaVenta from './VentanaVenta.svelte'
  import { mirada, usarBase } from './base.svelte.ts'
  import { crearFicha } from './ficha.svelte.ts'
  import { cambio, dinero, espero, nombreMes, porcentaje, redondo } from './formato.ts'
  import type { Resumen } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  const ficha = crearFicha(() => m.api.get<Resumen>('/resumen', { hoy: hoy(), responsable: mirada.quien }))
  let vendiendo = $state(false)
  let tareaPara = $state<string | null>(null)

  const r = $derived(ficha.valor)
  const ganado = $derived(Number(r?.meses.at(-1)?.monto ?? 0))
  const meta = $derived(Number(r?.meta ?? 0))
  const plata = (n: number) => redondo(n, base.moneda)
  const embudo = $derived(base.etapas.map((e) => {
    const c = r?.columnas.find((x) => x.etapa_id === e.id)
    return { nombre: `${e.nombre} (${c?.cantidad ?? 0})`, valor: Number(c?.monto ?? 0) }
  }))
  const nuevo = $derived(r && r.abiertas === 0 && r.tareas.length === 0 && r.meses.every((x) => x.cantidad === 0))
  const pendientes = $derived((r?.tareas_hoy ?? 0) + (r?.atrasadas ?? 0))
</script>

<Cabecera titulo="Hola, {m.usuario.nombre.split(' ')[0]}" accion={m.puede('crm.editar') ? { texto: 'Nueva venta', onclick: () => (vendiendo = true) } : undefined}><Quien {m} /></Cabecera>

{#if ficha.error}<Aviso tipo="error">{ficha.error}</Aviso>{/if}
{#if !r}
  {#if !ficha.error}<Cargando />{/if}
{:else}
  {#if nuevo}
    <div class="aviso"><Aviso>Todavía no hay ventas. Registra la primera con el botón «Nueva venta»: el cliente se agrega en el mismo paso.</Aviso></div>
  {/if}
  <Tablero>
    {#if r.esperando.length}
      <Panel titulo="Por responder" detalle="{r.esperan} {r.esperan === 1 ? 'cliente espera' : 'clientes esperan'}" ancho={4}>
        {#each r.esperando as o (o.id)}
          <div class="fila">
            <span><a href={m.enlace(`/ventas/${o.id}`)}>{o.contacto}: {o.titulo}</a><small class="tarde">Hace {espero(o.espera_desde ?? '')}{o.responsable === m.usuario.id ? '' : ` · ${o.responsable_nombre}`}</small></span>
            <Contactar {m} cliente={o.contacto} telefono={o.telefono} venta={o.titulo} vinculo={{ oportunidad_id: o.id }} espera breve alCambiar={ficha.recargar} />
          </div>
        {/each}
      </Panel>
    {/if}
    <Indicador etiqueta="Ganado este mes" valor={plata(ganado)} cambio={cambio(ganado, Number(r.meses.at(-2)?.monto ?? 0))} href={m.enlace('/reportes')} />
    <Indicador etiqueta="Ventas abiertas ({r.abiertas})" valor={plata(Number(r.monto_abierto))} href={m.enlace('/ventas')} />
    <Indicador etiqueta="Pronóstico" valor={plata(Number(r.pronostico))} />
    <Indicador etiqueta="Casos en la cola" valor={String(r.casos_en_cola)} href={m.enlace('/casos')} />
    {#if meta > 0}
      <Panel ancho={4}>
        <Progreso etiqueta="Meta del mes" valor={Math.min(ganado, meta)} maximo={meta} texto="{porcentaje(ganado, meta)} % de {plata(meta)}" />
      </Panel>
    {/if}

    <Panel titulo="Para hoy" detalle={pendientes ? `${pendientes} por hacer${r.atrasadas ? `, ${r.atrasadas} de días anteriores` : ''}` : undefined}>
      {#snippet acciones()}{#if m.puede('crm.editar')}<Boton onclick={() => (tareaPara = '')}>Nueva tarea</Boton>{/if}{/snippet}
      {#if r.tareas.length}
        <ListaTareas {m} tareas={r.tareas} alCambiar={ficha.recargar} />
        {#if pendientes > r.tareas.length}<p><a href={m.enlace('/tareas')}>Ver las {pendientes}</a></p>{/if}
      {:else}<p>Estás al día.</p>{/if}
    </Panel>
    <Panel titulo="Ventas sin próximo paso" detalle="Nadie tiene una tarea para avanzarlas">
      {#each r.sin_paso as o (o.id)}
        <div class="fila">
          <span><a href={m.enlace(`/ventas/${o.id}`)}>{o.titulo}</a><small>{o.contacto} · {dinero(o.monto, base.moneda)}</small></span>
          {#if m.puede('crm.editar')}<Boton onclick={() => (tareaPara = o.id)}>Agendar</Boton>{/if}
        </div>
      {:else}<p>Todas tienen una tarea pendiente.</p>{/each}
    </Panel>
    {#if r.inactivos.length}
      <Panel titulo="Dejaron de comprar" detalle="Compraban, y llevan {base.diasInactivo} días o más sin hacerlo" ancho={4}>
        {#each r.inactivos as c (c.id)}
          <div class="fila">
            <span><a href={m.enlace(`/clientes/${c.id}`)}>{c.nombre}</a><small>Compró {dinero(c.comprado, base.moneda)}. Última vez: {escribirFecha(c.ultima_compra)}</small></span>
            <Contactar {m} cliente={c.nombre} telefono={c.telefono} vinculo={{ contacto_id: c.id }} breve alCambiar={ficha.recargar} />
          </div>
        {/each}
      </Panel>
    {/if}
    <Panel titulo="Ganado por mes">
      <Barras titulo="Ganado por mes" categorias={r.meses.map((x) => nombreMes(x.mes))} series={[{ nombre: 'Ganado', valores: r.meses.map((x) => Number(x.monto)) }]} formato={plata} />
    </Panel>
    <Panel titulo="Ventas abiertas por etapa">
      <Ranking titulo="Ventas abiertas por etapa" filas={embudo} formato={plata} />
    </Panel>
  </Tablero>
{/if}

{#if vendiendo}<VentanaVenta {m} alGuardar={(id) => { vendiendo = false; m.ir(`/ventas/${id}`) }} alCerrar={() => (vendiendo = false)} />{/if}
{#if tareaPara !== null}<VentanaTarea {m} vinculo={{ oportunidad_id: tareaPara }} alGuardar={() => { tareaPara = null; ficha.recargar() }} alCerrar={() => (tareaPara = null)} />{/if}

<style>
  .aviso { margin-bottom: var(--e4); }
  p { margin: var(--e2) 0 0; color: var(--texto-suave); }
  .fila { display: flex; align-items: center; justify-content: space-between; gap: var(--e3); padding: var(--e2) 0; border-bottom: 1px solid var(--borde); }
  .fila:last-child { border-bottom: 0; }
  .fila span { min-width: 0; overflow-wrap: anywhere; }
  .fila a { color: inherit; font-weight: 550; text-decoration: none; }
  .fila a:hover { text-decoration: underline; }
  .tarde { color: var(--peligro); }
  small { display: block; color: var(--texto-suave); font-size: 0.875rem; }
</style>
