<!-- Todo lo de una atención en una pantalla y un solo guardado: qué se hizo, la
     nota, las indicaciones y el próximo control. -->
<script lang="ts">
  import { Area, Aviso, Boton, Cabecera, Cargando, Confirmar, Fecha, Panel, Seleccion, comoError, escribirFecha, notificar, sumarDias, sumarMeses, type ContextoModulo, type ErrorApi } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Alertas from './Alertas.svelte'
  import Lineas, { nuevaFila, paraEnviar, type Fila } from './Lineas.svelte'
  import VentanaAntecedentes from './VentanaAntecedentes.svelte'
  import { explicar, revisarAlergias } from './alergias.ts'
  import { centavos, dinero } from './comun.ts'
  import type { Cita, Clinica, Linea, Paciente } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let cita = $state.raw<Cita>()
  let p = $state.raw<Paciente>()
  let clinica = $state.raw<Clinica>()
  let error = $state('')
  let fallo = $state.raw<ErrorApi>()
  let ocupado = $state(false)
  let antecedentes = $state(false)

  let quien = $state('')
  let hechas = $state<string[]>([])
  let siguen = $state<string[]>([])
  let adicionales = $state<Fila[]>([])
  let nota = $state('')
  let indicaciones = $state('')
  let control = $state('')
  let revisando = $state(false)

  async function traer() {
    try {
      const c = m.params.cita ? await m.api.get<Cita>(`/citas/${m.params.cita}`) : undefined
      const id = c?.paciente_id ?? m.params.id!
      const [b, x, h] = await Promise.all([pedirBase(m), m.api.get<Paciente>(`/pacientes/${id}`), m.api.get<Clinica>(`/pacientes/${id}/clinica`)])
      const activos = b.especialistas.filter((e) => e.activo)
      if (!quien) quien = c?.especialista_id ?? (activos.length === 1 ? activos[0]!.id : h.pendientes[0]?.especialista_id ?? h.evoluciones[0]?.especialista_id ?? '')
      // Lo que se citó para hacer ya viene puesto. Se quita si no se hizo.
      if (c?.motivo && !p) {
        const suyos = h.pendientes.filter((l) => l.nombre === c.motivo)
        const t = b.tratamientos.find((x) => x.activo && x.nombre === c.motivo)
        if (suyos.length === 1) hechas = [suyos[0]!.id]
        else if (suyos.length === 0 && t) adicionales = [nuevaFila(t)]
      }
      ;[cita, base, p, clinica] = [c, b, x, h]
    } catch (e) {
      error = comoError(e).message
    }
  }
  traer()

  const moneda = $derived(base?.moneda ?? '')
  const total = $derived(((clinica?.pendientes ?? []).filter((l) => hechas.includes(l.id) && !siguen.includes(l.id)).reduce((s, l) => s + centavos(l.importe), 0) + adicionales.reduce((s, l) => s + (centavos(l.precio) || 0), 0)) / 100)
  const ultimas = $derived((clinica?.evoluciones ?? []).filter((e) => !e.anulada_en).slice(0, 3))
  const coincidencias = $derived(revisarAlergias(`${indicaciones} ${nota}`, clinica?.antecedentes.alergias ?? ''))
  const lugar = (l: Linea) => [l.pieza ? `pieza ${l.pieza}` : '', l.caras].filter(Boolean).join(', ')

  // Con una coincidencia de alergia pide confirmarlo. No lo impide: decide quien atiende.
  const enviar = () => (coincidencias.length > 0 ? (revisando = true) : terminar())
  async function terminar() {
    revisando = false
    ocupado = true
    fallo = undefined
    try {
      await m.api.post(`/pacientes/${p!.id}/atenciones`, { cita_id: cita?.id ?? '', especialista_id: quien, nota, indicaciones, hechas: hechas.filter((x) => !siguen.includes(x)), avances: hechas.filter((x) => siguen.includes(x)), adicionales: paraEnviar(adicionales), control })
      notificar('Atención guardada')
      m.ir(`/pacientes/${p!.id}${m.puede('dental.cobrar') && total > 0 ? '/cuenta' : ''}`)
    } catch (e) {
      fallo = comoError(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !p || !base || !clinica}
  {#if !error}<Cargando />{/if}
{:else}
  <Cabecera titulo="Atender a {p.nombre}" />
  <Alertas a={clinica.antecedentes} alEditar={() => (antecedentes = true)} />
  <div class="dos">
    <form onsubmit={(e) => { e.preventDefault(); enviar() }}>
      {#if cita?.motivo}<p class="motivo">Motivo de la cita: <strong>{cita.motivo}</strong></p>{/if}
      <fieldset>
        <legend>¿Qué se hizo hoy?</legend>
        {#each clinica.pendientes as l (l.id)}
          <div class="linea">
            <label><input type="checkbox" value={l.id} bind:group={hechas} /><span>{l.nombre}<small>{[lugar(l), l.sesiones ? `van ${l.sesiones} ${l.sesiones === 1 ? 'sesión' : 'sesiones'}` : ''].filter(Boolean).join(', ')}</small></span><span class="monto">{dinero(l.importe, moneda)}</span></label>
            {#if hechas.includes(l.id)}<label class="sigue"><input type="checkbox" value={l.id} bind:group={siguen} /><span>Sigue en otra sesión. Se cobra al terminar.</span></label>{/if}
          </div>
        {/each}
        <Lineas bind:filas={adicionales} tratamientos={base.tratamientos} {moneda} etiqueta={clinica.pendientes.length > 0 ? 'Otro tratamiento, fuera del presupuesto' : 'Tratamiento'} error={fallo?.campos.adicionales ?? fallo?.campos.hechas} />
      </fieldset>
      <Area etiqueta="Nota clínica" rows={4} bind:valor={nota} error={fallo?.campos.nota} />
      <Area etiqueta="Indicaciones y receta" bind:valor={indicaciones} error={fallo?.campos.indicaciones} />
      {#if coincidencias.length > 0}<div class="alergia" role="alert"><strong>Revisa las alergias de {p.nombre}.</strong> {coincidencias.map(explicar).join('; ')}. Registrado: {clinica.antecedentes.alergias}.</div>{/if}
      <div class="control">
        <Fecha etiqueta="Próximo control" min={base.hoy} bind:valor={control} error={fallo?.campos.control} />
        <div class="atajos">
          {#each [['1 semana', sumarDias(base.hoy, 7)], ['1 mes', sumarMeses(base.hoy, 1)], ['3 meses', sumarMeses(base.hoy, 3)], ['6 meses', sumarMeses(base.hoy, 6)]] as const as [t, d] (t)}
            <button type="button" aria-pressed={control === d} onclick={() => (control = control === d ? '' : d)}>{t}</button>
          {/each}
        </div>
      </div>
      <Seleccion etiqueta="Atendió" obligatorio opciones={base.especialistas.filter((e) => e.activo || e.id === quien).map((e) => ({ id: e.id, texto: e.nombre }))} bind:valor={quien} error={fallo?.campos.especialista_id} />
      {#if fallo}<Aviso tipo="error">{fallo.message}</Aviso>{/if}
      <footer><Boton tono="principal" type="submit" disabled={ocupado}>{ocupado ? 'Guardando…' : 'Terminar atención'}</Boton><Boton href={m.enlace(`/pacientes/${p.id}`)}>Cancelar</Boton>{#if total > 0}<span>Por cobrar hoy: <strong>{dinero(total, moneda)}</strong></span>{/if}</footer>
    </form>
    <Panel titulo="Últimas atenciones">
      {#each ultimas as e (e.id)}
        <article><strong>{escribirFecha(e.fecha)}</strong>{#if e.hecho.length > 0}<p>{e.hecho.join('; ')}</p>{/if}{#if e.nota}<p>{e.nota}</p>{/if}</article>
      {:else}<p>Es su primera atención.</p>{/each}
      <a href={m.enlace(`/pacientes/${p.id}/odontograma`)}>Ver ficha y odontograma</a>
    </Panel>
  </div>
  {#if revisando}
    <Confirmar titulo="Coincide con una alergia registrada" detalle="{coincidencias.map(explicar).join('; ')}. En su ficha dice: {clinica.antecedentes.alergias}. ¿Guardar así?" accion="Guardar de todos modos" alConfirmar={terminar} alCerrar={() => (revisando = false)} />
  {/if}
  {#if antecedentes}
    <VentanaAntecedentes {m} paciente={p.id} inicial={clinica.antecedentes} condiciones={base.condiciones} alGuardar={() => { antecedentes = false; traer() }} alCerrar={() => (antecedentes = false)} />
  {/if}
{/if}

<style>
  .dos { display: grid; grid-template-columns: minmax(0, 1fr) minmax(16rem, 22rem); gap: var(--e5); align-items: start; }
  form { display: grid; gap: var(--e4); max-width: 46rem; }
  fieldset { min-width: 0; margin: 0; padding: 0; border: 0; }
  legend { margin-bottom: var(--e2); padding: 0; font-weight: 600; }
  .motivo { margin: 0; }
  .linea { margin-bottom: var(--e2); border: 1px solid var(--borde); border-radius: var(--radio); }
  .linea label { display: flex; align-items: center; gap: var(--e3); min-height: 2.75rem; padding: var(--e1) var(--e3); cursor: pointer; }
  .linea .sigue { min-height: 2.25rem; border-top: 1px solid var(--borde); color: var(--texto-suave); }
  .alergia { padding: var(--e3); border: 1px solid var(--peligro); border-left-width: 4px; border-radius: var(--radio); }
  .alergia strong { color: var(--peligro); }
  .linea:has(:checked) { border-color: var(--acento); background: var(--tenue); }
  .linea input { width: 1.125rem; height: 1.125rem; accent-color: var(--acento); }
  .linea span:first-of-type { flex: 1; }
  small { display: block; color: var(--texto-suave); }
  small::first-letter { text-transform: uppercase; }
  .monto { font-variant-numeric: tabular-nums; }
  .control { display: flex; flex-wrap: wrap; align-items: end; gap: var(--e3); }
  .control > :global([data-campo]) { flex: 0 1 14rem; }
  .atajos { display: flex; flex-wrap: wrap; gap: var(--e2); }
  .atajos button { min-height: var(--control); padding: 0 var(--e3); border: 1px solid var(--borde); border-radius: 1.5rem; background: var(--superficie); cursor: pointer; }
  .atajos button[aria-pressed='true'] { border-color: var(--acento); color: var(--acento); font-weight: 600; }
  footer { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e3); }
  article { padding-bottom: var(--e3); margin-bottom: var(--e3); border-bottom: 1px solid var(--borde); }
  article p { margin: var(--e1) 0 0; color: var(--texto-suave); overflow-wrap: anywhere; }
  @media (max-width: 1023px) { .dos { grid-template-columns: minmax(0, 1fr); } }
</style>
