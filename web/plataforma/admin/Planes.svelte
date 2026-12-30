<!-- Límites de cada plan y qué se ofrece al registrarse. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Menu, Opciones, Panel, Tabla, Ventana, comoError, notificar } from '@plataforma/ui'
  import { api } from '../api.ts'
  import { cantidad, medidas, type Limites, type Plan } from '../planes.ts'
  import CamposLimites, { aLimites, aTextos } from './CamposLimites.svelte'

  let planes = $state<Plan[]>([])
  let sistemas = $state<{ id: string; texto: string }[]>([])
  let elegidos = $state<string[]>([])
  let error = $state('')
  let abierto = $state<{ plan: Plan; nombre: string; detalle: string; dias: string; textos: Record<keyof Limites, string> } | null>(null)

  async function cargar() {
    try {
      const [p, e] = await Promise.all([
        api.get<{ sistemas: { id: string }[]; planes: Plan[] }>('/planes'),
        api.get<{ modulos: { id: string; nombre: string }[] }>('/admin/empresas'),
      ])
      planes = p.planes
      elegidos = p.sistemas.map((s) => s.id)
      sistemas = e.modulos.map((m) => ({ id: m.id, texto: m.nombre }))
    } catch (e) {
      error = comoError(e).message
    }
  }
  cargar()

  async function guardar() {
    const v = abierto!
    await api.put(`/admin/planes/${v.plan.id}`, { nombre: v.nombre, detalle: v.detalle, dias: v.dias ? Number(v.dias) : null, ...aLimites(v.textos) })
    await cargar()
    abierto = null
  }
  async function ofrecer() {
    error = ''
    try {
      await api.put('/admin/oferta', { modulos: elegidos })
      notificar(elegidos.length > 0 ? 'Guardado. El registro está abierto.' : 'Guardado. El registro está cerrado.')
    } catch (e) {
      error = comoError(e).message
    }
  }
</script>

<Cabecera titulo="Planes" />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if planes.length > 0}
  <Tabla columnas={['Plan', ...medidas.map((m) => ({ texto: m.id === 'espacio_mb' ? 'Archivos' : m.id === 'movimientos' ? 'Movimientos al mes' : m.id, numero: true })), 'Duración']}>
    {#each planes as p (p.id)}
      <tr>
        <td>{p.nombre}</td>
        {#each medidas as m (m.id)}
          <td class="numero" data-unidad={m.id === 'espacio_mb' ? undefined : m.id}>{p[m.id] === null ? 'Sin límite' : cantidad(m.id, p[m.id]!)}</td>
        {/each}
        <td>{p.dias ? `${p.dias} días` : 'No vence'}</td>
        <td><Menu etiqueta="Acciones del plan {p.nombre}" opciones={[{ texto: 'Modificar', alElegir: () =>
          (abierto = { plan: p, nombre: p.nombre, detalle: p.detalle, dias: p.dias ? String(p.dias) : '', textos: aTextos(p) }) }]} /></td>
      </tr>
    {/each}
  </Tabla>
  <div class="registro">
    <Panel titulo="Registro de empresas" detalle="Cualquiera puede registrar su empresa y empezar en la demo con los sistemas que marques. Sin ninguno, el registro queda cerrado.">
      <form onsubmit={(e) => { e.preventDefault(); ofrecer() }}>
        <Opciones titulo="Sistemas que se ofrecen" opciones={sistemas} bind:elegidas={elegidos} />
        <div><Boton tono="principal" type="submit">Guardar</Boton></div>
      </form>
    </Panel>
  </div>
{/if}

{#if abierto}
  <Ventana titulo="Modificar el plan {abierto.plan.nombre}" accion="Guardar" alGuardar={guardar} alCerrar={() => (abierto = null)}>
    {#snippet children(campos)}
      {#if abierto}
        <p>Los límites cambian al instante para las empresas que ya tienen este plan.</p>
        <Campo etiqueta="Nombre" bind:valor={abierto.nombre} error={campos.nombre} autocomplete="off" />
        <Campo etiqueta="Descripción" bind:valor={abierto.detalle} error={campos.detalle} autocomplete="off" />
        {#if abierto.plan.id === 'demo'}
          <Campo etiqueta="Duración en días" inputmode="numeric" bind:valor={abierto.dias} error={campos.dias} ayuda="Vale para las empresas que se registren desde ahora." autocomplete="off" />
        {/if}
        <CamposLimites bind:textos={abierto.textos} error={campos.limites} vacio="Vacío es sin límite." />
      {/if}
    {/snippet}
  </Ventana>
{/if}

<style>
  .registro { max-width: 40rem; margin-top: var(--e5); }
  form { display: grid; gap: var(--e4); }
  p { margin: 0; color: var(--texto-suave); }
</style>
