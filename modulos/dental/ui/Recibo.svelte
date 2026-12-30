<!-- Recibo interno de un pago. No es una factura. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, comoError, escribirFecha, notificar, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Anular from './Anular.svelte'
  import Hoja from './Hoja.svelte'
  import Saldo from './Saldo.svelte'
  import { METODOS, TIPOS, centavos, dinero, enPalabras, texto } from './comun.ts'
  import type { Movimiento } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  let base = $state.raw<Base>()
  let x = $state.raw<Movimiento>()
  let error = $state('')
  let anulando = $state(false)
  async function traer() {
    try { [base, x] = await Promise.all([pedirBase(m), m.api.get<Movimiento>(`/movimientos/${m.params.id}`)]) } catch (e) { error = comoError(e).message }
  }
  traer()
  const antes = $derived(x?.saldo ? (centavos(x.saldo) + (x.tipo === 'pago' ? 1 : -1) * centavos(x.monto)) / 100 : 0)
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base || !x}
  {#if !error}<Cargando />{/if}
{:else}
  <Cabecera titulo="Recibo {x.numero}">
    <Boton tono="principal" onclick={() => print()}>Imprimir o PDF</Boton>
    {#if x.paciente_id}<Boton href={m.enlace(`/pacientes/${x.paciente_id}/cuenta`)}>Ver cuenta</Boton>{/if}
    {#if !x.anulado_en && m.puede('dental.cobrar')}<Boton onclick={() => (anulando = true)}>Anular</Boton>{/if}
  </Cabecera>
  {#if x.anulado_en}<Aviso tipo="error">Anulado: {x.motivo_anulacion}</Aviso>{/if}
  <Hoja empresa={m.empresa.nombre} ajustes={base.ajustes} titulo="Recibo n.º {x.numero}{x.anulado_en ? ' (ANULADO)' : ''}" fecha={escribirFecha(x.fecha)} copias={x.paciente_id ? ['Paciente', 'Clínica'] : ['']} firmas={x.paciente_id ? [x.tipo === 'pago' ? 'Recibí conforme' : 'Entregué conforme', 'Paciente'] : []}>
    <p class="monto">{dinero(x.monto, base.moneda)}<small>Son: {enPalabras(x.monto)} {base.moneda}</small></p>
    <dl>
      {#if x.paciente}<dt>Paciente</dt><dd>{x.paciente}</dd>{/if}<dt>Tipo</dt><dd>{TIPOS[x.tipo]}</dd><dt>Forma de pago</dt><dd>{texto(METODOS, x.metodo)}</dd>
      {#if x.categoria}<dt>Categoría</dt><dd>{x.categoria}</dd>{/if}{#if x.concepto}<dt>Concepto</dt><dd>{x.concepto}</dd>{/if}<dt>Registrado por</dt><dd>{x.autor}</dd>
    </dl>
    {#if x.saldo}<div class="saldos"><span>Saldo anterior <Saldo saldo={String(antes)} moneda={base.moneda} /></span><span>{TIPOS[x.tipo]} {dinero(x.monto, base.moneda)}</span><span>Saldo actual <Saldo saldo={x.saldo} moneda={base.moneda} /></span></div>{/if}
    <p class="aviso">Comprobante interno. No reemplaza a una factura.</p>
  </Hoja>
  {#if anulando}
    <Anular titulo="¿Anular este recibo?" detalle="Deja de contar en la caja y en la cuenta. Queda registrado como anulado." alCerrar={() => (anulando = false)}
      alAnular={async (motivo) => { await m.api.put(`/movimientos/${x!.id}/anular`, { motivo }); anulando = false; notificar('Recibo anulado'); await traer() }} />
  {/if}
{/if}

<style>
  .monto { margin: 0 0 var(--e4); font-size: 1.75rem; font-weight: 650; font-variant-numeric: tabular-nums; }
  small { display: block; color: var(--texto-suave); font-size: 0.9375rem; font-weight: 400; }
  .saldos { display: flex; flex-wrap: wrap; justify-content: space-between; gap: var(--e2) var(--e4); margin-top: var(--e4); padding: var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); }
  dl { display: grid; grid-template-columns: 10rem 1fr; gap: var(--e2) var(--e4); margin: 0; }
  dt, .aviso { color: var(--texto-suave); }
  dd { margin: 0; overflow-wrap: anywhere; }
  .aviso { margin: var(--e5) 0 0; font-size: 0.8125rem; }
</style>
