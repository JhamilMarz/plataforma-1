<!-- Un presupuesto, listo para aprobar, imprimir o enviar. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Estado, Icono, Menu, comoError, escribirFecha, notificar, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Anular from './Anular.svelte'
  import Hoja from './Hoja.svelte'
  import Odontograma from './Odontograma.svelte'
  import { PARA_RECHAZAR, PRESUPUESTO, centavos, denticionDe, dinero, estadoDe, whatsapp } from './comun.ts'
  import type { Clinica, Linea, Presupuesto, PresupuestoCompleto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let r = $state.raw<PresupuestoCompleto>()
  let error = $state('')
  let ocupado = $state(false)
  let rechazando = $state(false)
  let clinica = $state.raw<Clinica>()
  // svelte-ignore state_referenced_locally
  const ruta = `/presupuestos/${m.params.presupuesto}`
  // svelte-ignore state_referenced_locally
  Promise.all([pedirBase(m), m.api.get<PresupuestoCompleto>(ruta)]).then(async ([b, x]) => {
    ;[base, r] = [b, x]
    // El odontograma acompaña al plan impreso, para quien puede verlo.
    if (m.puede('dental.clinica') && x.lineas.some((l) => l.pieza)) clinica = await m.api.get<Clinica>(`/pacientes/${x.presupuesto.paciente_id}/clinica`).catch(() => undefined)
  }, (e) => (error = comoError(e).message))

  const p = $derived(r?.presupuesto)
  /** Lo de cada pieza junto, con su suma si son varios. */
  const grupos = $derived.by(() => {
    const g = new Map<number, Linea[]>()
    for (const l of r?.lineas ?? []) g.set(l.pieza ?? 0, [...(g.get(l.pieza ?? 0) ?? []), l])
    return [...g].map(([pieza, lineas]) => ({ pieza, lineas, suma: lineas.reduce((s, l) => s + centavos(l.precio), 0) / 100 })).sort((a, b) => (a.pieza || 99) - (b.pieza || 99))
  })
  const moneda = $derived(base?.moneda ?? '')
  const edita = $derived(m.puede('dental.presupuestar') && !p?.directo)
  const plan = (x: Presupuesto) => `${Number(x.inicial) > 0 ? `Pago inicial de ${dinero(x.inicial, moneda)} y ` : ''}${x.cuotas} cuotas mensuales de ${dinero(x.cuota, moneda)}, desde el ${escribirFecha(x.primera_cuota)}.`
  const mensaje = $derived(p && r && base ? whatsapp(p.telefono, base.ajustes, `Hola, ${p.paciente}. Este es tu presupuesto n.º ${p.numero} de ${m.empresa.nombre}:\n${r.lineas.map((l) => `• ${l.nombre}${l.pieza ? `, pieza ${l.pieza}` : ''}: ${dinero(l.importe, moneda)}`).join('\n')}\nTotal: ${dinero(p.total, moneda)}${p.cuotas ? `\n${plan(p)}` : ''}`) : '')
  const mas = $derived<Opcion[]>(!edita || !p ? [] : [
    ...(p.estado === 'borrador' ? [{ texto: 'Modificar', href: m.enlace(`${ruta}/editar`) }, { texto: 'El paciente no aceptó', alElegir: () => { rechazando = true } }] : []),
    ...(p.estado === 'rechazado' || (p.estado === 'aprobado' && p.hechas === 0) ? [{ texto: 'Volver a proponerlo', alElegir: () => pasar('borrador') }] : []),
    ...(p.estado === 'aprobado' && p.hechas > 0 && p.hechas < p.lineas ? [{ texto: 'Cerrar: no se hará lo que falta', alElegir: () => pasar('cerrado') }] : []),
    ...(p.estado === 'cerrado' ? [{ texto: 'Reabrir', alElegir: () => pasar('aprobado') }] : []),
  ])
  async function pasar(estado: string) {
    ocupado = true
    error = ''
    try {
      r = await m.api.put<PresupuestoCompleto>(`${ruta}/estado`, { estado })
      notificar(`Presupuesto: ${PRESUPUESTO[estado]!.texto.toLowerCase()}`)
    } catch (e) {
      error = comoError(e).message
    } finally {
      ocupado = false
    }
  }
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base || !r || !p}
  {#if !error}<Cargando />{/if}
{:else}
  <Cabecera titulo="{p.directo ? 'Atención' : 'Presupuesto'} {p.numero}">
    {#if edita && p.estado === 'borrador'}<Boton tono="principal" disabled={ocupado} onclick={() => pasar('aprobado')}>El paciente aceptó</Boton>{/if}
    {#if p.estado === 'aprobado' && p.hechas < p.lineas && m.puede('dental.atender')}<Boton tono="principal" href={m.enlace(`/pacientes/${p.paciente_id}/atender`)}>Atender</Boton>{/if}
    {#if mensaje}<Boton href={mensaje} target="_blank" rel="noopener">WhatsApp</Boton>{/if}
    <Boton onclick={() => print()}>Imprimir o PDF</Boton>
    {#if mas.length > 0}<Menu etiqueta="Más acciones" opciones={mas} />{/if}
  </Cabecera>
  <p class="estado"><a href={m.enlace(`/pacientes/${p.paciente_id}/cuenta`)}>{p.paciente}</a> <Estado tipo={estadoDe(p).tipo}>{estadoDe(p).texto}</Estado> <span>{p.hechas} de {p.lineas} realizados</span>
    {#if p.pagado}<span>Pagado {dinero(p.pagado, moneda)}</span><span>Falta pagar {dinero(p.falta, moneda)}</span>{/if}{#if p.motivo_rechazo}<span>Motivo: {p.motivo_rechazo}</span>{/if}</p>
  {#if p.vencido}<div><Aviso>Venció el {escribirFecha(p.vence)}. Revisa los precios antes de aprobarlo. Al modificarlo empieza un plazo nuevo.</Aviso></div>{/if}
  <Hoja empresa={m.empresa.nombre} ajustes={base.ajustes} titulo="Presupuesto n.º {p.numero}" fecha={escribirFecha(p.fecha)} firmas={['Especialista', 'Paciente, acepto el tratamiento']}>
    <p>Paciente: <strong>{p.paciente}</strong><br />Especialista: {base.especialistas.find((e) => e.id === p.especialista_id)?.nombre}</p>
    <table>
      <thead><tr><th>Tratamiento</th><th>Pieza</th><th class="n">Precio</th></tr></thead>
      <tbody>
        {#each grupos as g (g.pieza)}
        {#each g.lineas as l (l.id)}
          <tr><td>{l.nombre}{#if l.hecha_en}<small><Icono nombre="listo" medida={14} /> Hecho el {escribirFecha(l.hecha_en)}</small>{:else if l.sesiones}<small class="sesiones">En curso, {l.sesiones === 1 ? '1 sesión' : `${l.sesiones} sesiones`}</small>{/if}</td><td>{l.pieza ?? ''} {l.caras}</td><td class="n">{dinero(l.precio, moneda)}</td></tr>
        {/each}
        {#if g.pieza && g.lineas.length > 1}<tr class="junto"><td colspan="2">Pieza {g.pieza}, en total</td><td class="n">{dinero(g.suma, moneda)}</td></tr>{/if}
        {/each}
      </tbody>
      <tfoot>
        {#if Number(p.descuento) > 0}
          <tr><td colspan="2">Subtotal</td><td class="n">{dinero(p.subtotal, moneda)}</td></tr>
          <tr><td colspan="2">Descuento {Number(p.descuento)} %</td><td class="n">−{dinero((centavos(p.subtotal) - centavos(p.total)) / 100, moneda)}</td></tr>
        {/if}
        <tr class="total"><td colspan="2">Total</td><td class="n">{dinero(p.total, moneda)}</td></tr>
      </tfoot>
    </table>
    {#if p.cuotas}<p>{plan(p)}</p>{/if}
    {#if p.notas}<p class="notas">{p.notas}</p>{/if}
    {#if p.estado === 'borrador' && p.vence}<p>Precios válidos hasta el {escribirFecha(p.vence)}.</p>{/if}
    {#if clinica && clinica.hallazgos.length > 0}<Odontograma hallazgos={clinica.hallazgos} marcas={base.marcas} denticion={denticionDe(null, clinica.hallazgos)} />{/if}
  </Hoja>
  {#if rechazando}
    <Anular titulo="El paciente no aceptó" detalle="Saber por qué ayuda a decidir si conviene volver a escribirle." accion="Guardar" obligatorio={false} sugeridos={PARA_RECHAZAR} alCerrar={() => (rechazando = false)}
      alAnular={async (motivo) => { r = await m.api.put<PresupuestoCompleto>(`${ruta}/estado`, { estado: 'rechazado', motivo }); rechazando = false; notificar('Presupuesto: rechazado') }} />
  {/if}
{/if}

<style>
  .estado { display: flex; flex-wrap: wrap; gap: var(--e3); margin: 0 0 var(--e4); }
  div { margin-bottom: var(--e4); }
  .estado span { color: var(--texto-suave); }
  table { width: 100%; margin: var(--e4) 0; border-collapse: collapse; }
  th { color: var(--texto-suave); font-size: 0.8125rem; text-align: left; }
  th, td { padding: var(--e2) var(--e2) var(--e2) 0; border-bottom: 1px solid var(--borde); vertical-align: top; }
  .n { padding-right: 0; text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
  small { display: flex; align-items: center; gap: var(--e1); color: var(--bien); }
  small.sesiones { color: var(--alerta); }
  .junto td { color: var(--texto-suave); font-size: 0.875rem; }
  tfoot td { border: 0; }
  .total { font-size: 1.125rem; font-weight: 650; }
  .notas { white-space: pre-wrap; }
</style>
