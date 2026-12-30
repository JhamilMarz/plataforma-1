<script lang="ts">
  import { Aviso, Buscador, Cabecera, Estado, Paginador, Pestanas, Tabla, Vacio, comoError, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import { dinero, estadoDe, whatsapp } from './comun.ts'
  import type { Presupuesto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let busca = $state('')
  let filtro = $state('todos')
  let base = $state.raw<Base>()
  const moneda = $derived(base?.moneda ?? '')
  let error = $state('')
  // svelte-ignore state_referenced_locally
  pedirBase(m).then((b) => (base = b), (e) => (error = comoError(e).message))
  const lista = crearLista((c) => m.api.get<Pagina<Presupuesto>>('/presupuestos', c), {
    filtros: () => ({ q: busca.trim(), estado: filtro === 'todos' ? '' : filtro }),
    contar: async (f) => (await m.api.get<{ total: number }>('/presupuestos/total', f)).total,
  })
  // El seguimiento: quien no respondió recibe un recordatorio, y quien dijo que no, una pregunta.
  const recordar = (b: Presupuesto) => (!base || !['borrador', 'rechazado'].includes(b.estado) ? '' : whatsapp(b.telefono, base.ajustes, `Hola, ${b.paciente}. Te escribimos de ${m.empresa.nombre} por tu presupuesto n.º ${b.numero}, de ${dinero(b.total, moneda)}. ${b.vencido ? 'Ya venció, pero podemos actualizarlo. ' : ''}¿Tienes alguna duda, o prefieres pagarlo en partes?`))
</script>

<Cabecera titulo="Presupuestos" accion={m.puede('dental.presupuestar') ? { texto: 'Nuevo presupuesto', href: m.enlace('/presupuestos/nuevo') } : undefined} />
<Buscador etiqueta="Buscar por paciente o número" bind:valor={busca} />
<Pestanas etiqueta="Estado" bind:valor={filtro} opciones={[{ id: 'todos', texto: 'Todos' }, { id: 'borrador', texto: 'Por responder' }, { id: 'vencido', texto: 'Vencidos' }, { id: 'aprobado', texto: 'Aprobados' }, { id: 'rechazado', texto: 'Rechazados' }, { id: 'cerrado', texto: 'Cerrados' }]} />

{#if error || lista.error}<Aviso tipo="error">{error || lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Paciente', 'Número', 'Fecha', 'Estado', 'Seguimiento', { texto: 'Total', numero: true }]}>
    {#each lista.items as b (b.id)}
      <tr>
        <td><a href={m.enlace(`/presupuestos/${b.id}`)}>{b.paciente}</a></td><td>N.º {b.numero}</td><td>{escribirFecha(b.fecha)}</td>
        <td><Estado tipo={estadoDe(b).tipo}>{estadoDe(b).texto}</Estado></td>
        <td>{#if recordar(b)}<a href={recordar(b)} target="_blank" rel="noopener" aria-label="Escribir a {b.paciente} por WhatsApp">WhatsApp</a>{/if}{#if b.motivo_rechazo}{' '}{b.motivo_rechazo}{:else if b.vencido || b.estado === 'borrador'}{' '}{b.vence ? `${b.vencido ? 'Venció' : 'Vence'} el ${escribirFecha(b.vence)}` : ''}{:else if b.estado === 'aprobado' || b.estado === 'cerrado'}{b.hechas} de {b.lineas} hechos{/if}</td><td class="numero fin">{dinero(b.total, moneda)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca || filtro !== 'todos'}<Vacio titulo="Ningún presupuesto coincide" />{:else}<Vacio titulo="Todavía no hay presupuestos" detalle="Se arman solos desde lo marcado en el odontograma." />{/if}
{/if}
