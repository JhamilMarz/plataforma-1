<!-- Venta de mostrador: elegir, cobrar con un toque y seguir con el siguiente. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Icono, Seleccion, SeleccionBuscable, Ventana, comoError, hoy, type ContextoModulo, type ErrorApi, type Pagina } from '@plataforma/ui'
  import BuscarProducto from './BuscarProducto.svelte'
  import EditarContacto from './EditarContacto.svelte'
  import Foto from './Foto.svelte'
  import Hoja from './Hoja.svelte'
  import { dinero } from './dinero.ts'
  import { cantidad, centavos, editable, enviar } from './numeros.ts'
  import { MEDIOS, numeroDe, whatsapp } from './textos.ts'
  import type { Almacen, Contacto, DatosOrden, Encontrado, MiCaja, Orden } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  interface Fila { p: Encontrado; cantidad: string; precio: string }
  let filas = $state<Fila[]>([])
  let contacto = $state({ id: '', nombre: '' })
  let descuento = $state('')
  let recibe = $state('')
  let rapidos = $state.raw<Encontrado[]>([])
  let almacenes = $state.raw<Almacen[]>([])
  let almacen = $state('')
  let caja = $state.raw<MiCaja>()
  let ventana = $state<'mixto' | ''>('')
  let creando = $state(false)
  let partes = $state<Record<string, string>>({})
  let hecha = $state.raw<{ o: Orden; cambio: number }>()
  let error = $state.raw<ErrorApi>()
  let ocupado = $state(false)
  let buscador = $state<BuscarProducto>()
  let hoja = $state<Hoja>()
  // Repetir el envío con la misma clave no vende dos veces.
  let clave = crypto.randomUUID()

  const total = $derived(filas.reduce((s, f) => s + centavos(f.cantidad, f.precio), 0) - centavos('1', descuento))
  const cambio = $derived(recibe.trim() ? centavos('1', recibe) - total : 0)
  const repartido = $derived(MEDIOS.reduce((s, x) => s + centavos('1', partes[x.id] ?? ''), 0))
  const plata = (c: number) => dinero(m.empresa, c / 100)

  const traerRapidos = () => m.api.get<Encontrado[]>('/articulos/buscar').then((r) => { rapidos = r }, (e) => { error = comoError(e) })
  traerRapidos()
  // svelte-ignore state_referenced_locally
  m.api.get<MiCaja>('/caja').then((r) => (caja = r), () => {})
  // svelte-ignore state_referenced_locally
  m.api.get<Almacen[]>('/almacenes').then((ws) => {
    almacenes = ws.filter((w) => w.activo)
    almacen = almacenes.find((w) => w.principal)?.id ?? ''
  }, () => {})

  function agregar(p: Encontrado) {
    hecha = undefined
    error = undefined
    const ya = filas.find((f) => f.p.id === p.id)
    if (ya) sumar(ya, 1)
    else filas.unshift({ p, cantidad: '1', precio: editable(p.precio) })
  }
  function sumar(f: Fila, n: number) {
    const v = Number(((Number(enviar(f.cantidad)) || 0) + n).toFixed(3))
    if (v > 0) f.cantidad = editable(String(v))
    else filas = filas.filter((x) => x !== f)
  }
  async function buscarContacto(q: string) {
    const { items } = await m.api.get<Pagina<Contacto>>('/clientes', { q, limite: 20 })
    return items.map((c) => ({ id: c.id, texto: c.nombre, detalle: Number(c.saldo) > 0 ? `Debe ${dinero(m.empresa, c.saldo)}` : c.documento || c.telefono }))
  }

  async function cobrar(pagos: DatosOrden['pagos']) {
    if (ocupado) return
    ocupado = true
    error = undefined
    const esperado = total
    const datos: DatosOrden = {
      clave, contacto_id: contacto.id, almacen_id: almacen, fecha: hoy(), nota: '', descuento: enviar(descuento), accion: 'completar', version: 0, pagos,
      lineas: filas.map((f) => ({ articulo_id: f.p.id, cantidad: enviar(f.cantidad), precio: enviar(f.precio) })),
    }
    try {
      const o = await m.api.post<Orden>('/ventas', datos)
      hecha = { o, cambio: pagos.length === 1 && pagos[0]!.medio === 'efectivo' && !pagos[0]!.importe ? Math.max(0, cambio) : 0 }
      // El primer envío pudo llegar aunque se cortara la conexión.
      if (Math.round(Number(o.total) * 100) !== esperado) error = { message: `${numeroDe('venta', o.numero)} ya se había guardado antes de tu último cambio. Ábrela y revísala.` } as ErrorApi
      clave = crypto.randomUUID()
      filas = []
      partes = {}
      contacto = { id: '', nombre: '' }
      descuento = recibe = ventana = ''
      traerRapidos()
      if (matchMedia('(pointer: fine)').matches) buscador?.enfocar() // en el celular abriría el teclado
    } catch (e) {
      const x = comoError(e)
      if (ventana) throw x
      error = x
    } finally {
      ocupado = false
    }
  }
  const mixto = () => cobrar(MEDIOS.filter((x) => centavos('1', partes[x.id] ?? '') > 0).map((x) => ({ medio: x.id, importe: enviar(partes[x.id]!) })))
</script>

<Cabecera titulo="Vender">
  {#if caja}<Boton href={m.enlace('/caja')}>{caja.abierta ? 'Mi caja' : 'Abrir caja'}</Boton>{/if}
</Cabecera>

<div class="todo">
  <section class="elegir">
    <BuscarProducto bind:this={buscador} {m} compra={false} alElegir={agregar} />
    <div class="rapidos">
      {#each rapidos as p (p.id)}
        <button type="button" onclick={() => agregar(p)} class={{ sin: Number(p.disponible) <= 0 }}>
          <Foto {m} imagen={p.imagen} nombre={p.nombre} medida={44} />
          <span>{p.nombre}<small>{dinero(m.empresa, p.precio)} · {Number(p.disponible) > 0 ? `${cantidad(p.disponible)} ${p.unidad}` : 'agotado'}</small></span>
        </button>
      {/each}
    </div>
  </section>

  <section class="cuenta" aria-label="Cuenta">
    {#if error}
      <Aviso tipo="error">{Object.values(error.campos ?? {})[0] ?? error.message}</Aviso>
    {/if}
    {#if hecha}
      <div class="hecha" role="status">
        <strong><Icono nombre="listo" medida={20} />{numeroDe('venta', hecha.o.numero)} por {dinero(m.empresa, hecha.o.total)}</strong>
        {#if hecha.cambio > 0}<p class="cambio">Cambio: {plata(hecha.cambio)}</p>{/if}
        {#if Number(hecha.o.saldo) > 0}<p>{hecha.o.contacto} queda debiendo {dinero(m.empresa, hecha.o.saldo)}</p>{/if}
        <div>
          <Boton onclick={() => hoja?.sacar()}>Imprimir</Boton>
          <Boton href={whatsapp(m.empresa, 'venta', hecha.o)} target="_blank" rel="noreferrer">WhatsApp</Boton>
          <Boton href={m.enlace(`/ventas/${hecha.o.id}`)}>Ver venta</Boton>
        </div>
      </div>
      <Hoja bind:this={hoja} {m} tipo="venta" o={hecha.o} />
    {/if}
    {#if filas.length > 0}
      <ul>
        {#each filas as f (f.p.id)}
          <li>
            <div class="nombre">{f.p.nombre}{#if Number(enviar(f.cantidad)) > Number(f.p.disponible)}<small class="poco">Solo hay {cantidad(f.p.disponible)} {f.p.unidad}</small>{/if}</div>
            <b>{plata(centavos(f.cantidad, f.precio))}</b>
            <div class="cuanto">
              <button type="button" aria-label="Quitar uno de {f.p.nombre}" onclick={() => sumar(f, -1)}>−</button>
              <input bind:value={f.cantidad} inputmode="decimal" autocomplete="off" aria-label="Cantidad de {f.p.nombre}" onfocus={(e) => e.currentTarget.select()} />
              <button type="button" aria-label="Agregar uno de {f.p.nombre}" onclick={() => sumar(f, 1)}>+</button>
              <span>{f.p.unidad} ×</span>
              <input class="precio" bind:value={f.precio} inputmode="decimal" autocomplete="off" aria-label="Precio de {f.p.nombre}" onfocus={(e) => e.currentTarget.select()} />
            </div>
          </li>
        {/each}
      </ul>
      <div class="extras">
        <Campo etiqueta="Descuento" bind:valor={descuento} inputmode="decimal" autocomplete="off" placeholder="0" />
        <Campo etiqueta="Paga con" bind:valor={recibe} inputmode="decimal" autocomplete="off" placeholder="Para el cambio" />
        {#if almacenes.length > 1}<Seleccion etiqueta="Sale de" obligatorio bind:valor={almacen} opciones={almacenes.map((w) => ({ id: w.id, texto: w.nombre }))} />{/if}
      </div>
      <div class="cobrar">
        <p class="total"><span>Total</span><strong>{plata(total)}</strong></p>
        {#if recibe.trim()}<p class={{ cambio: true, poco: cambio < 0 }}>{cambio < 0 ? `Faltan ${plata(-cambio)}` : `Cambio: ${plata(cambio)}`}</p>{/if}
        <div class="medios">
          {#each MEDIOS as x, i (x.id)}
            <Boton tono={i === 0 ? 'principal' : undefined} disabled={ocupado || total < 0 || (i === 0 && cambio < 0)} onclick={() => cobrar([{ medio: x.id, importe: '' }])}>{x.texto}</Boton>
          {/each}
        </div>
        <Boton disabled={ocupado || total < 0} onclick={() => (ventana = 'mixto')}>Fiado o pago dividido</Boton>
      </div>
    {:else if !hecha}
      <p class="vacia">Lee un código de barras, escribe un nombre o toca un producto. Para cobrar, toca cómo te pagan.</p>
    {/if}
  </section>
</div>

{#if ventana === 'mixto'}
  <Ventana lado titulo="Fiado o pago dividido" accion={total - repartido > 0 ? `Vender y fiar ${plata(total - repartido)}` : 'Vender'} alGuardar={mixto} alCerrar={() => (ventana = '')}>
    {#snippet children(errores)}
      <p class="total"><span>Total</span><strong>{plata(total)}</strong></p>
      <SeleccionBuscable etiqueta="Cliente" bind:valor={contacto.id} texto={contacto.nombre} error={errores.contacto_id} buscar={buscarContacto} ayuda="Obligatorio si queda debiendo." />
      <Boton onclick={() => (creando = true)}>Cliente nuevo</Boton>
      {#each MEDIOS as x (x.id)}
        <Campo etiqueta={x.texto} bind:valor={() => partes[x.id] ?? '', (v) => (partes[x.id] = v)} inputmode="decimal" autocomplete="off" placeholder="0" />
      {/each}
      {#if errores.pagos}<Aviso tipo="error">{errores.pagos}</Aviso>{/if}
    {/snippet}
  </Ventana>
{/if}
<!-- Encima de la otra ventana, que sigue abierta con lo ya escrito. -->
{#if creando}<EditarContacto {m} tipo="venta" alCerrar={() => (creando = false)} alGuardar={(c) => { contacto = { id: c.id, nombre: c.nombre }; creando = false }} />{/if}

<style>
  .todo { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 24rem); gap: var(--e5); align-items: start; }
  .rapidos { display: grid; grid-template-columns: repeat(auto-fill, minmax(14rem, 1fr)); gap: var(--e2); margin-top: var(--e4); }
  .rapidos button { display: flex; align-items: center; gap: var(--e3); min-height: 3.75rem; padding: var(--e2); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); color: var(--texto); text-align: left; cursor: pointer; }
  .rapidos button:hover { background: var(--tenue); }
  .rapidos span { min-width: 0; overflow-wrap: anywhere; }
  .rapidos .sin { opacity: 0.65; }
  small { display: block; color: var(--texto-suave); font-size: 0.8125rem; }
  .cuenta { position: sticky; top: calc(var(--barra) + var(--e4)); display: grid; gap: var(--e4); padding: var(--e4); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  .cuenta p { margin: 0; }
  .vacia { color: var(--texto-suave); }
  ul { max-height: 45vh; margin: 0; padding: 0; overflow-y: auto; list-style: none; }
  li { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: var(--e1) var(--e3); padding: var(--e3) 0; border-bottom: 1px solid var(--borde); }
  li b { font-weight: 600; font-variant-numeric: tabular-nums; }
  .nombre { overflow-wrap: anywhere; }
  .cuanto { grid-column: 1 / -1; display: flex; align-items: center; gap: var(--e1); }
  .cuanto button, .cuanto input { height: var(--control); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto); }
  .cuanto button { flex: none; width: var(--control); font-size: 1.125rem; cursor: pointer; }
  .cuanto input { width: 4rem; padding: 0 var(--e2); text-align: center; font-variant-numeric: tabular-nums; }
  .cuanto .precio { flex: 1 1 5rem; min-width: 0; text-align: right; }
  .cuanto span { margin-inline: var(--e1); color: var(--texto-suave); white-space: nowrap; }
  .extras { display: grid; grid-template-columns: repeat(auto-fit, minmax(8rem, 1fr)); gap: var(--e3); }
  .cobrar { display: grid; gap: var(--e3); }
  .total { display: flex; justify-content: space-between; align-items: baseline; font-size: 1.125rem; }
  .total strong { font-size: 1.625rem; font-variant-numeric: tabular-nums; }
  .cambio { font-size: 1.125rem; font-weight: 600; }
  .poco { color: var(--alerta); }
  .medios { display: grid; grid-template-columns: 1fr 1fr; gap: var(--e2); }
  .hecha { display: grid; gap: var(--e2); }
  .hecha strong { display: flex; align-items: center; gap: var(--e2); color: var(--bien); font-size: 1.125rem; }
  .hecha div { display: flex; flex-wrap: wrap; gap: var(--e2); }
  @media (max-width: 1023px) {
    .todo { grid-template-columns: minmax(0, 1fr); gap: var(--e4); }
    .elegir { display: contents; }
    .elegir > :global(.todo) { order: 0; }
    .cuenta { position: static; order: 1; }
    .rapidos { order: 2; margin-top: 0; }
    ul { max-height: none; }
    .cobrar { position: sticky; bottom: 0; margin: 0 calc(-1 * var(--e4)) calc(-1 * var(--e4)); padding: var(--e3) var(--e4); border-top: 1px solid var(--borde); background: var(--superficie); }
  }
</style>
