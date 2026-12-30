<!-- Todo el dinero que entra y sale, y las cajas de cada persona. -->
<script lang="ts">
  import { Aviso, Boton, Buscador, Cabecera, Cargando, Estado, Indicador, Paginador, Pestanas, Seleccion, Tabla, Tablero, Vacio, comoError, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Movimientos from './Movimientos.svelte'
  import Periodo from './Periodo.svelte'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { METODOS, TIPOS, dinero, entra, texto } from './comun.ts'
  import { descargar, paraExcel } from './csv.ts'
  import type { Caja, Movimiento, ResumenMovimientos } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let error = $state('')
  let parte = $state('movimientos')
  let busca = $state('')
  let tipo = $state('')
  let categoria = $state('')
  let resumen = $state.raw<ResumenMovimientos>()
  let bajando = $state(false)
  let desde = $state('')
  let hasta = $state('')
  let ventana = $state<'' | 'gasto' | 'ingreso'>('')
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (base = b), (e) => (error = comoError(e).message))
  const moneda = $derived(base?.moneda ?? '')

  const filtros = $derived({ q: busca.trim(), tipo, desde, hasta, categoria: tipo === 'gasto' ? categoria : '' })
  let vuelta = $state(0)
  $effect(() => {
    void vuelta
    const f = filtros
    m.api.get<ResumenMovimientos>('/movimientos/resumen', f).then((x) => { if (f === filtros) resumen = x }, () => {})
  })
  const lista = crearLista((c) => m.api.get<Pagina<Movimiento>>('/movimientos', c), {
    filtros: () => filtros,
    contar: async (f) => (await m.api.get<{ total: number }>('/movimientos/total', f)).total,
  })
  const cajas = crearLista((c) => m.api.get<Pagina<Caja>>('/cajas', c))
  const MAXIMO = 5000
  async function bajar() {
    bajando = true
    try {
      const filas: Movimiento[] = []
      let despues: string | null = null
      do {
        const p: Pagina<Movimiento> = await m.api.get<Pagina<Movimiento>>('/movimientos', { ...filtros, limite: 100, despues })
        filas.push(...p.items)
        despues = p.siguiente
      } while (despues && filas.length < MAXIMO)
      descargar(`movimientos-${desde}-${hasta}.csv`, [['Recibo', 'Fecha', 'Tipo', 'Categoría', 'Paciente', 'Concepto', 'Forma de pago', 'Monto', 'Registrado por', 'Estado'],
        ...filas.map((x) => [x.numero, x.fecha, TIPOS[x.tipo] ?? x.tipo, x.categoria, x.paciente, x.concepto, texto(METODOS, x.metodo), `${entra(x.tipo) ? '' : '-'}${paraExcel(x.monto)}`, x.autor, x.anulado_en ? 'Anulado' : ''])])
      if (despues) error = `Se descargaron los ${MAXIMO} más nuevos. Elige un periodo más corto para el resto.`
    } catch (e) {
      error = comoError(e).message
    } finally {
      bajando = false
    }
  }
  const cuando = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
</script>

<Cabecera titulo="Finanzas" accion={{ texto: 'Registrar gasto', onclick: () => (ventana = 'gasto') }}><Boton onclick={() => (ventana = 'ingreso')}>Otro ingreso</Boton></Cabecera>
{#if error || lista.error || cajas.error}<Aviso tipo="error">{error || lista.error || cajas.error}</Aviso>{/if}
<Pestanas etiqueta="Qué ver" bind:valor={parte} opciones={[{ id: 'movimientos', texto: 'Movimientos' }, { id: 'cajas', texto: 'Cajas' }]} />
{#if !base}
  {#if !error}<Cargando />{/if}
{:else if parte === 'movimientos'}
  <Buscador etiqueta="Buscar por paciente, concepto o recibo" bind:valor={busca} />
  <Periodo hoy={base.hoy} bind:desde bind:hasta />
  <div><Seleccion etiqueta="Tipo" vacio="Todos" opciones={Object.entries(TIPOS).map(([id, texto]) => ({ id, texto }))} bind:valor={tipo} />
    {#if tipo === 'gasto'}<Seleccion etiqueta="Categoría" vacio="Todas" opciones={base.categorias_gasto.map((c) => ({ id: c, texto: c }))} bind:valor={categoria} />{/if}
    <Boton onclick={bajar} disabled={bajando || lista.items.length === 0}>{bajando ? 'Preparando…' : 'Descargar para Excel'}</Boton></div>
  {#if resumen}<section><Tablero><Indicador etiqueta="Ingresos" valor={dinero(resumen.ingresos, moneda)} /><Indicador etiqueta="Gastos" valor={dinero(resumen.gastos, moneda)} /><Indicador etiqueta="Resultado" valor={dinero(resumen.resultado, moneda)} /></Tablero></section>{/if}
  {#if lista.items.length > 0}<Movimientos {m} items={lista.items} {moneda} /><Paginador {lista} />{:else if !lista.cargando}<Vacio titulo="No hay movimientos en este periodo" />{/if}
{:else if cajas.items.length > 0}
  <Tabla acciones={false} columnas={['Responsable', 'Abrió', 'Cerró', { texto: 'Efectivo esperado', numero: true }, { texto: 'Diferencia', numero: true }]}>
    {#each cajas.items as c (c.id)}
      <tr><td><a href={m.enlace(`/caja/${c.id}`)}>{c.responsable}</a></td><td>{cuando.format(new Date(c.abierta_en))}</td>
        <td>{#if c.cerrada_en}{cuando.format(new Date(c.cerrada_en))}{:else}<Estado tipo="bien">Abierta</Estado>{/if}</td><td class="numero fin">{dinero(c.esperado, moneda)}</td><td class="numero">{#if c.cerrada_en}<span class={{ mal: Number(c.diferencia) !== 0 }}>{dinero(c.diferencia, moneda)}</span>{/if}</td></tr>
    {/each}
  </Tabla>
  <Paginador lista={cajas} />
{:else if !cajas.cargando}<Vacio titulo="Todavía no se abrió ninguna caja" />{/if}

{#if base && ventana}
  <VentanaMovimiento {m} {base} tipo={ventana} alGuardar={() => { ventana = ''; lista.recargar(); vuelta++ }} alCerrar={() => (ventana = '')} />
{/if}

<style>
  div { display: flex; flex-wrap: wrap; align-items: end; gap: var(--e3); margin-bottom: var(--e4); }
  div > :global([data-campo]) { flex: 0 1 14rem; }
  section { margin-bottom: var(--e4); }
  .mal { color: var(--peligro); }
</style>
