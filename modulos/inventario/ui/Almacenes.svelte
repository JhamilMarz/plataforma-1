<script lang="ts">
  import { Aviso, Cabecera, Campo, Estado, Tabla, Vacio, Menu, Ventana, comoError, crearFormulario, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import type { Almacen } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  let lista = $state.raw<Almacen[]>()
  let error = $state('')
  let editando = $state<{ id: string } | null>(null)
  // svelte-ignore state_referenced_locally
  m.api.get<Almacen[]>('/almacenes').then((r) => (lista = r), (e) => (error = comoError(e).message))
  const f = crearFormulario({ nombre: '', principal: false, activo: true }, { nombre: [requerido(), largo(1, 80)] }, async (d) => {
    lista = await (editando!.id ? m.api.put<Almacen[]>(`/almacenes/${editando!.id}`, d) : m.api.post<Almacen[]>('/almacenes', d))
    editando = null
  })
  function abrir(a?: Almacen) {
    f.reiniciar(a ? { nombre: a.nombre, principal: a.principal, activo: a.activo } : { nombre: '', principal: false, activo: true })
    editando = { id: a?.id ?? '' }
  }
  async function guardar(a: Almacen, cambios: Partial<Almacen>) {
    error = ''
    try {
      lista = await m.api.put<Almacen[]>(`/almacenes/${a.id}`, { nombre: a.nombre, principal: a.principal, activo: a.activo, ...cambios })
    } catch (e) {
      error = comoError(e).message
    }
  }
</script>

<Cabecera titulo="Almacenes" accion={{ texto: 'Nuevo almacén', onclick: () => abrir() }} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if lista && lista.length > 0}
  <Tabla columnas={['Nombre', 'Estado']}>
    {#each lista as a (a.id)}
      <tr>
        <td>{a.nombre}</td>
        <td><Estado tipo={a.activo ? 'bien' : 'inactivo'}>{a.principal ? 'Principal' : a.activo ? 'Activo' : 'Desactivado'}</Estado></td>
        <td><Menu etiqueta="Acciones de {a.nombre}" opciones={[
          { texto: 'Cambiar nombre', alElegir: () => abrir(a) },
          ...(a.activo && !a.principal ? [{ texto: 'Usar como principal', alElegir: () => guardar(a, { principal: true }) }, { texto: 'Desactivar', peligro: true, alElegir: () => guardar(a, { activo: false }) }] : []),
          ...(a.activo ? [] : [{ texto: 'Activar', alElegir: () => guardar(a, { activo: true }) }]),
        ]} /></td>
      </tr>
    {/each}
  </Tabla>
{:else if lista}
  <Vacio icono="empresa" titulo="Tienes un solo almacén" detalle="Se crea solo, con el nombre Principal, al cargar tu primer producto. Agrega otro si tienes más tiendas o depósitos." />
{/if}
{#if editando}
  <Ventana titulo={editando.id ? 'Cambiar nombre' : 'Nuevo almacén'} accion="Guardar" {f} alCerrar={() => (editando = null)}>
    <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" placeholder="Tienda Centro" />
  </Ventana>
{/if}
