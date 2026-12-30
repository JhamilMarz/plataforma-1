<!-- Ficha de una venta o compra, con lo que se puede hacer según su estado. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Cargando, Confirmar, Detalle, Estado, Menu, Panel, Seleccion, Tabla, Ventana, comoError, escribirFecha, hoy, notificar, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import Hoja from './Hoja.svelte'
  import { dinero } from './dinero.ts'
  import { cantidad, editable, enviar } from './numeros.ts'
  import Pagar from './Pagar.svelte'
  import { COLOR, MEDIOS, TIPOS, medio, numeroDe, whatsapp, type EstadoOrden, type Tipo } from './textos.ts'
  import type { Orden, Pago, PasoLinea } from './tipos.gen.ts'

  let { m, tipo, id }: { m: ContextoModulo; tipo: Tipo; id: string } = $props()
  const t = $derived(TIPOS[tipo])
  let o = $state.raw<Orden>()
  let error = $state('')
  let ocupado = $state(false)
  let ventana = $state<'mover' | 'devolver' | 'anular' | 'cerrar' | 'eliminar' | 'pagar' | 'anularPago' | ''>('')
  let cuanto = $state<Record<string, string>>({})
  let reembolso = $state('')
  let elPago = $state.raw<Pago>()
  let hoja = $state<Hoja>()

  const traer = () => m.api.get<Orden>(`${t.ruta}/${id}`).then((r) => { o = r }, (e) => { error = comoError(e).message })
  traer()

  const pide = $derived(o?.estado === 'confirmada' || o?.estado === 'parcial')
  const movio = $derived(o?.lineas.some((l) => Number(l.hecho) > Number(l.devuelto)) ?? false)
  const hubo = $derived(o?.lineas.some((l) => Number(l.hecho) > 0) ?? false)
  const volvio = $derived(o?.lineas.some((l) => Number(l.devuelto) > 0) ?? false)
  const saldo = $derived(Number(o?.saldo ?? 0))
  const pagado = $derived(Number(o?.pagado ?? 0) > 0)
  // Sin cliente o proveedor no hay a quién dejarle un saldo a favor.
  const numero = $derived(o ? numeroDe(tipo, o.numero) : '')
  /** Cuánto falta entregar, o cuánto se puede devolver, de una línea. */
  const queda = (l: Orden['lineas'][number], devuelve: boolean) => Number((devuelve ? Number(l.hecho) - Number(l.devuelto) : Number(l.cantidad) - Number(l.hecho)).toFixed(3))

  async function paso(accion: string, lineas: PasoLinea[] = []) {
    o = await m.api.post<Orden>(`${t.ruta}/${id}/${accion}`, { version: o!.version, fecha: hoy(), lineas, reembolso })
    ventana = ''
    notificar(`${numero}: ${accion === 'devolver' ? 'devolución registrada' : t.estados[o.estado as EstadoOrden].toLowerCase()}`)
  }
  async function deUnToque(accion: string) {
    ocupado = true
    error = ''
    try { await paso(accion) } catch (e) { error = comoError(e).message } finally { ocupado = false }
  }
  function abrir(que: typeof ventana) {
    reembolso = que !== 'mover' && pagado && !(o!.contacto_id && saldo > 0) ? 'efectivo' : ''
    ventana = que
  }
  async function anularPago() {
    o = await m.api.post<Orden>(`${t.ruta}/${id}/pagos/${elPago!.id}/anular`, { version: 0, fecha: hoy(), lineas: [], reembolso: '' })
    ventana = ''
    notificar('Pago anulado')
  }
  function abrirCantidades(que: 'mover' | 'devolver') {
    cuanto = Object.fromEntries(o!.lineas.map((l) => [l.id, que === 'mover' ? editable(String(queda(l, false))) : '0']))
    abrir(que)
  }

  const opciones = $derived.by((): Opcion[] => {
    if (!o) return []
    const r: Opcion[] = []
    if (pide) r.push({ texto: t.moverParte, alElegir: () => abrirCantidades('mover') })
    if (o.estado === 'confirmada') r.push({ texto: 'Modificar', href: m.enlace(`${t.ruta}/${id}/editar`) })
    r.push({ texto: 'Repetir en una nueva', href: m.enlace(`${t.ruta}/${id}/repetir`) }, { texto: 'Imprimir o guardar PDF', alElegir: () => hoja?.sacar() })
    if (o.estado === 'parcial') r.push({ texto: 'Cerrar sin lo que falta', alElegir: () => abrir('cerrar') })
    if (m.puede('inventario.anular')) {
      if (movio && o.estado !== 'anulada') r.push({ texto: 'Registrar devolución', alElegir: () => abrirCantidades('devolver') })
      if (o.estado !== 'borrador' && o.estado !== 'anulada') r.push({ texto: 'Anular', peligro: true, alElegir: () => abrir('anular') })
    }
    if (o.estado === 'borrador') r.push({ texto: 'Eliminar', peligro: true, alElegir: () => (ventana = 'eliminar') })
    return r
  })

</script>

{#if error}<div class="aviso"><Aviso tipo="error">{error}</Aviso></div>{/if}
{#if !o}
  {#if !error}<Cargando filas={5} />{/if}
{:else}
  <Cabecera titulo={numero}>
    <Estado tipo={COLOR[o.estado as EstadoOrden]}>{t.estados[o.estado as EstadoOrden]}</Estado>
    {#if o.estado === 'borrador'}
      <Boton href={m.enlace(`${t.ruta}/${id}/editar`)}>Modificar</Boton>
      <Boton tono="principal" disabled={ocupado} onclick={() => deUnToque('confirmar')}>Confirmar {t.una}</Boton>
    {:else if pide}
      <Boton tono="principal" disabled={ocupado} onclick={() => deUnToque('mover')}>{t.mover} {o.estado === 'parcial' ? 'lo que falta' : 'todo'}</Boton>
    {/if}
    {#if saldo > 0}<Boton tono={pide ? undefined : 'principal'} onclick={() => (ventana = 'pagar')}>{t.cobrar}</Boton>
    {:else if saldo < 0 && m.puede('inventario.anular')}<Boton onclick={() => (ventana = 'pagar')}>Registrar reembolso</Boton>{/if}
    {#if o.estado !== 'anulada'}<Boton href={whatsapp(m.empresa, tipo, o)} target="_blank" rel="noreferrer">WhatsApp</Boton>{/if}
    <Menu etiqueta="Más acciones" {opciones} />
  </Cabecera>

  <Panel>
    <Detalle datos={[
      { nombre: t.contacto, valor: o.contacto || t.sinContacto }, { nombre: 'Fecha', valor: escribirFecha(o.fecha) },
      { nombre: 'Almacén', valor: o.almacen }, { nombre: 'Registrada por', valor: o.hecho_por }, ...(o.nota ? [{ nombre: 'Nota', valor: o.nota }] : []),
    ]} />
  </Panel>

  <div class="lineas">
    <Tabla acciones={false} columnas={['Producto', 'SKU', { texto: 'Cantidad', numero: true }, ...(hubo ? [{ texto: t.hecho, numero: true }] : []), ...(volvio ? [{ texto: 'Devuelto', numero: true }] : []), { texto: tipo === 'venta' ? 'Precio' : 'Costo', numero: true }, { texto: 'Importe', numero: true }]}>
      {#each o.lineas as l (l.id)}
        <tr>
          <td><a href={m.enlace(`/productos/${l.articulo_id}`)}>{l.descripcion}</a></td>
          <td>{l.sku}</td>
          <td class="numero">{cantidad(l.cantidad)} {l.unidad}</td>
          {#if hubo}<td class="numero" data-unidad={t.hecho.toLowerCase()}>{cantidad(l.hecho)}</td>{/if}
          {#if volvio}<td class="numero" data-unidad="devuelto">{cantidad(l.devuelto)}</td>{/if}
          <td class="numero" data-unidad="cada uno">{dinero(m.empresa, l.precio)}</td>
          <td class="numero fin">{dinero(m.empresa, l.importe)}</td>
        </tr>
      {/each}
    </Tabla>
    <dl>
      {#if Number(o.descuento)}
        <dt>Subtotal</dt><dd>{dinero(m.empresa, o.subtotal)}</dd>
        <dt>Descuento</dt><dd>−{dinero(m.empresa, o.descuento)}</dd>
      {/if}
      <dt class="total">Total</dt><dd class="total">{dinero(m.empresa, o.total)}</dd>
      {#if o.estado !== 'borrador'}
        {#if Number(o.valor_devuelto) && o.estado !== 'anulada'}<dt>Devuelto</dt><dd>−{dinero(m.empresa, o.valor_devuelto)}</dd>{/if}
        <dt>Pagado</dt><dd>{dinero(m.empresa, o.pagado)}</dd>
        {#if saldo}<dt class="falta">{saldo > 0 ? t.debe : 'A favor'}</dt><dd class="falta">{dinero(m.empresa, Math.abs(saldo))}</dd>{/if}
      {/if}
    </dl>
  </div>

  {#if o.pagos.length > 0}
    <h2>Pagos</h2>
    <Tabla columnas={['Con qué', 'Fecha', 'Hecho por', { texto: 'Monto', numero: true }]}>
      {#each o.pagos as p (p.id)}
        <tr>
          <td>{medio(p.medio)}{#if p.corregido}, anulado{:else if p.corrige}, anulación{:else if Number(p.importe) < 0 && p.medio !== 'saldo'}, reembolso{/if}</td>
          <td>{escribirFecha(p.fecha)}</td>
          <td>{p.hecho_por}</td>
          <td class="numero fin">{dinero(m.empresa, p.importe)}</td>
          <td>{#if m.puede('inventario.anular') && !p.corregido && !p.corrige && p.medio !== 'saldo'}<Menu etiqueta="Acciones del pago" opciones={[{ texto: 'Anular pago', peligro: true, alElegir: () => { elPago = p; ventana = 'anularPago' } }]} />{/if}</td>
        </tr>
      {/each}
    </Tabla>
  {/if}

  <Hoja bind:this={hoja} {m} {tipo} {o} />

  {#if ventana === 'mover' || ventana === 'devolver'}
    {const devuelve = $derived(ventana === 'devolver')}
    <Ventana lado titulo={devuelve ? 'Registrar devolución' : t.moverParte} accion={devuelve ? 'Registrar' : t.mover} alCerrar={() => (ventana = '')}
      alGuardar={() => paso(devuelve ? 'devolver' : 'mover', o!.lineas.filter((l) => queda(l, devuelve) > 0).map((l) => ({ linea_id: l.id, cantidad: enviar(cuanto[l.id] || '0') })))}>
      {#snippet children(errores)}
        {#each o!.lineas.filter((l) => queda(l, devuelve) > 0) as l, i (l.id)}
          <Campo etiqueta={l.descripcion} bind:valor={() => cuanto[l.id]!, (v) => (cuanto[l.id] = v)} inputmode="decimal" autocomplete="off" error={errores[`lineas.${i}`]} ayuda="Hasta {cantidad(queda(l, devuelve))} {l.unidad}" />
        {/each}
        {#if devuelve && pagado}{@render elDinero(errores)}{/if}
        {#if errores.lineas || errores.contacto_id}<Aviso tipo="error">{errores.lineas || errores.contacto_id}</Aviso>{/if}
      {/snippet}
    </Ventana>
  {:else if ventana === 'anular'}
    <Ventana titulo="¿Anular {numero}?" accion="Anular {t.una}" alGuardar={() => paso('anular')} alCerrar={() => (ventana = '')}>
      {#snippet children(errores)}
        <p>{t.anular}</p>
        {#if pagado}{@render elDinero(errores)}{/if}
      {/snippet}
    </Ventana>
  {:else if ventana === 'cerrar'}
    <Ventana titulo="¿Cerrar sin lo que falta?" accion="Cerrar {t.una}" alGuardar={() => paso('cerrar')} alCerrar={() => (ventana = '')}>
      {#snippet children(errores)}
        <p>Las cantidades y el total se ajustan a lo {t.hecho.toLowerCase()}.</p>
        {#if pagado}{@render elDinero(errores)}{/if}
      {/snippet}
    </Ventana>
  {:else if ventana === 'pagar'}
    <Pagar {m} titulo={saldo > 0 ? `${t.cobrar} ${numero}` : 'Registrar reembolso'} url="{t.ruta}/{id}/pagos" falta={String(Math.abs(saldo))} alCerrar={() => (ventana = '')} alGuardar={(r) => { o = r as Orden; ventana = '' }} />
  {:else if ventana === 'anularPago'}
    <Confirmar titulo="¿Anular este pago?" detalle="El monto vuelve a quedar por pagar. El pago anulado sigue en el historial." accion="Anular pago" alConfirmar={anularPago} alCerrar={() => (ventana = '')} />
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar {numero}?" detalle="Se borra y no se puede recuperar." accion="Eliminar" alConfirmar={async () => { await m.api.delete(`${t.ruta}/${id}`); m.ir(t.ruta) }} alCerrar={() => (ventana = '')} />
  {/if}
{/if}

{#snippet elDinero(errores: Record<string, string>)}
  <Seleccion etiqueta="Lo que ya se pagó de más" obligatorio={!o?.contacto_id} bind:valor={reembolso} error={errores.reembolso} opciones={MEDIOS} vacio={!o?.contacto_id ? 'Elige cómo vuelve' : tipo === 'venta' ? 'Queda a favor del cliente' : 'Queda a nuestro favor'} />
{/snippet}

<style>
  .aviso { margin-bottom: var(--e4); }
  .lineas { margin-top: var(--e4); }
  dl { display: grid; grid-template-columns: auto minmax(8rem, auto); justify-content: end; gap: var(--e2) var(--e5); margin: var(--e4) 0; font-variant-numeric: tabular-nums; }
  dt { color: var(--texto-suave); }
  dd { margin: 0; text-align: right; }
  h2 { margin: var(--e5) 0 var(--e3); font-size: 1.0625rem; }
  .falta { color: var(--alerta); font-weight: 600; }
  .total { color: var(--texto); font-size: 1.1875rem; font-weight: 650; }
</style>
