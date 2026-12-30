<script lang="ts">
  import { Avatar, Aviso, Buscador, Cabecera, Confirmar, Estado, Menu, Paginador, Tabla, crearLista, type Pagina } from '@plataforma/ui'
  import { api } from '../api.ts'

  interface Persona { id: string; nombre: string; correo: string; activo: boolean; super_admin: boolean; empresas: string[] }

  let q = $state('')
  const lista = crearLista((c) => api.get<Pagina<Persona>>('/admin/personas', c), { filtros: () => ({ q: q.trim() }) })
  let porCambiar = $state<Persona | null>(null)

  async function cambiar() {
    await api.put(`/admin/personas/${porCambiar!.id}`, { activo: !porCambiar!.activo })
    await lista.recargar()
    porCambiar = null
  }
</script>

<Cabecera titulo="Personas" />
<Buscador etiqueta="Buscar por nombre o correo" bind:valor={q} />
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Nombre', 'Correo', 'Empresas', 'Estado']}>
    {#each lista.items as p (p.id)}
      <tr>
        <td><span class="persona"><Avatar nombre={p.nombre} />{p.nombre}</span></td>
        <td>{p.correo}</td>
        <td>{p.super_admin ? 'Super admin' : ''}{p.super_admin && p.empresas.length ? ', ' : ''}{p.empresas.join(', ')}</td>
        <td class="fin"><Estado tipo={p.activo ? 'bien' : 'inactivo'}>{p.activo ? 'Encendida' : 'Apagada'}</Estado></td>
        <td>
          <Menu etiqueta="Acciones de {p.nombre}" opciones={[{ texto: p.activo ? 'Apagar cuenta' : 'Encender cuenta', peligro: p.activo, alElegir: () => (porCambiar = p) }]} />
        </td>
      </tr>
    {/each}
  </Tabla>
{:else if !lista.cargando && !lista.error}
  <Aviso>{q ? `Nadie coincide con «${q}».` : 'Todavía no hay personas.'}</Aviso>
{/if}
<Paginador {lista} />

{#if porCambiar}
  <Confirmar
    titulo={porCambiar.activo ? '¿Apagar esta cuenta?' : '¿Encender esta cuenta?'}
    detalle={porCambiar.activo
      ? `${porCambiar.nombre} saldrá de todas sus empresas al instante. Podrás encenderla de nuevo.`
      : `${porCambiar.nombre} podrá entrar otra vez a sus empresas.`}
    accion={porCambiar.activo ? 'Apagar' : 'Encender'}
    alConfirmar={cambiar}
    alCerrar={() => (porCambiar = null)}
  />
{/if}

<style>
  .persona { display: flex; align-items: center; gap: var(--e3); }
</style>
