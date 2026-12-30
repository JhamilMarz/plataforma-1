<!-- Todo el dinero que entra y sale, y las cajas de cada persona. -->
<script lang="ts">
  import { Aviso, Boton, Buscador, Cabecera, Cargando, Estado, Paginador, Pestanas, Seleccion, Tabla, Vacio, comoError, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Movimientos from './Movimientos.svelte'
  import Periodo from './Periodo.svelte'
  import VentanaMovimiento from './VentanaMovimiento.svelte'
  import { TIPOS, dinero } from './comun.ts'
  import type { Caja, Movimiento } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let error = $state('')
  let parte = $state('movimientos')
  let busca = $state('')
  let tipo = $state('')
  let desde = $state('')
  let hasta = $state('')
  let ventana = $state<'' | 'gasto' | 'ingreso'>('')
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (base = b), (e) => (error = comoError(e).message))
  const moneda = $derived(base?.moneda ?? '')

  const lista = crearLista((c) => m.api.get<Pagina<Movimiento>>('/movimientos', c), {
    filtros: () => ({ q: busca.trim(), tipo, desde, hasta }),
    contar: async (f) => (await m.api.get<{ total: number }>('/movimientos/total', f)).total,
  })
  const cajas = crearLista((c) => m.api.get<Pagina<Caja>>('/cajas', c))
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
  <div><Seleccion etiqueta="Tipo" vacio="Todos" opciones={Object.entries(TIPOS).map(([id, texto]) => ({ id, texto }))} bind:valor={tipo} /></div>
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
  <VentanaMovimiento {m} {base} tipo={ventana} alGuardar={() => { ventana = ''; lista.recargar() }} alCerrar={() => (ventana = '')} />
{/if}

<style>
  div { max-width: 14rem; margin-bottom: var(--e4); }
  .mal { color: var(--peligro); }
</style>
