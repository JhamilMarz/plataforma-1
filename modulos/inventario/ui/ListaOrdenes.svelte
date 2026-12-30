<!-- Lista de ventas o compras. Con contacto, solo las de esa persona. -->
<script lang="ts">
  import { Aviso, Buscador, Cabecera, Estado, Paginador, Pestanas, Tabla, Vacio, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { dinero } from './numeros.ts'
  import { COLOR, TIPOS, numeroDe, type EstadoOrden, type Tipo } from './textos.ts'
  import type { OrdenResumen } from './tipos.gen.ts'

  let { m, tipo, contacto = '', estado: inicial = '' }: { m: ContextoModulo; tipo: Tipo; contacto?: string; estado?: string } = $props()
  const t = $derived(TIPOS[tipo])
  let busca = $state('')
  // svelte-ignore state_referenced_locally
  let estado = $state(inicial)
  const lista = crearLista((c) => m.api.get<Pagina<OrdenResumen>>(t.ruta, c), {
    filtros: () => ({ q: busca.trim(), estado, contacto }),
    contar: async (f) => (await m.api.get<{ total: number }>(`${t.ruta}/total`, f)).total,
  })
</script>

{#if !contacto}
  <Cabecera titulo={t.titulo} accion={{ texto: t.nueva, href: m.enlace(`${t.ruta}/nueva`) }} />
  <Buscador etiqueta="Buscar por número o {t.contacto.toLowerCase()}" bind:valor={busca} />
  <Pestanas etiqueta="Estado" bind:valor={estado} opciones={[
    { id: '', texto: 'Todas' }, { id: 'pendientes', texto: t.pendientes }, { id: 'porpagar', texto: t.porpagar }, { id: 'borrador', texto: tipo === 'venta' ? 'Cotizaciones' : 'Borradores' },
    { id: 'completa', texto: `${t.estados.completa}s` }, { id: 'anulada', texto: 'Anuladas' },
  ]} />
{/if}

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Número', ...(contacto ? [] : [t.contacto]), 'Fecha', 'Estado', { texto: t.debe, numero: true }, { texto: 'Total', numero: true }]}>
    {#each lista.items as o (o.id)}
      <tr>
        <td><a href={m.enlace(`${t.ruta}/${o.id}`)}>{numeroDe(tipo, o.numero)}</a></td>
        {#if !contacto}<td>{o.contacto || t.sinContacto}</td>{/if}
        <td>{escribirFecha(o.fecha)}</td>
        <td><Estado tipo={COLOR[o.estado as EstadoOrden]}>{t.estados[o.estado as EstadoOrden]}</Estado></td>
        <td class="numero" data-unidad={Number(o.saldo) ? (Number(o.saldo) > 0 ? t.debe.toLowerCase() : 'a favor') : undefined}>{Number(o.saldo) ? dinero(m.empresa, o.saldo) : ''}</td>
        <td class="numero fin">{dinero(m.empresa, o.total)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca || estado || contacto}<Aviso>No hay {t.titulo.toLowerCase()} para mostrar aquí.</Aviso>
  {:else}<Vacio titulo="Todavía no hay {t.titulo.toLowerCase()}" detalle={t.vacio} accion={{ texto: t.nueva, href: m.enlace(`${t.ruta}/nueva`) }} />{/if}
{/if}
