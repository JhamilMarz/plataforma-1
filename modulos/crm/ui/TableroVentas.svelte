<!-- Una columna por etapa. En computadora las tarjetas se arrastran; con
     teclado o en el celular se mueven desde su menú. -->
<script lang="ts">
  import { Aviso, Avatar, Cargando, Icono, Menu, comoError, hoy, notificar, type ContextoModulo } from '@plataforma/ui'
  import VentanaCierre from './VentanaCierre.svelte'
  import { mirada, usarBase } from './base.svelte.ts'
  import { cercano, diaDe, diasEntre, espero, redondo } from './formato.ts'
  import type { Oportunidad, Tablero } from './tipos.gen.ts'

  let { m, busca, alAgregar, alVerTodas }: { m: ContextoModulo; busca: string; alAgregar: (etapa: string) => void; alVerTodas: () => void } = $props()
  const base = usarBase(() => m)
  const edita = $derived(m.puede('crm.editar'))

  let datos = $state.raw<Tablero | null>(null)
  let error = $state('')
  let pedido = 0
  async function cargar(filtros: Record<string, string>) {
    const este = ++pedido
    try {
      const t = await m.api.get<Tablero>('/oportunidades/tablero', filtros)
      if (este === pedido) [datos, error] = [t, '']
    } catch (e) {
      if (este === pedido) error = comoError(e).message
    }
  }
  const filtros = $derived({ q: busca, responsable: mirada.quien })
  $effect(() => {
    const f = filtros
    const espera = setTimeout(() => cargar(f), f.q ? 250 : 0)
    return () => clearTimeout(espera)
  })

  const columnas = $derived(base.etapas.map((e) => {
    const suma = datos?.columnas.find((c) => c.etapa_id === e.id)
    return { ...e, cantidad: suma?.cantidad ?? 0, monto: suma?.monto ?? '0', ventas: datos?.oportunidades.filter((o) => o.etapa_id === e.id) ?? [] }
  }))

  let arrastrada = $state<Oportunidad | null>(null)
  let sobre = $state('')
  let cierre = $state<{ venta: Oportunidad; estado: 'ganada' | 'perdida' } | null>(null)

  async function mover(o: Oportunidad, etapa: string) {
    if (o.etapa_id === etapa || !datos) return
    // Se ve al instante. Los totales llegan del servidor.
    datos = { ...datos, oportunidades: datos.oportunidades.map((x) => (x.id === o.id ? { ...x, etapa_id: etapa, etapa_desde: new Date().toISOString() } : x)) }
    try {
      await m.api.put(`/oportunidades/${o.id}/etapa`, { etapa_id: etapa })
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    }
    await cargar(filtros)
  }
  function soltar(e: DragEvent, destino: string) {
    e.preventDefault()
    const o = arrastrada
    arrastrada = null
    sobre = ''
    if (!o) return
    if (destino === 'ganada' || destino === 'perdida') cierre = { venta: o, estado: destino }
    else mover(o, destino)
  }
  const zona = (destino: string) => ({
    ondragover: (e: DragEvent) => { if (arrastrada) { e.preventDefault(); sobre = destino } },
    ondragleave: (e: DragEvent) => { if (!(e.currentTarget as Element).contains(e.relatedTarget as Node | null)) sobre = '' },
    ondrop: (e: DragEvent) => soltar(e, destino),
  })
  function tomar(e: DragEvent, o: Oportunidad) {
    e.dataTransfer!.effectAllowed = 'move'
    e.dataTransfer!.setData('text/plain', o.titulo)
    // Después de que el navegador copie la tarjeta: mover el DOM antes cancela.
    setTimeout(() => (arrastrada = o))
  }
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !datos || !base.lista}
  {#if !error}<Cargando />{/if}
{:else}
  <div class="tablero">
    {#each columnas as c (c.id)}
      <section aria-label={c.nombre} class={{ sobre: sobre === c.id }} {...zona(c.id)}>
        <header>
          <h2>{c.nombre} <span>{c.cantidad}</span></h2>
          <small>{redondo(c.monto, base.moneda)}</small>
          {#if edita}<button type="button" aria-label="Agregar en {c.nombre}" onclick={() => alAgregar(c.id)}><Icono nombre="mas" medida={18} /></button>{/if}
        </header>
        <ul>
          {#each c.ventas as o (o.id)}
            {const dias = $derived(diasEntre(diaDe(o.etapa_desde), hoy()))}
            <li draggable={edita} class={{ ida: arrastrada?.id === o.id }} ondragstart={(e) => tomar(e, o)} ondragend={() => { arrastrada = null; sobre = '' }}>
              <a href={m.enlace(`/ventas/${o.id}`)} draggable="false">{o.titulo}</a>
              <p>{o.contacto}{o.empresa ? ` · ${o.empresa}` : ''}</p>
              <div>
                <strong>{redondo(o.monto, base.moneda)}</strong>
                {#if !o.proxima}<small class="alerta">Sin próximo paso</small>
                {:else if o.proxima < hoy()}<small class="mal">Tarea atrasada</small>
                {:else}<small>{cercano(o.proxima, hoy()) ? `Tarea ${cercano(o.proxima, hoy())}` : ''}</small>{/if}
                <span title={o.responsable_nombre}><Avatar nombre={o.responsable_nombre} /></span>
              </div>
              {#if o.espera_desde}<small class="mal">Espera respuesta hace {espero(o.espera_desde)}</small>{/if}
              {#if dias >= 14}<small class="alerta">{dias} días en esta etapa</small>{/if}
              {#if edita}
                <span class="menu"><Menu etiqueta="Mover {o.titulo}" titulo="Mover a" opciones={[
                  ...base.etapas.filter((e) => e.id !== o.etapa_id).map((e) => ({ texto: e.nombre, alElegir: () => mover(o, e.id) })),
                  { texto: 'Ganada', alElegir: () => (cierre = { venta: o, estado: 'ganada' }) },
                  { texto: 'Perdida', alElegir: () => (cierre = { venta: o, estado: 'perdida' }) },
                ]} /></span>
              {/if}
            </li>
          {/each}
        </ul>
        {#if c.cantidad > c.ventas.length && c.ventas.length > 0}<button type="button" class="todas" onclick={alVerTodas}>Ver las {c.cantidad} en la lista</button>{/if}
      </section>
    {/each}
  </div>
  {#if arrastrada}
    <div class="cierre">
      <div role="group" aria-label="Soltar para ganar" class={['bien', { sobre: sobre === 'ganada' }]} {...zona('ganada')}>Ganada</div>
      <div role="group" aria-label="Soltar para perder" class={['mal', { sobre: sobre === 'perdida' }]} {...zona('perdida')}>Perdida</div>
    </div>
  {/if}
{/if}

{#if cierre}<VentanaCierre {m} venta={cierre.venta} estado={cierre.estado} alGuardar={() => { cierre = null; cargar(filtros) }} alCerrar={() => (cierre = null)} />{/if}

<style>
  .tablero { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(15.5rem, 1fr); gap: var(--e3); margin: 0 calc(-1 * var(--margen, 0px)); padding: 0 var(--margen, 0px) var(--e3); overflow-x: auto; }
  section { display: flex; flex-direction: column; min-width: 0; min-height: 60dvh; padding: var(--e2); border: 1px solid transparent; border-radius: var(--radio); background: var(--tenue); }
  section.sobre { border-color: var(--acento); }
  header { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; padding: var(--e1) var(--e1) var(--e2); }
  h2 { margin: 0; font-size: 0.9375rem; font-weight: 600; overflow-wrap: anywhere; }
  h2 span { color: var(--texto-suave); font-weight: 400; }
  header small { grid-row: 2; }
  header button { grid-row: 1 / 3; grid-column: 2; display: grid; place-items: center; width: var(--control); height: var(--control); border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  header button:hover { background: var(--borde); }
  small { color: var(--texto-suave); font-size: 0.8125rem; }
  ul { display: grid; align-content: start; gap: var(--e2); margin: 0; padding: 0; list-style: none; }
  li { position: relative; padding: var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  li[draggable='true'] { cursor: grab; }
  li.ida { opacity: 0.4; }
  li > a { display: block; padding-right: 2rem; color: inherit; font-weight: 550; text-decoration: none; overflow-wrap: anywhere; }
  li > a:hover { text-decoration: underline; }
  p { margin: 0; color: var(--texto-suave); font-size: 0.875rem; overflow-wrap: anywhere; }
  li > div { display: flex; flex-wrap: wrap; align-items: center; gap: 0 var(--e2); margin-top: var(--e2); }
  li > div span { margin-left: auto; }
  .menu { position: absolute; top: 0; right: 0; }
  .alerta { color: var(--alerta); }
  .mal { color: var(--peligro); }
  .todas { margin-top: var(--e2); min-height: var(--control); border: 0; background: none; color: var(--acento); cursor: pointer; }
  .cierre { position: fixed; inset: auto 0 calc(var(--e4) + var(--pie, 0px)); z-index: 5; display: flex; justify-content: center; gap: var(--e4); pointer-events: none; }
  .cierre > div { pointer-events: auto; display: grid; place-items: center; width: min(16rem, 40vw); height: 4.5rem; border: 2px dashed currentColor; border-radius: calc(var(--radio) * 2); background: var(--superficie); box-shadow: var(--sombra); font-weight: 650; }
  .cierre .bien { color: var(--bien); }
  .cierre .sobre { border-style: solid; background: var(--tenue); }
  @media (max-width: 599px) {
    .tablero { grid-auto-columns: 84vw; scroll-snap-type: x mandatory; scroll-padding: var(--margen, 0px); }
    section { scroll-snap-align: start; }
  }
</style>
