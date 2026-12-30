<!-- Ficha de un paciente: historia, odontograma, presupuestos, cuenta y archivos. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Detalle, Estado, Menu, Panel, Pestanas, Tabla, Vacio, comoError, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Alertas from './Alertas.svelte'
  import Archivos from './Archivos.svelte'
  import Historia from './Historia.svelte'
  import Odontograma from './Odontograma.svelte'
  import Saldo from './Saldo.svelte'
  import VentanaAntecedentes from './VentanaAntecedentes.svelte'
  import VentanaCita from './VentanaCita.svelte'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { ESTADOS, TIPOS, METODOS, denticionDe, dinero, entra, estadoDe, hora, texto, whatsapp } from './comun.ts'
  import type { Cita, Clinica, Cuenta, DatosHallazgo, Hallazgo, Paciente } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  // svelte-ignore state_referenced_locally
  const id = m.params.id!
  // svelte-ignore state_referenced_locally
  const clinico = m.puede('dental.clinica')
  // svelte-ignore state_referenced_locally
  let parte = $state(['odontograma', 'cuenta', 'citas', 'archivos', 'datos'].includes(m.params.parte ?? '') ? m.params.parte! : clinico ? 'historia' : 'cuenta')
  let base = $state.raw<Base>()
  let p = $state.raw<Paciente>()
  let cuenta = $state.raw<Cuenta>()
  let clinica = $state.raw<Clinica>()
  let citas = $state.raw<Cita[]>([])
  let error = $state('')
  let ventana = $state<'' | 'cita' | 'pago' | 'devolucion' | 'antecedentes'>('')
  let denticion = $state('')

  async function traer() {
    try {
      const [b, x, c, y, h] = await Promise.all([pedirBase(m), m.api.get<Paciente>(`/pacientes/${id}`), m.api.get<Cuenta>(`/pacientes/${id}/cuenta`), m.api.get<Cita[]>(`/pacientes/${id}/citas`), clinico ? m.api.get<Clinica>(`/pacientes/${id}/clinica`) : undefined])
      denticion ||= denticionDe(x.edad, h?.hallazgos ?? [])
      ;[base, p, cuenta, citas, clinica, error] = [b, x, c, y, h, '']
    } catch (e) {
      error = comoError(e).message
    }
  }
  traer()

  async function marcar(d: DatosHallazgo) {
    try {
      const h = await m.api.post<Hallazgo>(`/pacientes/${id}/hallazgos`, d)
      if (clinica && !clinica.hallazgos.some((x) => x.id === h.id)) clinica = { ...clinica, hallazgos: [...clinica.hallazgos, h] }
    } catch (e) { error = comoError(e).message }
  }
  async function quitar(ids: string[]) {
    try {
      await Promise.all(ids.map((x) => m.api.delete(`/hallazgos/${x}`)))
      if (clinica) clinica = { ...clinica, hallazgos: clinica.hallazgos.filter((h) => !ids.includes(h.id)) }
    } catch (e) { error = comoError(e).message }
  }
  // Vienen de la más nueva a la más antigua: la última que cumple es la próxima.
  const proxima = $derived(citas.findLast((c) => c.fecha >= (base?.hoy ?? '') && ['programada', 'confirmada', 'en_sala'].includes(c.estado)))
  const veces = $derived(clinica?.evoluciones.filter((e) => !e.anulada_en).length ?? 0)
  const moneda = $derived(base?.moneda ?? '')
  const conOdontograma = $derived(clinico && base?.especialidades.some((e) => e.odontograma && base!.ajustes.especialidades.includes(e.id)))
  const aviso = $derived(p && base ? whatsapp(p.telefono, base.ajustes, `Hola, ${p.nombre}. Te escribimos de ${m.empresa.nombre}.`) : '')
  const enCuotas = $derived(cuenta?.presupuestos.find((b) => b.cuotas > 0 && b.estado === 'aprobado'))
  // Lo que debe. Si está al día, la próxima cuota.
  const sugerido = $derived(!cuenta ? '' : Number(cuenta.saldo) > 0 ? cuenta.saldo : enCuotas && enCuotas.vencidas < enCuotas.cuotas && Number(cuenta.saldo) === 0 ? enCuotas.cuota : '')
  const problemas = $derived(clinica?.hallazgos.filter((h) => base?.marcas.find((x) => x.id === h.marca)?.pendiente).length ?? 0)
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !p || !base || !cuenta}
  {#if !error}<Cargando />{/if}
{:else}
  <Cabecera titulo={p.nombre}>
    {#if m.puede('dental.atender')}<Boton tono="principal" href={m.enlace(`/pacientes/${id}/atender`)}>Atender</Boton>{/if}
    {#if m.puede('dental.agendar')}<Boton onclick={() => (ventana = 'cita')}>Nueva cita</Boton>{/if}
    {#if m.puede('dental.cobrar')}<Boton tono={m.puede('dental.atender') ? 'secundario' : 'principal'} onclick={() => (ventana = 'pago')}>Cobrar</Boton>{/if}
    <Menu etiqueta="Más acciones" opciones={[
      ...(m.puede('dental.presupuestar') ? [{ texto: 'Nuevo presupuesto', href: m.enlace(`/pacientes/${id}/presupuesto`) }] : []),
      ...(m.puede('dental.agendar') ? [{ texto: 'Modificar datos', href: m.enlace(`/pacientes/${id}/editar`) }] : []),
      ...(m.puede('dental.cobrar') ? [{ texto: 'Devolver dinero', alElegir: () => { ventana = 'devolucion' } }] : []),
      ...(clinico ? [{ texto: 'Imprimir historia clínica', href: m.enlace(`/pacientes/${id}/imprimir`) }] : []),
      { texto: 'Ver datos personales', alElegir: () => { parte = 'datos' } },
    ]} />
  </Cabecera>
  <p class="resumen">
    {#if p.edad != null}<span>{p.edad} años</span>{/if}{#if p.telefono}<span>{p.telefono}{#if aviso}{' '}<a href={aviso} target="_blank" rel="noopener">WhatsApp</a>{/if}</span>{/if}
    <Saldo saldo={p.saldo} {moneda} />{#if veces}<span>{veces === 1 ? '1 atención' : `${veces} atenciones`}</span>{/if}{#if proxima}<span>Próxima cita: {escribirFecha(proxima.fecha)}, {hora(proxima.inicio)}</span>{/if}{#if p.proximo_control}<span>Control: {escribirFecha(p.proximo_control)}</span>{/if}{#if !p.activo}<Estado tipo="inactivo">Archivado</Estado>{/if}
  </p>
  {#if clinica}<Alertas a={clinica.antecedentes} alEditar={m.puede('dental.atender') ? () => (ventana = 'antecedentes') : undefined} />{/if}
  <Pestanas etiqueta="Parte de la ficha" bind:valor={parte} opciones={[
    ...(clinico ? [{ id: 'historia', texto: 'Historia clínica' }] : []), ...(conOdontograma ? [{ id: 'odontograma', texto: 'Odontograma', ...(problemas ? { cuenta: problemas } : {}) }] : []),
    { id: 'cuenta', texto: 'Presupuestos y pagos' }, { id: 'citas', texto: 'Citas' }, ...(clinico ? [{ id: 'archivos', texto: 'Radiografías y archivos' }] : []), { id: 'datos', texto: 'Datos' },
  ]} />

  {#if parte === 'historia' && clinica}
    <Historia {m} {base} {clinica} {cuenta} {citas} alCambiar={traer} />
  {:else if parte === 'odontograma' && clinica}
    <Pestanas etiqueta="Dentición" bind:valor={denticion} opciones={[{ id: 'permanente', texto: 'Permanente' }, { id: 'mixta', texto: 'Mixta' }, { id: 'temporal', texto: 'De leche' }]} />
    <Odontograma hallazgos={clinica.hallazgos} marcas={base.marcas} {denticion} alMarcar={m.puede('dental.atender') ? marcar : undefined} alQuitar={quitar} />
    <div class="pie">{#if m.puede('dental.presupuestar') && problemas > 0}<Boton tono="principal" href={m.enlace(`/pacientes/${id}/presupuesto`)}>Presupuestar lo marcado</Boton>{/if}</div>
  {:else if parte === 'cuenta'}
    <dl>
      <div><dt>Realizado</dt><dd>{dinero(cuenta.realizado, moneda)}</dd></div>{#if enCuotas}<div><dt>Corresponde pagar hasta hoy</dt><dd>{dinero(cuenta.exigible, moneda)}</dd></div>{/if}<div><dt>Pagado</dt><dd>{dinero(cuenta.pagado, moneda)}</dd></div>
      <div><dt>Saldo</dt><dd><Saldo saldo={cuenta.saldo} {moneda} /></dd></div><div><dt>Aprobado por hacer</dt><dd>{dinero(cuenta.por_hacer, moneda)}</dd></div>
    </dl>
    <h2>Presupuestos</h2>
    {#if cuenta.presupuestos.length === 0}<p class="nada">Sin presupuestos.</p>{:else}
      <Tabla acciones={false} columnas={['Número', 'Fecha', 'Avance', 'Estado', { texto: 'Pagado', numero: true }, { texto: 'Falta pagar', numero: true }, { texto: 'Total', numero: true }]}>
        {#each cuenta.presupuestos as b (b.id)}
          <tr><td><a href={m.enlace(`/presupuestos/${b.id}`)}>{b.directo ? 'Atención' : 'Presupuesto'} {b.numero}</a></td><td>{escribirFecha(b.fecha)}</td><td>{b.hechas} de {b.lineas}{#if b.cuotas && b.estado === 'aprobado'}. Cuota {b.vencidas} de {b.cuotas}{/if}</td>
            <td><Estado tipo={estadoDe(b).tipo}>{estadoDe(b).texto}</Estado></td><td class="numero">{#if b.pagado}<span class="solo-celular">{'Pagado '}</span>{dinero(b.pagado, moneda)}{/if}</td><td class="numero">{#if b.falta}<span class="solo-celular">{'Falta '}</span>{dinero(b.falta, moneda)}{/if}</td><td class="numero fin">{dinero(b.total, moneda)}</td></tr>
        {/each}
      </Tabla>
      <p class="nada">Los pagos cubren primero lo que ya se debe, desde el presupuesto más antiguo.</p>
    {/if}
    <h2>Pagos</h2>
    {#if cuenta.movimientos.length === 0}<p class="nada">Sin pagos.</p>{:else}
      <Tabla acciones={false} columnas={['Recibo', 'Fecha', 'Tipo', 'Forma de pago', 'Concepto', { texto: 'Monto', numero: true }]}>
        {#each cuenta.movimientos as x (x.id)}
          <tr class={{ anulado: x.anulado_en }}><td><a href={m.enlace(`/caja/recibos/${x.id}`)}>Recibo {x.numero}</a></td><td>{escribirFecha(x.fecha)}</td><td>{x.anulado_en ? 'Anulado' : TIPOS[x.tipo]}</td><td>{texto(METODOS, x.metodo)}</td><td>{x.concepto}</td>
            <td class="numero fin">{entra(x.tipo) ? '' : '−'}{dinero(x.monto, moneda)}</td></tr>
        {/each}
      </Tabla>
    {/if}
  {:else if parte === 'citas'}
    {#if citas.length === 0}<Vacio titulo="Sin citas" icono="calendario" />{:else}
      <Tabla acciones={false} columnas={['Fecha', 'Hora', 'Motivo', 'Atiende', 'Estado']}>
        {#each citas as c (c.id)}
          <tr><td>{escribirFecha(c.fecha)}</td><td>{hora(c.inicio)}</td><td>{c.motivo}{#if c.motivo_cancelacion}<small>{c.motivo_cancelacion}</small>{/if}</td><td>{base.especialistas.find((x) => x.id === c.especialista_id)?.nombre}</td><td><Estado tipo={ESTADOS[c.estado]!.tipo}>{ESTADOS[c.estado]!.texto}</Estado></td></tr>
        {/each}
      </Tabla>
    {/if}
  {:else if parte === 'archivos' && clinico}
    <Archivos {m} paciente={id} />
  {:else if parte === 'datos'}
    <Panel titulo="Datos personales">
      {#snippet acciones()}{#if m.puede('dental.agendar')}<Boton href={m.enlace(`/pacientes/${id}/editar`)}>Modificar</Boton>{/if}{/snippet}
      <Detalle datos={[{ nombre: 'Documento', valor: p.documento }, { nombre: 'Nacimiento', valor: escribirFecha(p.nacimiento) }, { nombre: 'Sexo', valor: p.sexo === 'F' ? 'Femenino' : p.sexo === 'M' ? 'Masculino' : '' }, { nombre: 'Teléfono', valor: p.telefono },
        { nombre: 'Correo', valor: p.correo }, { nombre: 'Dirección', valor: p.direccion }, { nombre: 'Responsable', valor: p.responsable }, { nombre: 'Notas', valor: p.notas }]} />
    </Panel>
  {/if}

  {#if ventana === 'cita'}
    <VentanaCita {m} {base} inicial={{ paciente_id: p.id, paciente: p.nombre }} alGuardar={() => { ventana = ''; traer() }} alCerrar={() => (ventana = '')} />
  {:else if ventana === 'pago' || ventana === 'devolucion'}
    <VentanaMovimiento {m} {base} tipo={ventana} paciente={p} saldo={cuenta.saldo} cuota={enCuotas?.cuota} sugerido={ventana === 'pago' ? sugerido : ''} alGuardar={(x) => { ventana = ''; m.ir(`/caja/recibos/${x.id}`) }} alCerrar={() => (ventana = '')} />
  {:else if ventana === 'antecedentes' && clinica}
    <VentanaAntecedentes {m} paciente={id} inicial={clinica.antecedentes} condiciones={base.condiciones} alGuardar={() => { ventana = ''; traer() }} alCerrar={() => (ventana = '')} />
  {/if}
{/if}

<style>
  .resumen { display: flex; flex-wrap: wrap; align-items: center; gap: var(--e1) var(--e4); margin: 0 0 var(--e3); color: var(--texto-suave); }
  .pie { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--e3); margin-top: var(--e4); }
  dl { display: grid; grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr)); gap: var(--e3); margin: 0; }
  dl div { padding: var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); }
  dt { color: var(--texto-suave); font-size: 0.8125rem; }
  dd { margin: 0; font-size: 1.125rem; font-variant-numeric: tabular-nums; }
  h2 { margin: var(--e5) 0 var(--e3); font-size: 1rem; font-weight: 600; }
  .nada { color: var(--texto-suave); }
  small { display: block; color: var(--texto-suave); }
  .solo-celular { display: none; }
  @media (max-width: 599px) { .solo-celular { display: inline; } }
  .anulado td { text-decoration: line-through; }
</style>
