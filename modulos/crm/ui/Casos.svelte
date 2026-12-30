<!-- Atención de clientes: la cola y lo que cada quien atiende. -->
<script lang="ts">
  import { Aviso, Buscador, Cabecera, Estado, Menu, Paginador, Pestanas, Tabla, comoError, crearLista, escribirFecha, hoy, notificar, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import Quien from './Quien.svelte'
  import VentanaCaso from './VentanaCaso.svelte'
  import { mirada } from './base.svelte.ts'
  import { ESTADOS_CASO, cercano, diaDe } from './formato.ts'
  import type { Caso } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let ver = $state('abiertos')
  let busca = $state('')
  let creando = $state(false)
  const lista = crearLista((c) => m.api.get<Pagina<Caso>>('/casos', c), {
    filtros: () => ({ q: busca.trim(), ver, responsable: mirada.quien }),
    contar: async (f) => (await m.api.get<{ total: number }>('/casos/total', f)).total,
  })
  async function mover(c: Caso, estado: string, bien: string) {
    try {
      await m.api.put(`/casos/${c.id}/estado`, { estado })
      notificar(bien)
    } catch (e) {
      notificar(comoError(e).message, { tipo: 'error' })
    }
    await lista.recargar()
  }
  const opciones = (c: Caso) => c.estado === 'resuelto'
    ? [{ texto: 'Reabrir', alElegir: () => mover(c, 'en_curso', 'Caso reabierto') }]
    : [
        ...(c.estado !== 'en_curso' || !c.responsable ? [{ texto: 'Atender', alElegir: () => mover(c, 'en_curso', 'El caso quedó a tu cargo') }] : []),
        { texto: 'Resolver', alElegir: () => mover(c, 'resuelto', 'Caso resuelto') },
      ]
</script>

<Cabecera titulo="Atención" accion={m.puede('crm.editar') ? { texto: 'Nuevo caso', onclick: () => (creando = true) } : undefined}><Quien {m} /></Cabecera>
<Buscador etiqueta="Buscar caso, número o cliente" bind:valor={busca} />
<Pestanas etiqueta="Qué casos ver" bind:valor={ver} opciones={[{ id: 'abiertos', texto: 'Abiertos' }, { id: 'cola', texto: 'En la cola' }, { id: 'resueltos', texto: 'Resueltos' }]} />

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={m.puede('crm.editar')} columnas={['Caso', 'Cliente', 'Estado', 'Prioridad', 'Responsable', 'Creado']}>
    {#each lista.items as c (c.id)}
      {const e = $derived(ESTADOS_CASO[c.estado]!)}
      <tr>
        <td><a href={m.enlace(`/casos/${c.id}`)}>#{c.numero} {c.asunto}</a></td>
        <td>{c.contacto}</td>
        <td><Estado tipo={e.tipo}>{e.texto}</Estado></td>
        <td>{#if c.prioridad === 'alta'}<strong>Alta</strong>{:else}{c.prioridad === 'baja' ? 'Baja' : 'Normal'}{/if}</td>
        <td>{c.responsable_nombre ?? 'En la cola'}</td>
        <td>{cercano(diaDe(c.creado_en), hoy()) || escribirFecha(diaDe(c.creado_en))}</td>
        {#if m.puede('crm.editar')}<td><Menu etiqueta="Acciones del caso {c.numero}" opciones={opciones(c)} /></td>{/if}
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  <Aviso>{busca ? `Ningún caso coincide con «${busca}».` : ver === 'cola' ? 'La cola está vacía.' : 'No hay casos aquí.'}</Aviso>
{/if}

{#if creando}<VentanaCaso {m} alGuardar={(id) => { creando = false; m.ir(`/casos/${id}`) }} alCerrar={() => (creando = false)} />{/if}

<style>strong { color: var(--peligro); font-weight: 600; }</style>
