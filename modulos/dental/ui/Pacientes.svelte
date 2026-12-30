<script lang="ts">
  import { Aviso, Buscador, Cabecera, Menu, Paginador, Pestanas, Tabla, Vacio, comoError, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import Saldo from './Saldo.svelte'
  import { pedirBase } from './comun.ts'
  import type { Paciente } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let busca = $state('')
  let filtro = $state('todos')
  let moneda = $state('')
  let error = $state('')
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (moneda = b.ajustes.moneda), (e) => (error = comoError(e).message))
  const lista = crearLista((c) => m.api.get<Pagina<Paciente>>('/pacientes', c), {
    filtros: () => ({ q: busca.trim(), filtro: filtro === 'todos' ? '' : filtro }),
    contar: async (f) => (await m.api.get<{ total: number }>('/pacientes/total', f)).total,
  })
  const acciones = $derived(m.puede('dental.atender') || m.puede('dental.agendar') || m.puede('dental.presupuestar'))
</script>

<Cabecera titulo="Pacientes" accion={m.puede('dental.agendar') ? { texto: 'Nuevo paciente', href: m.enlace('/pacientes/nuevo') } : undefined} />
<Buscador etiqueta="Buscar por nombre, documento o teléfono" bind:valor={busca} />
<Pestanas etiqueta="Mostrar" bind:valor={filtro} opciones={[{ id: 'todos', texto: 'Todos' }, { id: 'deben', texto: 'Con deuda' }, { id: 'control', texto: 'Por controlar' }, { id: 'archivados', texto: 'Archivados' }]} />

{#if error || lista.error}<Aviso tipo="error">{error || lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Nombre', 'Documento', 'Teléfono', 'Edad', 'Próximo control', { texto: 'Cuenta', numero: true }]} {acciones}>
    {#each lista.items as p (p.id)}
      <tr>
        <td><a href={m.enlace(`/pacientes/${p.id}`)}>{p.nombre}</a></td>
        <td>{p.documento}</td>
        <td>{p.telefono}</td>
        <td>{p.edad == null ? '' : `${p.edad} años`}</td>
        <td>{escribirFecha(p.proximo_control)}</td>
        <td class="numero"><Saldo saldo={p.saldo} {moneda} /></td>
        {#if acciones}<td><Menu etiqueta="Acciones de {p.nombre}" opciones={[
          ...(m.puede('dental.atender') ? [{ texto: 'Atender', href: m.enlace(`/pacientes/${p.id}/atender`) }] : []),
          ...(m.puede('dental.presupuestar') ? [{ texto: 'Nuevo presupuesto', href: m.enlace(`/pacientes/${p.id}/presupuesto`) }] : []),
          ...(m.puede('dental.agendar') ? [{ texto: 'Modificar datos', href: m.enlace(`/pacientes/${p.id}/editar`) }] : []),
        ]} /></td>{/if}
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca || filtro !== 'todos'}<Vacio titulo="Ningún paciente coincide" />{:else}<Vacio titulo="Todavía no hay pacientes" detalle="También se registran solos al crear una cita." icono="personas" />{/if}
{/if}
