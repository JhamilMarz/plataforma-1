<script lang="ts">
  import { Aviso, Buscador, Cabecera, Estado, Paginador, Pestanas, Tabla, Vacio, comoError, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { pedirBase } from './base.ts'
  import { PRESUPUESTO, dinero } from './comun.ts'
  import type { Presupuesto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let busca = $state('')
  let filtro = $state('todos')
  let moneda = $state('')
  let error = $state('')
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (moneda = b.moneda), (e) => (error = comoError(e).message))
  const lista = crearLista((c) => m.api.get<Pagina<Presupuesto>>('/presupuestos', c), {
    filtros: () => ({ q: busca.trim(), estado: filtro === 'todos' ? '' : filtro }),
    contar: async (f) => (await m.api.get<{ total: number }>('/presupuestos/total', f)).total,
  })
</script>

<Cabecera titulo="Presupuestos" accion={m.puede('dental.presupuestar') ? { texto: 'Nuevo presupuesto', href: m.enlace('/presupuestos/nuevo') } : undefined} />
<Buscador etiqueta="Buscar por paciente o número" bind:valor={busca} />
<Pestanas etiqueta="Estado" bind:valor={filtro} opciones={[{ id: 'todos', texto: 'Todos' }, { id: 'borrador', texto: 'Por responder' }, { id: 'aprobado', texto: 'Aprobados' }, { id: 'rechazado', texto: 'Rechazados' }, { id: 'cerrado', texto: 'Cerrados' }]} />

{#if error || lista.error}<Aviso tipo="error">{error || lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Paciente', 'Número', 'Fecha', 'Avance', 'Estado', { texto: 'Total', numero: true }]}>
    {#each lista.items as b (b.id)}
      <tr>
        <td><a href={m.enlace(`/presupuestos/${b.id}`)}>{b.paciente}</a></td><td>N.º {b.numero}</td><td>{escribirFecha(b.fecha)}</td><td>{b.hechas} de {b.lineas}</td>
        <td><Estado tipo={PRESUPUESTO[b.estado]!.tipo}>{PRESUPUESTO[b.estado]!.texto}</Estado></td><td class="numero fin">{dinero(b.total, moneda)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca || filtro !== 'todos'}<Vacio titulo="Ningún presupuesto coincide" />{:else}<Vacio titulo="Todavía no hay presupuestos" detalle="Se arman solos desde lo marcado en el odontograma." />{/if}
{/if}
