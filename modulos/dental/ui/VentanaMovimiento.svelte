<!-- Cobra, devuelve, o anota un gasto u otro ingreso. Si hace falta una caja
     abierta, la abre aquí mismo. -->
<script lang="ts">
  import { Aviso, Campo, Eleccion, Seleccion, Ventana, crearFormulario, largo, notificar, numero, requerido, type ContextoModulo } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import { METODOS } from './comun.ts'
  import type { MiCaja, Movimiento, Paciente } from './tipos.gen.ts'
  let { m, base, tipo, paciente, sugerido = '', alGuardar, alCerrar }: {
    m: ContextoModulo; base: Base; tipo: 'pago' | 'devolucion' | 'gasto' | 'ingreso'; paciente?: Pick<Paciente, 'id' | 'nombre'>; sugerido?: string
    alGuardar: (x: Movimiento) => void; alCerrar: () => void
  } = $props()

  const TITULOS = { pago: 'Cobrar', devolucion: 'Devolver dinero', gasto: 'Registrar gasto', ingreso: 'Registrar otro ingreso' }
  // svelte-ignore state_referenced_locally
  const [cobra, finanzas] = [m.puede('dental.cobrar'), m.puede('dental.finanzas')]
  let sinCaja = $state(false)
  // svelte-ignore state_referenced_locally
  if (cobra) m.api.get<MiCaja>('/caja').then((r) => (sinCaja = !r.caja), () => {})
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
  const abrir = $derived(faltaCaja(f.valores.metodo))
</script>

<Ventana titulo={paciente ? `${TITULOS[tipo]}: ${paciente.nombre}` : TITULOS[tipo]} accion={tipo === 'pago' ? 'Cobrar' : 'Registrar'} {f} {alCerrar}>
  {#if abrir}
    <Aviso>Tu caja está cerrada. Se abrirá al registrar.</Aviso>
    <Campo etiqueta="Efectivo con el que empiezas" prefijo={base.moneda} inputmode="decimal" autocomplete="off" bind:valor={f.valores.inicial} error={f.errores.inicial} />
  {/if}
  <Campo etiqueta="Monto" obligatorio prefijo={base.moneda} inputmode="decimal" autocomplete="off" bind:valor={f.valores.monto} error={f.errores.monto} />
  <Eleccion titulo="Forma de pago" opciones={METODOS.filter((x) => cobra || x.id !== 'efectivo')} bind:valor={f.valores.metodo} error={f.errores.metodo} />
  {#if tipo === 'gasto'}<Seleccion etiqueta="Categoría" obligatorio opciones={base.categorias_gasto.map((c) => ({ id: c, texto: c }))} bind:valor={f.valores.categoria} error={f.errores.categoria} />{/if}
  <Campo etiqueta="Concepto" obligatorio={!paciente} autocomplete="off" bind:valor={f.valores.concepto} error={f.errores.concepto} />
</Ventana>
