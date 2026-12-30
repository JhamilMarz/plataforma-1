<!-- Lo que la empresa gestiona de sí misma: plan, consumo, datos y sistemas. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Confirmar, Estado, Opciones, Panel, Seleccion, comoError, notificar, type Api, type ErrorApi } from '@plataforma/ui'
  import Consumo from './Consumo.svelte'
  import { AVISO, describir, escribirDia, mayor, type Medida, type Plan } from './planes.ts'
  import { opcionesMoneda, opcionesZona } from './regiones.ts'

  interface Datos {
    nombre: string; moneda: string; zona: string
    plan: string; plan_pedido: string | null; vence: string | null; vencida: boolean
    uso: Medida[]
    sistemas: { id: string; nombre: string; activo: boolean; ofrecido: boolean }[]
    planes: Plan[]
  }
  let { api }: { api: Api } = $props()

  let datos = $state<Datos>()
  let error = $state<ErrorApi>()
  let ocupado = $state(false)
  let elegidos = $state<string[]>([])
  let porPedir = $state<Plan | null>(null)

  const plan = $derived(datos?.planes.find((p) => p.id === datos!.plan))
  const pedido = $derived(datos?.planes.find((p) => p.id === datos!.plan_pedido))
  const otros = $derived(datos?.planes.filter((p) => p.id !== datos!.plan && p.dias === null) ?? [])
  const pct = $derived(datos ? mayor(datos.uso) : 0)
  const ofrecidos = $derived(datos?.sistemas.filter((s) => s.ofrecido) ?? [])
  const fijos = $derived(datos?.sistemas.filter((s) => !s.ofrecido) ?? [])

  async function cargar() {
    try {
      datos = await api.get<Datos>('')
      elegidos = ofrecidos.filter((s) => s.activo).map((s) => s.id)
    } catch (e) {
      error = comoError(e)
    }
  }
  cargar()

  async function guardar(accion: () => Promise<unknown>) {
    ocupado = true
    error = undefined
    try {
      await accion()
      location.reload() // el menú y el nombre de arriba cambian
    } catch (e) {
      error = comoError(e)
      ocupado = false
    }
  }
  async function pedir() {
    await api.post('/plan', { plan: porPedir!.id })
    await cargar()
    notificar(`Pediste el plan ${porPedir!.nombre}.`)
    porPedir = null
  }
</script>

<Cabecera titulo="Empresa" />
{#if error}<div class="aviso"><Aviso tipo="error">{error.message}</Aviso></div>{/if}
{#if datos && plan}
  <div class="paneles">
    <Panel titulo="Plan {plan.nombre}" detalle={plan.detalle}>
      <div class="cuerpo">
        {#if datos.vencida}
          <Aviso tipo="error">Tu plan terminó el {escribirDia(datos.vence!)}. Puedes ver tus datos, pero no cambiarlos. Pide un plan para continuar: no se borró nada.</Aviso>
        {:else if pct >= 100}
          <Aviso>Llegaste a un límite de tu plan. Puedes ver, corregir y borrar. Para agregar más, pide un plan mayor.</Aviso>
        {:else if pct >= AVISO}
          <Aviso>Vas por el {pct} % de tu plan. Conviene pedir uno mayor antes de llegar al límite.</Aviso>
        {:else if datos.vence}
          <p><Estado tipo="bien">Activo</Estado> hasta el {escribirDia(datos.vence)}.</p>
        {/if}
        <Consumo uso={datos.uso} />
        <p class="nota">Un registro es cada cosa que guardas, como un cliente o una línea de una venta. Un movimiento es cada vez que alguien guarda un cambio.</p>
      </div>
    </Panel>

    {#if otros.length > 0}
      <Panel titulo="Otros planes">
        <div class="cuerpo">
          {#if pedido}<Aviso>Pediste el plan {pedido.nombre}. Lo verás aquí cuando esté activo.</Aviso>{/if}
          <ul class="planes">
            {#each otros as p (p.id)}
              <li>
                <h3>{p.nombre}</h3>
                <p>{p.detalle}</p>
                <ul>{#each p.id === 'medida' ? ['Límites a tu medida'] : describir(p) as d (d)}<li>{d}</li>{/each}</ul>
                <Boton disabled={p.id === datos.plan_pedido} onclick={() => (porPedir = p)}>{p.id === datos.plan_pedido ? 'Pedido' : 'Pedir este plan'}</Boton>
              </li>
            {/each}
          </ul>
        </div>
      </Panel>
    {/if}

    <Panel titulo="Datos de la empresa">
      <form class="cuerpo" novalidate onsubmit={(e) => { e.preventDefault(); guardar(() => api.put('', { nombre: datos!.nombre, moneda: datos!.moneda, zona: datos!.zona })) }}>
        <Campo etiqueta="Nombre" bind:valor={datos.nombre} error={error?.campos.nombre} autocomplete="organization" />
        <Seleccion etiqueta="Moneda" bind:valor={datos.moneda} opciones={opcionesMoneda(datos.moneda)} error={error?.campos.moneda} obligatorio />
        <Seleccion etiqueta="Zona horaria" bind:valor={datos.zona} opciones={opcionesZona(datos.zona)} error={error?.campos.zona} obligatorio />
        <div><Boton tono="principal" type="submit" disabled={ocupado}>Guardar</Boton></div>
      </form>
    </Panel>

    <Panel titulo="Sistemas">
      <form class="cuerpo" onsubmit={(e) => { e.preventDefault(); guardar(() => api.put('/sistemas', { modulos: elegidos })) }}>
        {#if fijos.length > 0}<p>Encendido por la plataforma: {fijos.map((s) => s.nombre).join(', ')}.</p>{/if}
        {#if ofrecidos.length > 0}
          <Opciones titulo="Elige cuáles usa tu empresa" opciones={ofrecidos.map((s) => ({ id: s.id, texto: s.nombre }))} bind:elegidas={elegidos} error={error?.campos.modulos} />
          <p class="nota">Al apagar uno, sus datos se conservan y siguen contando en tu plan.</p>
          <div><Boton tono="principal" type="submit" disabled={ocupado}>Guardar</Boton></div>
        {/if}
      </form>
    </Panel>
  </div>
{/if}

{#if porPedir}
  <Confirmar titulo="¿Pedir el plan {porPedir.nombre}?" detalle="Nos llega tu pedido y te contactamos para activarlo. Todavía no se cobra nada." accion="Pedir plan" tono="principal"
    alConfirmar={pedir} alCerrar={() => (porPedir = null)} />
{/if}

<style>
  .aviso { margin-bottom: var(--e4); }
  .paneles { display: grid; gap: var(--e4); max-width: 60rem; }
  .cuerpo { display: grid; gap: var(--e4); }
  form.cuerpo { max-width: 28rem; }
  p { margin: 0; }
  .nota, .planes p { color: var(--texto-suave); font-size: 0.875rem; }
  ul { margin: 0; padding: 0; list-style: none; }
  .planes { display: grid; grid-template-columns: repeat(auto-fit, minmax(13rem, 1fr)); gap: var(--e3); }
  .planes > li { display: flex; flex-direction: column; align-items: start; gap: var(--e3); padding: var(--e4); border: 1px solid var(--borde); border-radius: var(--radio); }
  .planes ul { display: grid; gap: var(--e1); margin-bottom: auto; }
  h3 { margin: 0; font-size: 1rem; }
</style>
