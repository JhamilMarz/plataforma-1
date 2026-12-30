<!-- El día de hoy: a quién se atiende, a quién llamar y cómo va el mes. -->
<script lang="ts">
  import { Aviso, Barras, Boton, Cabecera, Cargando, Estado, Icono, Indicador, Panel, Tablero, comoError, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import FichaCita from './FichaCita.svelte'
  import VentanaCita from './VentanaCita.svelte'
  import { ESTADOS, dinero, hora, whatsapp } from './comun.ts'
  import type { Cita, Contacto, Inicio } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let d = $state.raw<Inicio>()
  let error = $state('')
  let editando = $state.raw<Partial<Cita> | null>(null)
  let abierta = $state.raw<Cita | null>(null)

  async function traer() {
    try {
      const [b, i] = await Promise.all([pedirBase(m), m.api.get<Inicio>('/inicio')])
      ;[base, d, error] = [b, i, '']
    } catch (e) {
      error = comoError(e).message
    }
  }
  traer()

  const activas = $derived((d?.citas ?? []).filter((c) => c.estado !== 'cancelada'))
  const atendidas = $derived(activas.filter((c) => c.estado === 'atendida').length)
  const moneda = $derived(base?.moneda ?? '')
  const variacion = (a: number, b: number) => (b ? Math.round(((a - b) / b) * 100) : undefined)
  const mes = (t: string) => escribirFecha(`${t}-01`).split(' ')[1] ?? t
  const pasos = $derived(base ? [
    { listo: base.ajustes.guardado, texto: 'Revisa el horario y las especialidades' },
    { listo: base.especialistas.length > 0, texto: 'Agrega a quienes atienden' },
    { listo: base.tratamientos.length > 0, texto: 'Carga los tratamientos y sus precios' },
  ] : [])
  const llamar = (c: Contacto, control: boolean) => whatsapp(c.telefono, base!.ajustes, control
    ? `Hola, ${c.nombre}. En ${m.empresa.nombre} ya te toca tu próximo control. ¿Qué día te queda bien?`
    : `Hola, ${c.nombre}. Te escribimos de ${m.empresa.nombre} por tu saldo pendiente de ${dinero(c.dato, moneda)}.`)
</script>

<Cabecera titulo={base ? escribirFecha(base.hoy, 'larga').replace(/^./, (x) => x.toUpperCase()) : 'Inicio'} accion={m.puede('dental.agendar') && base?.especialistas.length ? { texto: 'Nueva cita', onclick: () => (editando = {}) } : undefined} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base || !d}
  {#if !error}<Cargando />{/if}
{:else}
  {#if m.puede('dental.configurar') && pasos.some((p) => !p.listo)}
    <section class="guia">
      <div><strong>Prepara tu consultorio</strong><ul>{#each pasos as p (p.texto)}<li class={{ listo: p.listo }}><Icono nombre={p.listo ? 'listo' : 'derecha'} medida={16} />{p.texto}</li>{/each}</ul></div>
      <Boton tono="principal" href={m.enlace('/ajustes')}>Continuar</Boton>
    </section>
  {/if}
  <Tablero>
    <Indicador etiqueta="Citas de hoy" valor={String(activas.length)} href={m.enlace('/agenda')} />
    <Indicador etiqueta="Pacientes nuevos este mes" valor={String(d.nuevos)} cambio={variacion(d.nuevos, d.nuevos_antes)} href={m.enlace('/pacientes')} />
    <Indicador etiqueta={d.pendientes === 1 ? '1 presupuesto por responder' : `${d.pendientes} presupuestos por responder`} valor={dinero(d.pend_monto, moneda)} href={m.enlace('/presupuestos')} />
    {#if d.por_cobrar}<Indicador etiqueta="Por cobrar" valor={dinero(d.por_cobrar, moneda)} href={m.enlace(m.puede('dental.cobrar') ? '/caja/por-cobrar' : '/pacientes')} />{:else}<Indicador etiqueta="Pacientes" valor={String(d.pacientes)} href={m.enlace('/pacientes')} />{/if}

    <Panel titulo="Agenda de hoy" detalle={activas.length ? `${atendidas} de ${activas.length} atendidos` : ''}>
      {#if activas.length === 0}<p>No hay citas para hoy.</p>{/if}
      <ul class="citas">
        {#each activas as c (c.id)}
          <li><button type="button" onclick={() => (abierta = c)}>
            <time>{hora(c.inicio)}</time><i style:background="var(--serie-{base.especialistas.find((p) => p.id === c.especialista_id)?.color ?? 1})"></i>
            <span><strong>{c.paciente}</strong><small>{c.motivo || 'Sin motivo'}</small></span><Estado tipo={ESTADOS[c.estado]!.tipo}>{ESTADOS[c.estado]!.texto}</Estado>
          </button></li>
        {/each}
      </ul>
    </Panel>
    <Panel titulo="Por llamar" detalle="Controles de esta semana o vencidos, sin cita">
      {#if d.controles.length === 0}<p>Nadie por ahora.</p>{/if}
      {@render contactos(d.controles, true)}
      {#if d.deudores.length > 0}<h3>Con saldo pendiente</h3>{@render contactos(d.deudores, false)}{/if}
    </Panel>
    {#if d.finanzas}
      <Panel titulo="Ingresos y gastos" detalle="Últimos seis meses" ancho={4}>
        <Barras titulo="Ingresos y gastos por mes" categorias={d.finanzas.mes.map(mes)} series={[{ nombre: 'Ingresos', valores: d.finanzas.ingresos.map(Number) }, { nombre: 'Gastos', valores: d.finanzas.gastos.map(Number) }]} formato={(n) => dinero(n, moneda)} />
      </Panel>
    {/if}
  </Tablero>
{/if}

{#snippet contactos(lista: Contacto[], control: boolean)}
  <ul class="contactos">
    {#each lista as c (c.id)}
      {const aviso = $derived(llamar(c, control))}
      <li><a href={m.enlace(`/pacientes/${c.id}${control ? '' : '/cuenta'}`)}>{c.nombre}</a><span class={{ vencido: control && c.dato < base!.hoy }}>{control ? escribirFecha(c.dato) : dinero(c.dato, moneda)}</span>
        {#if aviso}<a href={aviso} target="_blank" rel="noopener" aria-label="Escribir a {c.nombre} por WhatsApp">WhatsApp</a>{:else}<span>Sin teléfono</span>{/if}</li>
    {/each}
  </ul>
{/snippet}

{#if base && abierta}
  <FichaCita {m} {base} cita={abierta} alCambiar={(c) => { abierta = c; traer() }} alEditar={() => { editando = abierta; abierta = null }} alCerrar={() => (abierta = null)} />
{/if}
{#if base && editando}
  <VentanaCita {m} {base} inicial={editando} alGuardar={() => { editando = null; traer() }} alCerrar={() => (editando = null)} />
{/if}

<style>
  ul { margin: 0; padding: 0; list-style: none; }
  p { margin: 0; color: var(--texto-suave); }
  .guia { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--e3); margin-bottom: var(--e4); padding: var(--e4); border: 1px solid var(--acento); border-radius: var(--radio); }
  .guia li { display: flex; align-items: center; gap: var(--e2); }
  .listo { color: var(--texto-suave); text-decoration: line-through; }
  .citas button { display: flex; align-items: center; gap: var(--e3); width: 100%; min-height: 3rem; padding: var(--e1) var(--e2); border: 0; border-top: 1px solid var(--borde); background: none; text-align: left; cursor: pointer; }
  .citas li:first-child button { border-top: 0; }
  .citas button:hover { background: var(--tenue); }
  .citas span { flex: 1; min-width: 0; display: grid; }
  .citas :is(strong, small) { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  strong { font-weight: 550; }
  small { color: var(--texto-suave); }
  time { font-variant-numeric: tabular-nums; }
  i { flex: none; width: 0.625rem; height: 0.625rem; border-radius: 50%; }
  h3 { margin: var(--e4) 0 var(--e1); font-size: 0.875rem; font-weight: 600; }
  .contactos li { display: flex; align-items: center; gap: var(--e3); min-height: 2.5rem; border-top: 1px solid var(--borde); }
  .contactos li:first-child { border-top: 0; }
  .contactos a:first-child { flex: 1; min-width: 0; color: var(--texto); text-decoration: none; }
  .contactos a:first-child:hover { text-decoration: underline; }
  .contactos span { color: var(--texto-suave); font-size: 0.875rem; font-variant-numeric: tabular-nums; }
  .contactos .vencido { color: var(--alerta); }
</style>
