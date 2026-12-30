<!-- Crear o modificar una venta o compra, en una sola pantalla. -->
<script lang="ts">
  import { Area, Aviso, Boton, Cabecera, Campo, Cargando, Fecha, Icono, Seleccion, SeleccionBuscable, comoError, hoy, notificar, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import BuscarProducto from './BuscarProducto.svelte'
  import EditarContacto from './EditarContacto.svelte'
  import { dinero } from './dinero.ts'
  import { cantidad, centavos, editable, enviar } from './numeros.ts'
  import { MEDIOS, TIPOS, numeroDe, type Tipo } from './textos.ts'
  import type { Almacen, Contacto, DatosOrden, Encontrado, Orden, Sugerencia } from './tipos.gen.ts'

  let { m, tipo, id = '', copiar = false, reponer = false }: { m: ContextoModulo; tipo: Tipo; id?: string; copiar?: boolean; reponer?: boolean } = $props()
  const t = $derived(TIPOS[tipo])

  interface Fila { articulo_id: string; nombre: string; sku: string; unidad: string; hay: string; cantidad: string; precio: string }
  let filas = $state<Fila[]>([])
  let contacto = $state({ id: '', nombre: '' })
  let almacenes = $state.raw<Almacen[]>([])
  let almacen = $state('')
  let fecha = $state(hoy())
  let nota = $state('')
  let descuento = $state('')
  let medioPago = $state('')
  let paga = $state('')
  let previa = $state.raw<Orden>()
  let listo = $state(false)
  let error = $state('')
  let campos = $state.raw<Record<string, string>>({})
  let ocupado = $state(false)
  let creando = $state(false)
  let buscador = $state<BuscarProducto>()
  // Repetir el envío con la misma clave no crea dos veces lo mismo.
  const clave = crypto.randomUUID()

  const modifica = $derived(Boolean(id) && !copiar)
  const subtotal = $derived(filas.reduce((s, f) => s + centavos(f.cantidad, f.precio), 0))
  const total = $derived(subtotal - centavos('1', descuento))

  async function cargar() {
    try {
      const [ws, o, reponerEstos] = await Promise.all([
        m.api.get<Almacen[]>('/almacenes'),
        id ? m.api.get<Orden>(`${t.ruta}/${id}`) : undefined,
        reponer ? m.api.get<Sugerencia[]>('/articulos/reponer') : undefined,
      ])
      almacenes = ws.filter((w) => w.activo)
      almacen = almacenes.find((w) => w.principal)?.id ?? ''
      if (o) {
        contacto = { id: o.contacto_id ?? '', nombre: o.contacto }
        if (almacenes.some((w) => w.id === o.almacen_id)) almacen = o.almacen_id
        descuento = Number(o.descuento) ? editable(o.descuento) : ''
        filas = o.lineas.map((l) => ({ articulo_id: l.articulo_id, nombre: l.descripcion, sku: l.sku, unidad: l.unidad, hay: l.existencia, cantidad: editable(l.cantidad), precio: editable(l.precio) }))
        if (!copiar) {
          previa = o
          fecha = o.fecha
          nota = o.nota
        }
      }
      if (reponerEstos) filas = reponerEstos.filter((s) => Number(s.comprar) > 0).map((s) => ({ ...fila(s), cantidad: editable(s.comprar) }))
      listo = true
    } catch (e) {
      error = comoError(e).message
    }
  }
  cargar()

  const fila = (p: Encontrado): Fila => ({ articulo_id: p.id, nombre: p.nombre, sku: p.sku, unidad: p.unidad, hay: p.disponible, cantidad: '1', precio: editable(tipo === 'compra' ? (p.costo ?? '0') : p.precio) })

  function agregar(p: Encontrado) {
    campos = {}
    const ya = filas.find((f) => f.articulo_id === p.id)
    // Leer dos veces el mismo código suma uno más.
    if (ya) ya.cantidad = editable(String(Number(((Number(enviar(ya.cantidad)) || 0) + 1).toFixed(3))))
    else filas.push(fila(p))
  }

  async function buscarContacto(q: string) {
    const { items } = await m.api.get<Pagina<Contacto>>(t.contactos, { q, limite: 20 })
    return items.map((c) => ({ id: c.id, texto: c.nombre, detalle: c.documento || c.telefono }))
  }

  async function guardar(accion: string) {
    if (ocupado) return
    ocupado = true
    error = ''
    campos = {}
    const datos: DatosOrden = {
      clave, contacto_id: contacto.id, almacen_id: almacen, fecha, nota, descuento: enviar(descuento), accion, version: previa?.version ?? 0,
      pagos: medioPago && accion !== 'borrador' ? [{ medio: medioPago, importe: enviar(paga) }] : [],
      lineas: filas.map((f) => ({ articulo_id: f.articulo_id, cantidad: enviar(f.cantidad), precio: enviar(f.precio) })),
    }
    try {
      const o = await (modifica ? m.api.put<Orden>(`${t.ruta}/${id}`, datos) : m.api.post<Orden>(t.ruta, datos))
      notificar(`${numeroDe(tipo, o.numero)}: ${t.estados[o.estado as keyof typeof t.estados].toLowerCase()}`)
      m.ir(`${t.ruta}/${o.id}`)
    } catch (e) {
      const x = comoError(e)
      error = x.message
      campos = x.campos
      scrollTo({ top: 0, behavior: 'smooth' })
    } finally {
      ocupado = false
    }
  }
  const alPulsarEnter = (e: KeyboardEvent) => {
    if (e.key !== 'Enter') return
    e.preventDefault()
    buscador?.enfocar()
  }
</script>

<Cabecera titulo={previa ? `Modificar ${numeroDe(tipo, previa.numero)}` : reponer ? 'Compra para reponer' : t.nueva} />

{#if error}<div class="aviso"><Aviso tipo="error">{error}</Aviso></div>{/if}
{#if !listo}
  {#if !error}<Cargando filas={4} />{/if}
{:else}
  <form onsubmit={(e) => { e.preventDefault(); guardar('completar') }} novalidate>
    <div class="datos">
      <div class="contacto">
        <SeleccionBuscable etiqueta="{t.contacto} (opcional)" bind:valor={contacto.id} texto={contacto.nombre} error={campos.contacto_id} buscar={buscarContacto} />
        <button type="button" onclick={() => (creando = true)}><Icono nombre="mas" medida={16} />{t.contacto} nuevo</button>
      </div>
      <Fecha etiqueta="Fecha" obligatorio bind:valor={fecha} error={campos.fecha} max={hoy()} />
      {#if almacenes.length > 1}
        <Seleccion etiqueta={tipo === 'venta' ? 'Sale de' : 'Entra a'} obligatorio bind:valor={almacen} error={campos.almacen_id} opciones={almacenes.map((w) => ({ id: w.id, texto: w.nombre }))} />
      {/if}
    </div>

    <BuscarProducto bind:this={buscador} {m} compra={tipo === 'compra'} error={campos.lineas} alElegir={agregar} />

    {#if reponer && filas.length === 0}<Aviso>No hace falta comprar nada: lo que está bajo su mínimo ya viene en camino.</Aviso>{/if}
    {#if filas.length > 0}
      <ul>
        {#each filas as f, i (f.articulo_id)}
          <li>
            <div class="nombre">
              <strong>{f.nombre}</strong>
              <small>{f.sku}{#if tipo === 'venta'} · {cantidad(f.hay)} {f.unidad} disponibles{/if}</small>
            </div>
            <label><span>Cantidad ({f.unidad})</span><input class="control" bind:value={f.cantidad} inputmode="decimal" autocomplete="off" aria-label="Cantidad de {f.nombre}" onfocus={(e) => e.currentTarget.select()} onkeydown={alPulsarEnter} /></label>
            <label><span>{tipo === 'venta' ? 'Precio' : 'Costo'}</span><input class="control" bind:value={f.precio} inputmode="decimal" autocomplete="off" aria-label="Precio de {f.nombre}" onfocus={(e) => e.currentTarget.select()} onkeydown={alPulsarEnter} /></label>
            <b>{dinero(m.empresa, centavos(f.cantidad, f.precio) / 100)}</b>
            <button type="button" class="quitar" aria-label="Quitar {f.nombre}" title="Quitar" onclick={() => { filas.splice(i, 1); campos = {} }}><Icono nombre="cerrar" medida={18} /></button>
            {#if campos[`lineas.${i}`]}<p class="error">{campos[`lineas.${i}`]}</p>
            {:else if tipo === 'venta' && Number(enviar(f.cantidad)) > Number(f.hay)}<p>Pides más de lo disponible.</p>{/if}
          </li>
        {/each}
      </ul>
    {/if}

    <div class="pie">
      <Area etiqueta="Nota (opcional)" bind:valor={nota} error={campos.nota} />
      <div class="totales">
        <p><span>Subtotal</span><span>{dinero(m.empresa, subtotal / 100)}</span></p>
        <Campo etiqueta="Descuento" bind:valor={descuento} error={campos.descuento} inputmode="decimal" autocomplete="off" placeholder="0" />
        <p class="total"><span>Total</span><span>{dinero(m.empresa, total / 100)}</span></p>
        {#if previa && Number(previa.pagado)}<p><span>Ya pagado</span><span>{dinero(m.empresa, previa.pagado)}</span></p>{/if}
        <Seleccion etiqueta="Pago" bind:valor={medioPago} error={campos.pagos} vacio={tipo === 'venta' ? 'Queda por cobrar' : 'Queda por pagar'} opciones={MEDIOS} />
        {#if medioPago}<Campo etiqueta="Cuánto" bind:valor={paga} inputmode="decimal" autocomplete="off" placeholder="Todo" ayuda="Vacío es todo lo que falta." />{/if}
      </div>
    </div>

    <div class="botones">
      <Boton tono="principal" type="submit" disabled={ocupado || !filas.length}>{t.completar}</Boton>
      <Boton onclick={() => guardar('confirmar')} disabled={ocupado || !filas.length}>{t.confirmar}</Boton>
      {#if previa?.estado !== 'confirmada'}<Boton onclick={() => guardar('borrador')} disabled={ocupado || !filas.length}>{t.borrador}</Boton>{/if}
      <Boton href={m.enlace(id ? `${t.ruta}/${id}` : t.ruta)}>Cancelar</Boton>
    </div>
  </form>
{/if}

{#if creando}
  <EditarContacto {m} {tipo} alCerrar={() => (creando = false)} alGuardar={(c) => { contacto = { id: c.id, nombre: c.nombre }; creando = false }} />
{/if}

<style>
  .aviso { margin-bottom: var(--e4); }
  form { display: grid; gap: var(--e4); }
  .datos { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1fr); gap: var(--e4); align-items: start; }
  .contacto { display: grid; gap: var(--e1); min-width: 0; }
  .contacto button { justify-self: start; display: inline-flex; align-items: center; gap: var(--e1); padding: var(--e1) 0; border: 0; background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
  ul { margin: 0; padding: 0; list-style: none; border-top: 1px solid var(--borde); }
  li { display: grid; grid-template-columns: minmax(0, 1fr) 8rem 9rem 8rem var(--control); gap: var(--e1) var(--e3); align-items: center; padding: var(--e3) 0; border-bottom: 1px solid var(--borde); }
  .nombre strong { display: block; font-weight: 550; overflow-wrap: anywhere; }
  small { color: var(--texto-suave); font-size: 0.8125rem; }
  li label { display: grid; gap: 2px; }
  li label span { color: var(--texto-suave); font-size: 0.8125rem; }
  li input { width: 100%; min-height: var(--control); padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); text-align: right; font-variant-numeric: tabular-nums; }
  li b { text-align: right; font-weight: 600; font-variant-numeric: tabular-nums; }
  li p { grid-column: 1 / -1; margin: 0; color: var(--alerta); font-size: 0.875rem; }
  li p.error { color: var(--peligro); }
  .quitar { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: var(--radio); background: none; color: var(--texto-suave); cursor: pointer; }
  .quitar:hover { background: var(--tenue); color: var(--peligro); }
  .pie { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 20rem); gap: var(--e5); align-items: start; }
  .totales { display: grid; gap: var(--e3); }
  .totales p { display: flex; justify-content: space-between; margin: 0; font-variant-numeric: tabular-nums; }
  .total { padding-top: var(--e3); border-top: 1px solid var(--borde); font-size: 1.1875rem; font-weight: 650; }
  .botones { position: sticky; bottom: 0; display: flex; flex-wrap: wrap; gap: var(--e2); margin-inline: calc(-1 * var(--margen, 0px)); padding: var(--e3) var(--margen, 0px); border-top: 1px solid var(--borde); background: var(--fondo); }
  @media (max-width: 767px) {
    .datos, .pie { grid-template-columns: minmax(0, 1fr); }
    li { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) var(--control); }
    .nombre { grid-column: 1 / 3; grid-row: 1; }
    .quitar { grid-column: 3; grid-row: 1; }
    li b { grid-column: 1 / -1; }
    .botones { display: grid; grid-template-columns: 1fr 1fr; }
    .botones > :global(*) { padding-inline: var(--e2); white-space: normal; }
  }
</style>
