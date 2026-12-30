<!-- Un presupuesto, listo para aprobar, imprimir o enviar. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Estado, Icono, Menu, comoError, escribirFecha, notificar, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Hoja from './Hoja.svelte'
  import { PRESUPUESTO, centavos, dinero, whatsapp } from './comun.ts'
  import type { Presupuesto, PresupuestoCompleto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let r = $state.raw<PresupuestoCompleto>()
  let error = $state('')
  let ocupado = $state(false)
  // svelte-ignore state_referenced_locally
  const ruta = `/presupuestos/${m.params.presupuesto}`
  // svelte-ignore state_referenced_locally
  Promise.all([pedirBase(m), m.api.get<PresupuestoCompleto>(ruta)]).then(([b, x]) => { [base, r] = [b, x] }, (e) => (error = comoError(e).message))

  const p = $derived(r?.presupuesto)
  const moneda = $derived(base?.moneda ?? '')
  const edita = $derived(m.puede('dental.presupuestar') && !p?.directo)
  const plan = (x: Presupuesto) => `${Number(x.inicial) > 0 ? `Pago inicial de ${dinero(x.inicial, moneda)} y ` : ''}${x.cuotas} cuotas mensuales de ${dinero(x.cuota, moneda)}, desde el ${escribirFecha(x.primera_cuota)}.`
  const mensaje = $derived(p && r && base ? whatsapp(p.telefono, base.ajustes, `Hola, ${p.paciente}. Este es tu presupuesto n.º ${p.numero} de ${m.empresa.nombre}:\n${r.lineas.map((l) => `• ${l.nombre}${l.pieza ? `, pieza ${l.pieza}` : ''}: ${dinero(l.importe, moneda)}`).join('\n')}\nTotal: ${dinero(p.total, moneda)}${p.cuotas ? `\n${plan(p)}` : ''}`) : '')
  const mas = $derived<Opcion[]>(!edita || !p ? [] : [
    ...(p.estado === 'borrador' ? [{ texto: 'Modificar', href: m.enlace(`${ruta}/editar`) }, { texto: 'El paciente no aceptó', alElegir: () => pasar('rechazado') }] : []),
    ...(p.estado === 'rechazado' || (p.estado === 'aprobado' && p.hechas === 0) ? [{ texto: 'Volver a borrador', alElegir: () => pasar('borrador') }] : []),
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
  <p class="estado"><a href={m.enlace(`/pacientes/${p.paciente_id}/cuenta`)}>{p.paciente}</a> <Estado tipo={PRESUPUESTO[p.estado]!.tipo}>{PRESUPUESTO[p.estado]!.texto}</Estado> <span>{p.hechas} de {p.lineas} realizados</span></p>
  <Hoja empresa={m.empresa.nombre} ajustes={base.ajustes} titulo="Presupuesto n.º {p.numero}" fecha={escribirFecha(p.fecha)}>
    <p>Paciente: <strong>{p.paciente}</strong><br />Especialista: {base.especialistas.find((e) => e.id === p.especialista_id)?.nombre}</p>
    <table>
      <thead><tr><th>Tratamiento</th><th>Pieza</th><th class="n">Precio</th></tr></thead>
      <tbody>
        {#each r.lineas as l (l.id)}
          <tr><td>{l.nombre}{#if l.hecha_en}<small><Icono nombre="listo" medida={14} /> Hecho el {escribirFecha(l.hecha_en)}</small>{/if}</td><td>{l.pieza ?? ''} {l.caras}</td><td class="n">{dinero(l.precio, moneda)}</td></tr>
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
  </Hoja>
{/if}

<style>
  .estado { display: flex; flex-wrap: wrap; gap: var(--e3); margin: 0 0 var(--e4); }
  .estado span { color: var(--texto-suave); }
  table { width: 100%; margin: var(--e4) 0; border-collapse: collapse; }
  th { color: var(--texto-suave); font-size: 0.8125rem; text-align: left; }
  th, td { padding: var(--e2) var(--e2) var(--e2) 0; border-bottom: 1px solid var(--borde); vertical-align: top; }
  .n { padding-right: 0; text-align: right; white-space: nowrap; font-variant-numeric: tabular-nums; }
  small { display: flex; align-items: center; gap: var(--e1); color: var(--bien); }
  tfoot td { border: 0; }
  .total { font-size: 1.125rem; font-weight: 650; }
  .notas { white-space: pre-wrap; }
</style>
