<script lang="ts">
  import { Aviso, Buscador, Cabecera, Paginador, Pestanas, Tabla, Vacio, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import EditarContacto from './EditarContacto.svelte'
  import { dinero } from './numeros.ts'
  import { TIPOS, type Tipo } from './textos.ts'
  import type { Contacto } from './tipos.gen.ts'
  let { m, tipo }: { m: ContextoModulo; tipo: Tipo } = $props()
  const t = $derived(TIPOS[tipo])
  const varios = $derived(tipo === 'venta' ? 'Clientes' : 'Proveedores')
  let busca = $state('')
  let vista = $state('')
  let creando = $state(false)
  const lista = crearLista((c) => m.api.get<Pagina<Contacto>>(t.contactos, c), {
    filtros: () => ({ q: busca.trim(), vista }),
    contar: async (f) => (await m.api.get<{ total: number }>(`${t.contactos}/total`, f)).total,
  })
</script>

<Cabecera titulo={varios} accion={{ texto: `${t.contacto} nuevo`, onclick: () => (creando = true) }} />
<Buscador etiqueta="Buscar por nombre, documento o teléfono" bind:valor={busca} />
<Pestanas etiqueta="Quiénes" bind:valor={vista} opciones={[{ id: '', texto: 'Todos' }, { id: 'deben', texto: t.deben }]} />
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Nombre', 'Teléfono', 'Documento', { texto: t.debe, numero: true }]}>
    {#each lista.items as c (c.id)}
      <tr><td><a href={m.enlace(`${t.contactos}/${c.id}`)}>{c.nombre}</a></td><td>{c.telefono}</td><td>{c.documento}</td><td class="numero fin">{Number(c.saldo) ? dinero(m.empresa, c.saldo) : ''}</td></tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  {#if busca}<Aviso>Nadie coincide con «{busca}».</Aviso>
  {:else if vista}<Aviso>{tipo === 'venta' ? 'Nadie te debe.' : 'No le debes a nadie.'}</Aviso>
  {:else}<Vacio icono="personas" titulo="Todavía no hay {varios.toLowerCase()}" detalle="También puedes crearlos al registrar una {t.una}." />{/if}
{/if}
{#if creando}<EditarContacto {m} {tipo} alCerrar={() => (creando = false)} alGuardar={(c) => m.ir(`${t.contactos}/${c.id}`)} />{/if}
