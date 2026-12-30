<!-- La caja de quien cobra: abrir, registrar y cerrar contando el efectivo. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Cargando, Formulario, Vacio, Ventana, comoError, crearFormulario, largo, notificar, numero, requerido, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Movimientos from './Movimientos.svelte'
  import TotalesCaja from './TotalesCaja.svelte'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { dinero } from './comun.ts'
  import type { Caja, MiCaja } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let r = $state.raw<MiCaja>()
  let error = $state('')
  let ventana = $state<'' | 'gasto' | 'ingreso' | 'cerrar'>('')
  async function traer() {
    try { [base, r] = await Promise.all([pedirBase(m), m.api.get<MiCaja>('/caja')]) } catch (e) { error = comoError(e).message }
  }
  traer()
  const moneda = $derived(base?.moneda ?? '')
  const apertura = crearFormulario({ inicial: '0' }, { inicial: [requerido(), numero({ min: 0 })] }, async (d) => {
    await m.api.post('/caja', d)
    await traer()
  })
  const cierre = crearFormulario({ contado: '', nota: '' }, { contado: [requerido('Cuenta el efectivo y escríbelo.'), numero({ min: 0 })], nota: [largo(0, 300)] }, async (d) => {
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
{:else if !r.caja}
  <Cabecera titulo="Abrir mi caja" />
  <p>Cuenta el efectivo que tienes para dar cambio. Cada persona que cobra tiene su propia caja.</p>
  <Formulario f={apertura} accion="Abrir caja"><Campo etiqueta="Efectivo con el que empiezas" obligatorio prefijo={moneda} inputmode="decimal" autocomplete="off" bind:valor={apertura.valores.inicial} error={apertura.errores.inicial} /></Formulario>
{:else}
  <Cabecera titulo="Mi caja">
    <Boton onclick={() => (ventana = 'gasto')}>Gasto</Boton><Boton onclick={() => (ventana = 'ingreso')}>Otro ingreso</Boton>
    <Boton tono="principal" onclick={() => { cierre.reiniciar(); ventana = 'cerrar' }}>Cerrar caja</Boton>
  </Cabecera>
  <p>Abierta el {desde.format(new Date(r.caja.abierta_en))}. Para cobrar a un paciente, abre su ficha.</p>
  <TotalesCaja caja={r.caja} {moneda} />
  {#if r.movimientos.length > 0}<Movimientos {m} items={r.movimientos} {moneda} />{:else}<Vacio titulo="Todavía no hay movimientos" accion={{ texto: 'Buscar paciente', href: m.enlace('/pacientes') }} />{/if}
  {#if ventana === 'cerrar'}
    <Ventana titulo="Cerrar caja" accion="Cerrar caja" f={cierre} alCerrar={() => (ventana = '')}>
      <p>Debe haber <strong>{dinero(r.caja.esperado, moneda)}</strong> en efectivo.</p>
      <Campo etiqueta="Efectivo contado" obligatorio prefijo={moneda} inputmode="decimal" autocomplete="off" bind:valor={cierre.valores.contado} error={cierre.errores.contado} />
      <Campo etiqueta="Nota" autocomplete="off" ayuda="Por ejemplo, por qué falta o sobra." bind:valor={cierre.valores.nota} error={cierre.errores.nota} />
    </Ventana>
  {:else if ventana}
    <VentanaMovimiento {m} {base} tipo={ventana} alGuardar={() => { ventana = ''; traer() }} alCerrar={() => (ventana = '')} />
  {/if}
{/if}

<style>p { margin: 0 0 var(--e4); color: var(--texto-suave); }</style>
