<!-- Arma un presupuesto. Para un paciente, empieza con lo marcado en su
     odontograma. -->
<script lang="ts">
  import { Area, Aviso, Boton, Cabecera, Campo, Cargando, Fecha, Seleccion, SeleccionBuscable, comoError, escribirFecha, notificar, sumarMeses, type ContextoModulo, type ErrorApi, type Pagina } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Lineas, { nuevaFila, paraEnviar, type Fila } from './Lineas.svelte'
  import { conDescuento, dinero } from './comun.ts'
  import type { Clinica, Paciente, PresupuestoCompleto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  // svelte-ignore state_referenced_locally
  const { id, presupuesto } = m.params
  let base = $state.raw<Base>()
  let error = $state('')
  let fallo = $state.raw<ErrorApi>()
  let ocupado = $state(false)
  let paciente = $state(id ?? '')
  let nombre = $state('')
  let quien = $state('')
  let filas = $state<Fila[]>([])
  let descuento = $state('0')
  let notas = $state('')
  let cuotas = $state('')
  let inicial = $state('0')
  let primera = $state('')
  let delOdontograma = $state(false)

  async function traer() {
    try {
      const b = await pedirBase(m)
      quien = b.especialistas.find((e) => e.activo)?.id ?? ''
      if (presupuesto) {
        const { presupuesto: x, lineas } = await m.api.get<PresupuestoCompleto>(`/presupuestos/${presupuesto}`)
        ;[paciente, nombre, quien, descuento, notas] = [x.paciente_id, x.paciente, x.especialista_id, String(Number(x.descuento)), x.notas]
        if (x.cuotas) [cuotas, inicial, primera] = [String(x.cuotas), x.inicial, x.primera_cuota]
        filas = lineas.map((l) => nuevaFila({ id: l.tratamiento_id, nombre: l.nombre, por_pieza: l.pieza != null || Boolean(b.tratamientos.find((t) => t.id === l.tratamiento_id)?.por_pieza), precio: l.precio }, l.pieza ? String(l.pieza) : '', l.caras))
      } else if (id) {
        const [p, c] = await Promise.all([m.api.get<Paciente>(`/pacientes/${id}`), m.puede('dental.clinica') ? m.api.get<Clinica>(`/pacientes/${id}/clinica`) : undefined])
        nombre = p.nombre
        if (c) {
          filas = proponer(b, c)
          delOdontograma = filas.length > 0
          quien = c.evoluciones[0]?.especialista_id ?? quien
        }
      }
      primera ||= sumarMeses(b.hoy, 1)
      base = b
    } catch (e) {
      error = comoError(e).message
    }
  }
  traer()

  /** Un tratamiento por pieza y problema, con sus caras juntas. Deja fuera lo
      que ya está en un presupuesto aprobado. */
  function proponer(b: Base, c: Clinica): Fila[] {
    const grupos: Record<string, { t: Base['tratamientos'][number]; pieza: number; caras: string }> = {}
    for (const h of c.hallazgos) {
      const t = b.tratamientos.find((x) => x.activo && x.atiende === h.marca)
      if (!t || c.pendientes.some((l) => l.pieza === h.pieza && l.tratamiento_id === t.id)) continue
      const g = (grupos[`${h.pieza}-${t.id}`] ??= { t, pieza: h.pieza, caras: '' })
      g.caras += h.cara
    }
    return Object.values(grupos).map((g) => nuevaFila(g.t, String(g.pieza), g.caras))
  }
  const buscar = async (q: string) => (await m.api.get<Pagina<Paciente>>('/pacientes', { q, limite: 20 })).items.map((p) => ({ id: p.id, texto: p.nombre, detalle: p.documento || p.telefono }))
  const moneda = $derived(base?.moneda ?? '')
  const total = $derived(filas.reduce((s, f) => s + (conDescuento(f.precio, descuento) || 0), 0) / 100)
  const cuota = $derived((total - Number(inicial || 0)) / Number(cuotas))

  async function guardar(aprobar: boolean) {
    ocupado = true
    fallo = undefined
    try {
      const datos = { paciente_id: paciente, especialista_id: quien, descuento, notas, cuotas: Number(cuotas || 0), inicial, primera_cuota: primera, lineas: paraEnviar(filas), aprobar }
      const r = await (presupuesto ? m.api.put<PresupuestoCompleto>(`/presupuestos/${presupuesto}`, datos) : m.api.post<PresupuestoCompleto>('/presupuestos', datos))
      notificar(aprobar ? 'Presupuesto aprobado' : 'Presupuesto guardado')
      m.ir(`/presupuestos/${r.presupuesto.id}`)
    } catch (e) {
      fallo = comoError(e)
    } finally {
      ocupado = false
    }
  }
</script>

<Cabecera titulo={presupuesto ? 'Modificar presupuesto' : nombre ? `Presupuesto para ${nombre}` : 'Nuevo presupuesto'} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base}
  {#if !error}<Cargando />{/if}
{:else}
  <form onsubmit={(e) => { e.preventDefault(); guardar(false) }}>
    {#if !id}<SeleccionBuscable etiqueta="Paciente" obligatorio {buscar} texto={nombre} bind:valor={paciente} error={fallo?.campos.paciente_id} />{/if}
    {#if delOdontograma}<Aviso>Empieza con lo marcado en el odontograma. Puedes quitar o agregar.</Aviso>{/if}
    <section><h2>Tratamientos</h2><Lineas bind:filas tratamientos={base.tratamientos} {moneda} error={fallo?.campos.lineas} /></section>
    <div class="par">
      <Campo etiqueta="Descuento (%)" inputmode="decimal" autocomplete="off" bind:valor={descuento} error={fallo?.campos.descuento} />
      <Seleccion etiqueta="Especialista" obligatorio opciones={base.especialistas.filter((e) => e.activo || e.id === quien).map((e) => ({ id: e.id, texto: e.nombre }))} bind:valor={quien} error={fallo?.campos.especialista_id} />
    </div>
    <div class="cuotas">
      <Campo etiqueta="Cuotas mensuales" inputmode="numeric" autocomplete="off" bind:valor={cuotas} error={fallo?.campos.cuotas} ayuda={Number(cuotas) > 0 ? '' : 'Vacío: paga según se atiende.'} />
      {#if Number(cuotas) > 0}
        <Campo etiqueta="Pago inicial" prefijo={moneda} inputmode="decimal" autocomplete="off" bind:valor={inicial} error={fallo?.campos.inicial} />
        <Fecha etiqueta="Primera cuota" bind:valor={primera} error={fallo?.campos.primera_cuota} />
      {/if}
    </div>
    {#if Number(cuotas) > 0 && cuota > 0}<p>{cuotas} cuotas de <strong>{dinero(cuota, moneda)}</strong>, desde el {escribirFecha(primera)}.</p>{/if}
    <Area etiqueta="Notas para el paciente" bind:valor={notas} error={fallo?.campos.notas} />
    {#if fallo}<Aviso tipo="error">{fallo.message}</Aviso>{/if}
    <footer>
      <Boton tono="principal" type="submit" disabled={ocupado}>Guardar</Boton>
      <Boton disabled={ocupado} onclick={() => guardar(true)}>Guardar como aprobado</Boton>
      <Boton href={m.enlace(presupuesto ? `/presupuestos/${presupuesto}` : id ? `/pacientes/${id}` : '/presupuestos')}>Cancelar</Boton>
      <span>Total: <strong>{dinero(total, moneda)}</strong></span>
    </footer>
  </form>
{/if}

<style>
  form { display: grid; gap: var(--e4); max-width: 48rem; }
  h2 { margin: 0 0 var(--e2); font-size: 1rem; font-weight: 600; }
  .par { display: grid; grid-template-columns: 1fr 2fr; gap: var(--e4); }
  .cuotas { display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr)); gap: var(--e4); align-items: start; }
  p { margin: 0; }
  footer { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e3); }
  footer span { margin-left: auto; font-size: 1.125rem; }
</style>
