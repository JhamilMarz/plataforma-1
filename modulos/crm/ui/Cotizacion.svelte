<!-- Escribir una cotización, y verla lista para enviar o imprimir. Abre en
     /ventas/:id/cotizar para una nueva y en /cotizaciones/:cotizacion. -->
<script lang="ts">
  import { Area, Aviso, Boton, Cabecera, Campo, Cargando, Confirmar, Estado, Fecha, Formulario, Menu, comoError, crearFormulario, escribirFecha, hoy, notificar, requerido, sumarDias, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import { ESTADOS_COTIZACION, exacto, numeroLargo, sumar, whatsapp } from './formato.ts'
  import type { Cotizacion, FichaOportunidad, Linea } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  const venta = $derived(m.params.id)

  type Fila = Linea & { clave: number }
  let ultima = 0
  const fila = (l: Linea = { descripcion: '', cantidad: '1', precio: '' }): Fila => ({ ...l, clave: ++ultima })
  const f = crearFormulario({ fecha: hoy(), vence: sumarDias(hoy(), 15), descuento: '', nota: '', lineas: [fila()] }, {
    fecha: [requerido('Elige una fecha.')],
  }, async (d) => {
    const datos = { ...d, lineas: d.lineas.map(({ descripcion, cantidad, precio }) => ({ descripcion, cantidad, precio })) }
    if (q) {
      await m.api.put(`/cotizaciones/${q.id}`, datos)
      await cargar()
    } else m.ir(`/cotizaciones/${(await m.api.post<{ id: string }>(`/oportunidades/${venta}/cotizaciones`, datos)).id}`)
  })

  let q = $state.raw<Cotizacion | null>(null)
  let editando = $state(false)
  let error = $state('')
  let aceptando = $state(false)
  let ocupado = $state(false)

  async function cargar() {
    try {
      if (venta) {
        const { oportunidad: o } = await m.api.get<FichaOportunidad>(`/oportunidades/${venta}`)
        f.valores.lineas = [fila({ descripcion: o.titulo, cantidad: '1', precio: String(Number(o.monto) || '') })]
        editando = true
      } else {
        q = await m.api.get<Cotizacion>(`/cotizaciones/${m.params.cotizacion}`)
        editando = false
      }
    } catch (e) {
      error = comoError(e).message
    }
  }
  $effect(() => { cargar() })

  function modificar() {
    f.reiniciar({ fecha: q!.fecha, vence: q!.vence ?? '', descuento: String(Number(q!.descuento) || ''), nota: q!.nota, lineas: q!.lineas.map((l) => fila(l)) })
    editando = true
  }
  async function responder(estado: string) {
    await m.api.put(`/cotizaciones/${q!.id}/estado`, { estado, fecha: hoy() })
    await cargar()
  }
  async function marcar(estado: string, bien: string) {
    ocupado = true
    try {
      await responder(estado)
      notificar(bien)
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    } finally {
      ocupado = false
    }
  }

  const cuentas = $derived(sumar(f.valores.lineas, f.valores.descuento))
  const plata = (n: string) => `${base.moneda} ${exacto(n)}`
  const pendiente = $derived(q && q.abierta && (q.estado === 'borrador' || q.estado === 'enviada') && m.puede('crm.editar'))
  const mensaje = $derived(q ? [
    `Hola, ${q.contacto}. Esta es la cotización N.º ${numeroLargo(q.numero)} de ${m.empresa.nombre}:`,
    ...q.lineas.map((l) => `• ${l.descripcion}: ${Number(l.cantidad)} × ${plata(l.precio)}`),
    ...(Number(q.descuento) ? [`Descuento: ${Number(q.descuento)} %`] : []),
    `Total: ${plata(q.total)}`,
    ...(q.vence ? [`Válida hasta el ${escribirFecha(q.vence)}.`] : []),
    ...(q.nota ? [q.nota] : []),
  ].join('\n') : '')
  const enlace = $derived(q ? whatsapp(q.telefono, mensaje, base.codigoPais) : '')
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>
{:else if editando}
  <Cabecera titulo={q ? `Modificar cotización N.º ${numeroLargo(q.numero)}` : 'Nueva cotización'} />
  <Formulario {f} cancelar={q ? () => (editando = false) : m.enlace(`/ventas/${venta}`)}>
    <div class="fechas">
      <Fecha etiqueta="Fecha" obligatorio bind:valor={f.valores.fecha} error={f.errores.fecha} />
      <Fecha etiqueta="Válida hasta" min={f.valores.fecha} bind:valor={f.valores.vence} error={f.errores.vence} />
    </div>
    <div class="lineas">
      {#each f.valores.lineas as l, i (l.clave)}
        <div class="linea" role="group" aria-label="Línea {i + 1}">
          <Campo etiqueta="Descripción" bind:valor={l.descripcion} autocomplete="off" />
          <Campo etiqueta="Cantidad" bind:valor={l.cantidad} inputmode="decimal" autocomplete="off" />
          <Campo etiqueta="Precio" bind:valor={l.precio} inputmode="decimal" autocomplete="off" />
          <output>{exacto(cuentas.importes[i] ?? 0)}</output>
          <Boton aria-label="Quitar la línea {i + 1}" disabled={f.valores.lineas.length === 1} onclick={() => (f.valores.lineas = f.valores.lineas.filter((x) => x !== l))}>Quitar</Boton>
        </div>
      {/each}
      {#if f.errores.lineas}<p class="error" role="alert">{f.errores.lineas}</p>{/if}
      <div><Boton onclick={() => (f.valores.lineas = [...f.valores.lineas, fila()])}>Agregar línea</Boton></div>
    </div>
    <div class="fechas">
      <Campo etiqueta="Descuento (%)" bind:valor={f.valores.descuento} error={f.errores.descuento} inputmode="decimal" autocomplete="off" />
      <p class="total">Total <strong>{plata(cuentas.total)}</strong></p>
    </div>
    <Area etiqueta="Condiciones o notas" bind:valor={f.valores.nota} error={f.errores.nota} />
  </Formulario>
{:else if q}
  {const e = $derived(ESTADOS_COTIZACION[q.estado]!)}
  <Cabecera titulo="Cotización N.º {numeroLargo(q.numero)}">
    <Estado tipo={e.tipo}>{e.texto}</Estado>
    <Boton onclick={() => print()}>Imprimir o guardar PDF</Boton>
    {#if enlace}<Boton href={enlace} target="_blank" rel="noopener" onclick={() => { if (pendiente && q?.estado === 'borrador') marcar('enviada', 'Marcada como enviada') }}>Enviar por WhatsApp</Boton>{/if}
    {#if pendiente}
      <Boton tono="principal" onclick={() => (aceptando = true)} disabled={ocupado}>Aceptada</Boton>
      <Menu etiqueta="Más acciones" opciones={[
        { texto: 'Modificar', alElegir: modificar },
        ...(q.estado === 'borrador' ? [{ texto: 'Marcar como enviada', alElegir: () => marcar('enviada', 'Marcada como enviada') }] : []),
        { texto: 'El cliente la rechazó', alElegir: () => marcar('rechazada', 'Cotización rechazada') },
      ]} />
    {/if}
  </Cabecera>
  <p class="vuelta"><a href={m.enlace(`/ventas/${q.oportunidad_id}`)}>Volver a «{q.oportunidad}»</a></p>

  <article class="hoja" data-hoja>
    <header>
      <div><h2>{m.empresa.nombre}</h2><p>Atiende: {q.vendedor}</p></div>
      <div><strong>Cotización N.º {numeroLargo(q.numero)}</strong><p>{escribirFecha(q.fecha)}</p>{#if q.vence}<p>Válida hasta el {escribirFecha(q.vence)}</p>{/if}</div>
    </header>
    <p>Para <strong>{q.contacto}</strong>{q.empresa ? `, ${q.empresa}` : ''}</p>
    <table>
      <thead><tr><th>Descripción</th><th>Cantidad</th><th>Precio</th><th>Importe</th></tr></thead>
      <tbody>
        {#each q.lineas as l, i (i)}
          <tr><td>{l.descripcion}</td><td>{Number(l.cantidad).toLocaleString('es')}</td><td>{exacto(l.precio)}</td><td>{exacto(sumar([l], '').total)}</td></tr>
        {/each}
      </tbody>
      <tfoot>
        {#if Number(q.descuento)}
          <tr><td colspan="3">Subtotal</td><td>{exacto(q.subtotal)}</td></tr>
          <tr><td colspan="3">Descuento ({Number(q.descuento).toLocaleString('es')} %)</td><td>−{exacto((Number(q.subtotal) - Number(q.total)).toFixed(2))}</td></tr>
        {/if}
        <tr class="grande"><td colspan="3">Total</td><td>{plata(q.total)}</td></tr>
      </tfoot>
    </table>
    {#if q.nota}<p class="nota">{q.nota}</p>{/if}
    <p class="pie">Documento sin valor fiscal.</p>
  </article>

  {#if aceptando}
    <Confirmar titulo="¿El cliente aceptó?" detalle="La venta quedará ganada por {plata(q.total)}. Si te equivocas, puedes reabrirla." accion="Sí, venta ganada"
      alConfirmar={async () => { await responder('aceptada'); aceptando = false; notificar('¡Venta ganada!') }} alCerrar={() => (aceptando = false)} />
  {/if}
{:else}<Cargando />{/if}

<style>
  .fechas { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); align-items: end; gap: var(--e3); }
  .lineas { display: grid; gap: var(--e3); }
  .linea { display: grid; grid-template-columns: minmax(0, 4fr) minmax(0, 5fr) minmax(0, 5fr) auto; align-items: end; gap: var(--e3); padding-bottom: var(--e3); border-bottom: 1px solid var(--borde); }
  .linea > :global(:first-child) { grid-column: 1 / -1; }
  output { display: grid; align-content: center; min-height: var(--control); text-align: right; font-variant-numeric: tabular-nums; }
  .total { margin: 0; text-align: right; }
  .total strong { font-size: 1.375rem; }
  .error { margin: 0; color: var(--peligro); }
  .vuelta { margin: 0 0 var(--e4); }

  .hoja { max-width: 52rem; padding: var(--e6); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  header { display: flex; flex-wrap: wrap; justify-content: space-between; gap: var(--e4); margin-bottom: var(--e5); }
  header > div:last-child { text-align: right; }
  h2 { margin: 0; font-size: 1.375rem; }
  .hoja p { margin: 0; overflow-wrap: anywhere; }
  header p, .pie { color: var(--texto-suave); }
  table { width: 100%; margin: var(--e4) 0; border-collapse: collapse; }
  th, td { padding: var(--e2); border-bottom: 1px solid var(--borde); text-align: right; font-variant-numeric: tabular-nums; }
  :is(th, tbody td):first-child { padding-left: 0; text-align: left; overflow-wrap: anywhere; }
  :is(th, td):last-child { padding-right: 0; }
  tfoot td { border: 0; }
  .grande td { border-top: 2px solid var(--texto); font-size: 1.125rem; font-weight: 650; }
  .hoja .nota { white-space: pre-wrap; }
  .hoja .pie { margin-top: var(--e5); font-size: 0.8125rem; }

  @media (max-width: 599px) {
    .linea { grid-template-columns: repeat(2, minmax(0, 1fr)); }
    .hoja { padding: var(--e4); }
    header > div:last-child { text-align: left; }
  }
  /* Solo se imprime la hoja, siempre en claro. */
  @media print {
    @page { margin: 16mm; }
    :global(body *:not(:has([data-hoja]), [data-hoja], [data-hoja] *)) { display: none !important; }
    :global(body *:has([data-hoja])) { display: block !important; min-height: 0 !important; height: auto !important; margin: 0 !important; padding: 0 !important; overflow: visible !important; }
    .hoja { max-width: none; padding: 0; border: 0; color: var(--texto); color-scheme: light; }
  }
</style>
