<!-- Dar una venta por ganada o perdida. -->
<script lang="ts">
  import { Fecha, Seleccion, Ventana, crearFormulario, hoy, notificar, requerido, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import type { Oportunidad } from './tipos.gen.ts'

  let { m, venta, estado, alGuardar, alCerrar }: { m: ContextoModulo; venta: Pick<Oportunidad, 'id' | 'titulo'>; estado: 'ganada' | 'perdida'; alGuardar: () => void; alCerrar: () => void } = $props()
  const base = usarBase(() => m)
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({ motivo: '', fecha: hoy() }, { motivo: estado === 'perdida' ? [requerido('Elige el motivo.')] : [], fecha: [requerido()] }, async (d) => {
    await m.api.post(`/oportunidades/${venta.id}/cierre`, { ...d, estado })
    notificar(estado === 'ganada' ? '¡Venta ganada!' : 'Venta marcada como perdida')
    alGuardar()
  })
</script>

<Ventana titulo={estado === 'ganada' ? 'Venta ganada' : 'Venta perdida'} accion="Guardar" {f} {alCerrar}>
  <p>{venta.titulo}</p>
  {#if estado === 'perdida'}
    <Seleccion etiqueta="Por qué se perdió" obligatorio bind:valor={f.valores.motivo} error={f.errores.motivo} opciones={base.motivos.map((x) => ({ id: x, texto: x }))} />
  {/if}
  <Fecha etiqueta="Fecha" obligatorio max={hoy()} bind:valor={f.valores.fecha} error={f.errores.fecha} />
</Ventana>

<style>p { margin: 0; color: var(--texto-suave); }</style>
