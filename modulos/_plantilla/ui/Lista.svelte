<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, ErrorApi, Tabla, comoError, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Elemento } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()

  let elementos = $state<Elemento[]>([])
  let siguiente = $state<string | null>(null)
  let nombre = $state('')
  let guardando = $state(false)
  let error = $state<ErrorApi>()

  async function cargar(despues: string | null = null) {
    try {
      const p = await m.api.get<Pagina<Elemento>>('/', { despues })
      elementos = [...elementos, ...p.items]
      siguiente = p.siguiente
    } catch (e) {
      error = comoError(e)
    }
  }
  cargar()

  async function crear(e: SubmitEvent) {
    e.preventDefault()
    guardando = true
    error = undefined
    try {
      elementos = [await m.api.post<Elemento>('/', { nombre }), ...elementos]
      nombre = ''
    } catch (e) {
      error = comoError(e)
    } finally {
      guardando = false
    }
  }
</script>

<Cabecera titulo="Plantilla" />
{#if error}<Aviso tipo="error">{error.message}</Aviso>{/if}
{#if m.puede('plantilla.editar')}
  <form onsubmit={crear} novalidate>
    <Campo etiqueta="Nombre" bind:valor={nombre} error={error?.campos.nombre} autocomplete="off" />
    <Boton tono="principal" type="submit" disabled={guardando}>Crear elemento</Boton>
  </form>
{/if}
{#if elementos.length > 0}
  <Tabla columnas={['Nombre']} acciones={false}>
    {#each elementos as e (e.id)}<tr><td>{e.nombre}</td></tr>{/each}
  </Tabla>
{/if}
{#if siguiente}<p><Boton onclick={() => cargar(siguiente)}>Ver más</Boton></p>{/if}

<style>
  form { display: grid; gap: var(--e3); justify-items: start; max-width: 28rem; margin-bottom: var(--e5); }
</style>
