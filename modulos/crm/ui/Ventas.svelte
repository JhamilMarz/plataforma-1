<!-- Tablero de ventas por etapa, y las mismas ventas en lista. -->
<script lang="ts">
  import { Aviso, Buscador, Cabecera, Pestanas, type ContextoModulo } from '@plataforma/ui'
  import ListaVentas from './ListaVentas.svelte'
  import Quien from './Quien.svelte'
  import TableroVentas from './TableroVentas.svelte'
  import VentanaVenta from './VentanaVenta.svelte'
  import { usarBase } from './base.svelte.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  let ver = $state('tablero')
  let busca = $state('')
  let etapa = $state<string | null>(null) // null: ventana cerrada
</script>

<Cabecera titulo="Ventas" accion={m.puede('crm.editar') ? { texto: 'Nueva venta', onclick: () => (etapa = '') } : undefined}><Quien {m} /></Cabecera>
<Buscador etiqueta="Buscar venta o cliente" bind:valor={busca} />
<Pestanas etiqueta="Qué ventas ver" bind:valor={ver} opciones={[{ id: 'tablero', texto: 'Tablero' }, { id: 'espera', texto: 'Por responder' }, { id: 'abierta', texto: 'Abiertas' }, { id: 'ganada', texto: 'Ganadas' }, { id: 'perdida', texto: 'Perdidas' }]} />

{#if ver === 'tablero'}
  {#if base.lista && base.etapas.length === 0}<Aviso>Todavía no hay etapas de venta.</Aviso>
  {:else}<TableroVentas {m} busca={busca.trim()} alAgregar={(id) => (etapa = id)} alVerTodas={() => (ver = 'abierta')} />{/if}
{:else}
  {#key ver}<ListaVentas {m} estado={ver} busca={busca.trim()} />{/key}
{/if}

{#if etapa !== null}<VentanaVenta {m} {etapa} alGuardar={(id) => { etapa = null; m.ir(`/ventas/${id}`) }} alCerrar={() => (etapa = null)} />{/if}
