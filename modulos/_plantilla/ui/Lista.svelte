<script lang="ts">
  import { Aviso, Cabecera, Campo, Formulario, Paginador, Tabla, crearFormulario, crearLista, requerido, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Elemento } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()

  const lista = crearLista((c) => m.api.get<Pagina<Elemento>>('/', c))
  const f = crearFormulario({ nombre: '' }, { nombre: [requerido()] }, async (datos) => {
    await m.api.post('/', datos)
    f.reiniciar()
    await lista.recargar()
  })
</script>

<Cabecera titulo="Plantilla" />
{#if m.puede('plantilla.editar')}
  <Formulario {f} accion="Crear elemento">
    <Campo etiqueta="Nombre" bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" />
  </Formulario>
{/if}
{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla columnas={['Nombre']} acciones={false}>
    {#each lista.items as e (e.id)}<tr><td>{e.nombre}</td></tr>{/each}
  </Tabla>
  <Paginador {lista} />
{/if}
