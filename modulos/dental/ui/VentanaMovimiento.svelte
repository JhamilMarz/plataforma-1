<!-- Cobra, devuelve, o anota un gasto u otro ingreso. Si hace falta una caja
     abierta, la abre aquí mismo. -->
<script lang="ts">
  import { Aviso, Campo, Eleccion, Seleccion, Ventana, crearFormulario, largo, notificar, numero, requerido, type ContextoModulo } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import { METODOS, centavos, deCentavos, dinero } from './comun.ts'
  import type { MiCaja, Movimiento, Paciente } from './tipos.gen.ts'
  let { m, base, tipo, paciente, sugerido = '', saldo, cuota, alGuardar, alCerrar }: {
    m: ContextoModulo; base: Base; tipo: 'pago' | 'devolucion' | 'gasto' | 'ingreso'; paciente?: Pick<Paciente, 'id' | 'nombre'>; sugerido?: string
    /** Lo que debe el paciente, para los atajos y para decir cómo queda. */
    saldo?: string; cuota?: string
    alGuardar: (x: Movimiento) => void; alCerrar: () => void
  } = $props()

  const TITULOS = { pago: 'Cobrar', devolucion: 'Devolver dinero', gasto: 'Registrar gasto', ingreso: 'Registrar otro ingreso' }
  // svelte-ignore state_referenced_locally
  const [cobra, finanzas] = [m.puede('dental.cobrar'), m.puede('dental.finanzas')]
  let sinCaja = $state(false)
  // svelte-ignore state_referenced_locally
  if (cobra) m.api.get<MiCaja>('/caja').then((r) => { sinCaja = !r.caja; if (r.quedo) f.valores.inicial = r.quedo }, () => {})
  // Quien ve finanzas puede anotar sin caja lo que no es efectivo.
  const faltaCaja = (metodo: string): boolean => cobra && sinCaja && (metodo === 'efectivo' || !finanzas)

  // svelte-ignore state_referenced_locally
  const f = crearFormulario({ monto: sugerido, metodo: finanzas && !paciente ? 'transferencia' : 'efectivo', categoria: '', concepto: '', inicial: '0' }, {
    monto: [requerido('Escribe el monto.'), numero({ min: 0.01 })], concepto: paciente ? [largo(0, 200)] : [requerido('Escribe de qué es.'), largo(1, 200)],
    categoria: [(v) => (tipo !== 'gasto' || v ? '' : 'Elige una categoría.')], inicial: [(v, t) => (!faltaCaja(String(t.metodo)) || /^\d+(\.\d{1,2})?$/.test(String(v)) ? '' : 'Escribe con cuánto empieza.')],
  }, async (d) => {
    if (faltaCaja(d.metodo)) {
      await m.api.post('/caja', { inicial: d.inicial })
      sinCaja = false
    }
    const x = await m.api.post<Movimiento>(cobra ? '/movimientos' : '/gastos', { tipo, metodo: d.metodo, monto: d.monto, paciente_id: paciente?.id ?? '', categoria: d.categoria, concepto: d.concepto })
    notificar(tipo === 'pago' ? 'Pago registrado' : 'Movimiento registrado')
    alGuardar(x)
  })
  const debe = $derived(centavos(saldo ?? '0'))
  const atajos = $derived(tipo !== 'pago' ? [] : [
    ...(debe > 0 ? [{ texto: 'Todo', monto: deCentavos(debe) }, { texto: 'La mitad', monto: deCentavos(Math.ceil(debe / 2)) }] : []), ...(cuota && centavos(cuota) !== debe ? [{ texto: 'Una cuota', monto: cuota }] : []),
  ])
  const queda = $derived(debe - (tipo === 'pago' ? 1 : -1) * (centavos(f.valores.monto) || 0))
  const abrir = $derived(faltaCaja(f.valores.metodo))
</script>

<Ventana titulo={paciente ? `${TITULOS[tipo]}: ${paciente.nombre}` : TITULOS[tipo]} accion={tipo === 'pago' ? 'Cobrar' : 'Registrar'} {f} {alCerrar}>
  {#if abrir}
    <Aviso>Tu caja está cerrada. Se abrirá al registrar.</Aviso>
    <Campo etiqueta="Efectivo con el que empiezas" prefijo={base.moneda} inputmode="decimal" autocomplete="off" bind:valor={f.valores.inicial} error={f.errores.inicial} />
  {/if}
  <Campo etiqueta="Monto" obligatorio prefijo={base.moneda} inputmode="decimal" autocomplete="off" bind:valor={f.valores.monto} error={f.errores.monto} />
  {#if atajos.length > 1}
    <div role="group" aria-label="Montos comunes">{#each atajos as a (a.texto)}<button type="button" aria-pressed={centavos(f.valores.monto) === centavos(a.monto)} onclick={() => (f.valores.monto = a.monto)}>{a.texto}: {dinero(a.monto, base.moneda)}</button>{/each}</div>
  {/if}
  {#if paciente && saldo !== undefined}<p>{debe > 0 ? `Debe ${dinero(debe / 100, base.moneda)}. ` : debe < 0 ? `Tiene ${dinero(-debe / 100, base.moneda)} a favor. ` : 'Está al día. '}{centavos(f.valores.monto) > 0 ? (queda > 0 ? `Quedará debiendo ${dinero(queda / 100, base.moneda)}.` : queda < 0 ? `Quedará con ${dinero(-queda / 100, base.moneda)} a favor.` : 'Quedará al día.') : ''}</p>{/if}
  <Eleccion titulo="Forma de pago" opciones={METODOS.filter((x) => cobra || x.id !== 'efectivo')} bind:valor={f.valores.metodo} error={f.errores.metodo} />
  {#if tipo === 'gasto'}<Seleccion etiqueta="Categoría" obligatorio opciones={base.categorias_gasto.map((c) => ({ id: c, texto: c }))} bind:valor={f.valores.categoria} error={f.errores.categoria} />{/if}
  <Campo etiqueta="Concepto" obligatorio={!paciente} autocomplete="off" bind:valor={f.valores.concepto} error={f.errores.concepto} />
</Ventana>

<style>
  div { display: flex; flex-wrap: wrap; gap: var(--e2); }
  button { min-height: 2.25rem; padding: 0 var(--e3); border: 1px solid var(--borde); border-radius: 1.5rem; background: var(--superficie); cursor: pointer; }
  button[aria-pressed='true'] { border-color: var(--acento); color: var(--acento); font-weight: 600; }
  p { margin: 0; color: var(--texto-suave); }
</style>
