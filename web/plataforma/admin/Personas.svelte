<script lang="ts">
  import { Aviso, Boton, Campo, Confirmar } from '@plataforma/ui'
  import Tabla from '../Tabla.svelte'
  import { api } from '../api.ts'
  import { crearLista } from './lista.svelte.ts'

  interface Persona { id: string; nombre: string; correo: string; activo: boolean; super_admin: boolean; empresas: string[] }

  const lista = crearLista<Persona>('/admin/personas')
  let q = $state('')
  let porCambiar = $state<Persona | null>(null)

  // Busca al dejar de escribir.
  $effect(() => {
    const consulta = { q: q.trim() }
    const espera = setTimeout(() => lista.cargar(consulta), q ? 250 : 0)
    return () => clearTimeout(espera)
  })

  async function cambiar() {
    await api.put(`/admin/personas/${porCambiar!.id}`, { activo: !porCambiar!.activo })
    await lista.cargar({ q: q.trim() })
    porCambiar = null
  }
</script>

<h1>Personas</h1>
<div class="busqueda"><Campo etiqueta="Buscar por nombre o correo" type="search" bind:valor={q} /></div>
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Nombre', 'Correo', 'Empresas', 'Estado']}>
    {#each lista.items as p (p.id)}
      <tr>
        <td>{p.nombre}</td>
        <td>{p.correo}</td>
        <td>{p.super_admin ? 'Super admin' : ''}{p.super_admin && p.empresas.length ? ', ' : ''}{p.empresas.join(', ')}</td>
        <td>{p.activo ? 'Encendida' : 'Apagada'}</td>
        <td><Boton aria-label="{p.activo ? 'Apagar' : 'Encender'} la cuenta de {p.nombre}" onclick={() => (porCambiar = p)}>{p.activo ? 'Apagar' : 'Encender'}</Boton></td>
      </tr>
    {/each}
  </Tabla>
{:else if !lista.cargando && !lista.error}
  <Aviso>{q ? `Nadie coincide con «${q}».` : 'Todavía no hay personas.'}</Aviso>
{/if}
{#if lista.siguiente}
  <p><Boton disabled={lista.cargando} onclick={() => lista.cargar({ q: q.trim() }, lista.siguiente)}>Ver más</Boton></p>
{/if}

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
  .busqueda { max-width: 24rem; margin-block: var(--e4); }
</style>
