<!-- La caja de quien cobra: abrir, registrar y cerrar contando el efectivo. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Cargando, Formulario, Pestanas, Vacio, Ventana, comoError, crearFormulario, largo, notificar, numero, requerido, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Movimientos from './Movimientos.svelte'
  import PorCobrar from './PorCobrar.svelte'
  import TotalesCaja from './TotalesCaja.svelte'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { centavos, dinero } from './comun.ts'
  import type { Caja, MiCaja } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let r = $state.raw<MiCaja>()
  // svelte-ignore state_referenced_locally
  let parte = $state(location.pathname.endsWith('/por-cobrar') ? 'cobrar' : 'caja')
  let error = $state('')
  let ventana = $state<'' | 'gasto' | 'ingreso' | 'cerrar'>('')
  async function traer() {
    try { [base, r] = await Promise.all([pedirBase(m), m.api.get<MiCaja>('/caja')]); if (r.quedo) apertura.valores.inicial = r.quedo } catch (e) { error = comoError(e).message }
  }
  traer()
  const moneda = $derived(base?.moneda ?? '')
  const apertura = crearFormulario({ inicial: '0' }, { inicial: [requerido(), numero({ min: 0 })] }, async (d) => {
    await m.api.post('/caja', d)
    await traer()
  })
  const cierre = crearFormulario({ contado: '', retiro: '', nota: '' }, { contado: [requerido('Cuenta el efectivo y escríbelo.'), numero({ min: 0 })], retiro: [(v, t) => (!v || (/^\d+(\.\d{1,2})?$/.test(String(v)) && centavos(String(v)) <= centavos(String(t.contado))) ? '' : 'Escribe un monto que no pase de lo contado.')], nota: [largo(0, 300)] }, async (d) => {
    const c = await m.api.put<Caja>('/caja/cerrar', d)
    ventana = ''
    notificar(Number(c.diferencia) === 0 ? 'Caja cerrada, sin diferencias' : `Caja cerrada. ${Number(c.diferencia) < 0 ? 'Faltan' : 'Sobran'} ${dinero(Math.abs(Number(c.diferencia)), moneda)}`)
    if (m.puede('dental.finanzas')) m.ir(`/caja/${c.id}`)
    else await traer()
  })
  const desde = new Intl.DateTimeFormat('es', { weekday: 'long', day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' })
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base || !r}
  {#if !error}<Cargando />{/if}
{:else}
{#if parte === 'cobrar'}<Cabecera titulo="Por cobrar" />
{:else if !r.caja}<Cabecera titulo="Mi caja" />
{:else}
  <Cabecera titulo="Mi caja">
    <Boton onclick={() => (ventana = 'gasto')}>Gasto</Boton><Boton onclick={() => (ventana = 'ingreso')}>Otro ingreso</Boton>
    <Boton tono="principal" onclick={() => { cierre.reiniciar(); ventana = 'cerrar' }}>Cerrar caja</Boton>
  </Cabecera>
{/if}
<Pestanas etiqueta="Qué ver" bind:valor={parte} opciones={[{ id: 'caja', texto: 'Mi caja' }, { id: 'cobrar', texto: 'Por cobrar' }]} />
{#if parte === 'cobrar'}<PorCobrar {m} {base} />
{:else if !r.caja}
  <p>{r.quedo ? `En tu cierre anterior dejaste ${dinero(r.quedo, moneda)}. ` : ''}Cuenta el efectivo que tienes para dar cambio. Cada persona que cobra tiene su propia caja.</p>
  <Formulario f={apertura} accion="Abrir caja"><Campo etiqueta="Efectivo con el que empiezas" obligatorio prefijo={moneda} inputmode="decimal" autocomplete="off" bind:valor={apertura.valores.inicial} error={apertura.errores.inicial} /></Formulario>
{:else}
  <p>Abierta el {desde.format(new Date(r.caja.abierta_en))}.</p>
  <TotalesCaja caja={r.caja} {moneda} />
  {#if r.movimientos.length > 0}<Movimientos {m} items={r.movimientos} {moneda} />{:else}<Vacio titulo="Todavía no hay movimientos" accion={{ texto: 'Cobrar a un paciente', href: m.enlace('/caja/por-cobrar') }} />{/if}
  {#if ventana === 'cerrar'}
    <Ventana titulo="Cerrar caja" accion="Cerrar caja" f={cierre} alCerrar={() => (ventana = '')}>
      <p>Debe haber <strong>{dinero(r.caja.esperado, moneda)}</strong> en efectivo.</p>
      <Campo etiqueta="Efectivo contado" obligatorio prefijo={moneda} inputmode="decimal" autocomplete="off" bind:valor={cierre.valores.contado} error={cierre.errores.contado} />
      <Campo etiqueta="Efectivo que retiras" prefijo={moneda} inputmode="decimal" autocomplete="off" ayuda={centavos(cierre.valores.contado) > 0 ? `Quedan ${dinero((centavos(cierre.valores.contado) - (centavos(cierre.valores.retiro) || 0)) / 100, moneda)} para el próximo turno.` : 'Vacío: todo queda para el próximo turno.'} bind:valor={cierre.valores.retiro} error={cierre.errores.retiro} />
      <Campo etiqueta="Nota" autocomplete="off" ayuda="Por ejemplo, por qué falta o sobra." bind:valor={cierre.valores.nota} error={cierre.errores.nota} />
    </Ventana>
  {:else if ventana}
    <VentanaMovimiento {m} {base} tipo={ventana} alGuardar={() => { ventana = ''; traer() }} alCerrar={() => (ventana = '')} />
  {/if}
{/if}
{/if}

<style>p { margin: 0 0 var(--e4); color: var(--texto-suave); }</style>
