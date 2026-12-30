<!-- La caja de quien la usa, y los turnos anteriores. En /caja/:id, uno de ellos. -->
<script lang="ts">
  import { Area, Aviso, Boton, Cabecera, Campo, Cargando, Estado, Paginador, Panel, Tabla, Ventana, comoError, crearFormulario, crearLista, hoy, largo, notificar, requerido, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import FichaTurno from './FichaTurno.svelte'
  import { dinero } from './dinero.ts'
  import { decimal, editable, enviar } from './numeros.ts'
  import { cuando } from './textos.ts'
  import type { FichaTurno as Ficha, MiCaja, Turno } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id)
  let caja = $state.raw<MiCaja>()
  let ficha = $state.raw<Ficha>()
  let cerrada = $state.raw<Ficha>()
  let error = $state('')
  let ventana = $state<'gasto' | 'ingreso' | 'cerrar' | ''>('')
  let clave = crypto.randomUUID()
  let vuelta = $state(0)
  const lista = crearLista((c) => m.api.get<Pagina<Turno>>('/caja/turnos', c), { filtros: () => ({ vuelta: String(vuelta) }) })

  const abrir = crearFormulario({ inicial: '' }, { inicial: [decimal(2)] }, async (d) => {
    caja = { sugerido: '', abierta: await m.api.post<Ficha>('/caja/abrir', { inicial: enviar(d.inicial) }) }
    cerrada = undefined
    vuelta++
    notificar('Caja abierta')
  })
  const mover = crearFormulario({ importe: '', motivo: '' }, { importe: [requerido('Escribe el monto.'), decimal(2)], motivo: [requerido('Escribe para qué es.'), largo(1, 120)] }, async (d) => {
    caja = { sugerido: '', abierta: await m.api.post<Ficha>('/caja/movimiento', { clave, sale: ventana === 'gasto', importe: enviar(d.importe), motivo: d.motivo, fecha: hoy() }) }
    ventana = ''
    notificar('Registrado')
  })
  const cerrar = crearFormulario({ contado: '', nota: '' }, { contado: [requerido('Cuenta el efectivo y escríbelo.'), decimal(2)], nota: [largo(0, 500)] }, async (d) => {
    cerrada = await m.api.post<Ficha>('/caja/cerrar', { contado: enviar(d.contado), nota: d.nota })
    caja = { sugerido: cerrada.turno.contado ?? '' }
    abrir.reiniciar({ inicial: editable(caja.sugerido) })
    ventana = ''
    vuelta++
  })
  $effect(() => {
    const falla = (e: unknown) => { error = comoError(e).message }
    if (id) m.api.get<Ficha>(`/caja/turnos/${id}`).then((r) => { ficha = r }, falla)
    else m.api.get<MiCaja>('/caja').then((r) => { caja = r; abrir.reiniciar({ inicial: Number(r.sugerido) ? editable(r.sugerido) : '' }) }, falla)
  })
  function abrirMovimiento(que: 'gasto' | 'ingreso') {
    clave = crypto.randomUUID()
    mover.reiniciar({ importe: '', motivo: '' })
    ventana = que
  }
</script>

{#if id}
  <Cabecera titulo={ficha ? `Caja de ${ficha.turno.hecho_por}` : 'Caja'} />
  {#if error}<Aviso tipo="error">{error}</Aviso>
  {:else if !ficha}<Cargando filas={4} />
  {:else}
    <p>Abierta {cuando(ficha.turno.abierto_en)}{ficha.turno.cerrado_en ? `, cerrada ${cuando(ficha.turno.cerrado_en)}` : ''}.</p>
    <FichaTurno {m} f={ficha} />
  {/if}
{:else}
  <Cabecera titulo="Mi caja">
    {#if caja?.abierta}
      <Boton onclick={() => abrirMovimiento('ingreso')}>Meter efectivo</Boton>
      <Boton onclick={() => abrirMovimiento('gasto')}>Gasto o retiro</Boton>
      <Boton tono="principal" onclick={() => { cerrar.reiniciar({ contado: '', nota: '' }); ventana = 'cerrar' }}>Cerrar caja</Boton>
    {/if}
  </Cabecera>
  {#if error}<Aviso tipo="error">{error}</Aviso>
  {:else if !caja}<Cargando filas={4} />
  {:else}
    {#if cerrada}
      <h2>Caja cerrada</h2>
      <FichaTurno {m} f={cerrada} />
    {/if}
    {#if caja.abierta}
      <p>Abierta {cuando(caja.abierta.turno.abierto_en)}. Tus cobros y pagos se suman solos.</p>
      <FichaTurno {m} f={caja.abierta} />
    {:else}
      <div class="abrir">
        <Panel titulo="Abrir caja" detalle="Para saber al final del día si el efectivo cuadra">
          <form onsubmit={(e) => { e.preventDefault(); abrir.enviar() }} novalidate>
            <Campo etiqueta="Efectivo para dar cambio" bind:valor={abrir.valores.inicial} error={abrir.errores.inicial} inputmode="decimal" autocomplete="off" placeholder="0" ayuda={Number(caja.sugerido) ? 'Es lo que contaste al cerrar la última vez. Cámbialo si retiraste algo.' : undefined} />
            {#if abrir.error}<Aviso tipo="error">{abrir.error}</Aviso>{/if}
            <Boton tono="principal" type="submit" disabled={abrir.ocupado}>Abrir caja</Boton>
          </form>
        </Panel>
      </div>
    {/if}
  {/if}

  {#if lista.items.length > 0}
    <h2>Turnos</h2>
    <Tabla acciones={false} columnas={['Persona', 'Abierta', 'Cerrada', { texto: 'Contado', numero: true }, { texto: 'Diferencia', numero: true }]}>
      {#each lista.items as t (t.id)}
        <tr>
          <td><a href={m.enlace(`/caja/${t.id}`)}>{t.hecho_por}</a></td>
          <td>{cuando(t.abierto_en)}</td>
          <td>{#if t.cerrado_en}{cuando(t.cerrado_en)}{:else}<Estado tipo="bien">Abierta</Estado>{/if}</td>
          <td class="numero">{t.contado == null ? '' : dinero(m.empresa, t.contado)}</td>
          <td class="numero fin">{#if t.diferencia != null}{#if Number(t.diferencia)}<Estado tipo="alerta">{dinero(m.empresa, t.diferencia)}</Estado>{:else}Cuadró{/if}{/if}</td>
        </tr>
      {/each}
    </Tabla>
    <Paginador {lista} />
  {/if}
{/if}

{#if ventana === 'gasto' || ventana === 'ingreso'}
  <Ventana titulo={ventana === 'gasto' ? 'Gasto o retiro' : 'Meter efectivo'} accion="Registrar" f={mover} alCerrar={() => (ventana = '')}>
    <Campo etiqueta="Monto" obligatorio bind:valor={mover.valores.importe} error={mover.errores.importe} inputmode="decimal" autocomplete="off" />
    <Campo etiqueta="Para qué" obligatorio bind:valor={mover.valores.motivo} error={mover.errores.motivo} autocomplete="off" placeholder={ventana === 'gasto' ? 'Transporte, almuerzo, retiro del dueño…' : 'Más cambio'} />
  </Ventana>
{:else if ventana === 'cerrar'}
  <Ventana titulo="Cerrar caja" accion="Cerrar caja" f={cerrar} alCerrar={() => (ventana = '')}>
    <Campo etiqueta="Cuánto efectivo hay" obligatorio bind:valor={cerrar.valores.contado} error={cerrar.errores.contado} inputmode="decimal" autocomplete="off" ayuda="Cuenta billetes y monedas, también el cambio con el que empezaste." />
    <Area etiqueta="Nota (opcional)" bind:valor={cerrar.valores.nota} error={cerrar.errores.nota} />
  </Ventana>
{/if}

<style>
  p { color: var(--texto-suave); }
  h2 { margin: var(--e5) 0 var(--e3); font-size: 1.0625rem; }
  .abrir { max-width: 28rem; margin-top: var(--e4); }
  form { display: grid; gap: var(--e4); }
</style>
