<script lang="ts">
  import { Aviso, Boton, Buscador, Cabecera, Paginador, Tabla, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import VentanaContacto from './VentanaContacto.svelte'
  import type { Contacto } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let busca = $state('')
  let creando = $state(false)
  const lista = crearLista((c) => m.api.get<Pagina<Contacto>>('/contactos', c), {
    filtros: () => ({ q: busca.trim() }),
    contar: async (f) => (await m.api.get<{ total: number }>('/contactos/total', f)).total,
  })
</script>

<Cabecera titulo="Clientes" accion={m.puede('crm.editar') ? { texto: 'Nuevo cliente', onclick: () => (creando = true) } : undefined}>
  {#if m.puede('crm.editar')}<Boton href={m.enlace('/clientes/importar')}>Importar</Boton>{/if}
</Cabecera>
<Buscador etiqueta="Buscar nombre, empresa, teléfono o correo" bind:valor={busca} />

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} columnas={['Nombre', 'Teléfono', 'Empresa', 'Correo']}>
    {#each lista.items as c (c.id)}
      <tr>
        <td><a href={m.enlace(`/clientes/${c.id}`)}>{c.nombre}</a></td>
        <td>{c.telefono}</td>
        <td>{c.empresa}</td>
        <td>{c.correo}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  <Aviso>{busca ? `Ningún cliente coincide con «${busca}».` : 'Todavía no hay clientes.'}</Aviso>
{/if}

{#if creando}<VentanaContacto {m} alGuardar={(id) => { creando = false; m.ir(`/clientes/${id}`) }} alCerrar={() => (creando = false)} />{/if}
