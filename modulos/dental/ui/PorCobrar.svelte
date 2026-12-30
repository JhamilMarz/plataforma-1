<!-- Quién debe, cuánto, y cobrar desde aquí mismo. -->
<script lang="ts">
  import { Aviso, Boton, Cargando, Indicador, SeleccionBuscable, Tabla, Tablero, Vacio, comoError, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Base } from './base.ts'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { centavos, dinero, whatsapp } from './comun.ts'
  import type { Paciente, PorCobrar } from './tipos.gen.ts'
  let { m, base }: { m: ContextoModulo; base: Base } = $props()

  let r = $state.raw<PorCobrar>()
  let error = $state('')
  let elegido = $state('')
  let cobrando = $state.raw<{ id: string; nombre: string; saldo: string } | null>(null)
  // svelte-ignore state_referenced_locally
  m.api.get<PorCobrar>('/por-cobrar').then((x) => (r = x), (e) => (error = comoError(e).message))
  const buscar = async (q: string) => (await m.api.get<Pagina<Paciente>>('/pacientes', { q, limite: 20 })).items.map((p) => ({ id: p.id, texto: p.nombre, detalle: centavos(p.saldo) > 0 ? `Debe ${dinero(p.saldo, base.moneda)}` : p.documento || p.telefono }))
  $effect(() => {
    if (elegido) m.api.get<Paciente>(`/pacientes/${elegido}`).then((p) => { cobrando = p; elegido = '' }, (e) => (error = comoError(e).message))
  })
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
<div class="buscar">{#key cobrando}<SeleccionBuscable etiqueta="Cobrar a un paciente" {buscar} bind:valor={elegido} />{/key}</div>
{#if !r}
  {#if !error}<Cargando />{/if}
{:else}
  <Tablero>
    <Indicador etiqueta="Por cobrar" valor={dinero(r.total, base.moneda)} /><Indicador etiqueta="Pacientes que deben" valor={String(r.pacientes)} /><Indicador etiqueta="Cobrado hoy" valor={dinero(r.cobrado_hoy, base.moneda)} />
  </Tablero>
  {#if r.deudores.length > 0}
    <div class="lista"><Tabla acciones={false} columnas={['Paciente', 'Último pago', 'Avisar', { texto: 'Debe', numero: true }, 'Cobro']}>
      {#each r.deudores as d (d.id)}
        {const aviso = $derived(whatsapp(d.telefono, base.ajustes, `Hola, ${d.nombre}. Te escribimos de ${m.empresa.nombre} por tu saldo pendiente de ${dinero(d.saldo, base.moneda)}.`))}
        <tr><td><a href={m.enlace(`/pacientes/${d.id}/cuenta`)}>{d.nombre}</a></td><td>{d.ultimo_pago ? escribirFecha(d.ultimo_pago) : 'Sin pagos'}</td>
          <td>{#if aviso}<a href={aviso} target="_blank" rel="noopener" aria-label="Escribir a {d.nombre} por WhatsApp">WhatsApp</a>{:else}Sin teléfono{/if}</td><td class="numero fin">{dinero(d.saldo, base.moneda)}</td><td><Boton onclick={() => (cobrando = d)}>Cobrar</Boton></td></tr>
      {/each}
    </Tabla></div>
    {#if r.pacientes > r.deudores.length}<p>Se muestran los {r.deudores.length} que más deben.</p>{/if}
  {:else}<Vacio titulo="Nadie debe por ahora" />{/if}
{/if}
{#if cobrando}
  <VentanaMovimiento {m} {base} tipo="pago" paciente={cobrando} saldo={cobrando.saldo} sugerido={centavos(cobrando.saldo) > 0 ? cobrando.saldo : ''} alGuardar={(x) => m.ir(`/caja/recibos/${x.id}`)} alCerrar={() => (cobrando = null)} />
{/if}

<style>
  .buscar { max-width: 28rem; margin-bottom: var(--e4); }
  .lista { margin-top: var(--e4); }
  p { color: var(--texto-suave); }
</style>
