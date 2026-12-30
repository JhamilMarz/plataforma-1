<!-- Crear una tarea o cambiar una pendiente. -->
<script lang="ts">
  import { Campo, Fecha, Seleccion, Ventana, crearFormulario, hoy, largo, requerido, sumarDias, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import { TIPOS_TAREA } from './formato.ts'
  import type { Tarea, Vinculo } from './tipos.gen.ts'

  let { m, tarea, vinculo = {}, fecha = hoy(), alGuardar, alCerrar }: { m: ContextoModulo; tarea?: Tarea; vinculo?: Partial<Vinculo>; fecha?: string; alGuardar: () => void; alCerrar: () => void } = $props()
  const base = usarBase(() => m)
  // svelte-ignore state_referenced_locally
  const t = tarea
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({ titulo: t?.titulo ?? '', tipo: t?.tipo ?? 'llamada', vence: t?.vence ?? fecha, hora: t?.hora ?? '', responsable: t?.responsable ?? m.usuario.id }, {
    titulo: [requerido(), largo(1, 200)], vence: [requerido('Elige una fecha.')],
  }, async (d) => {
    const lazo = { contacto_id: '', oportunidad_id: '', caso_id: '', ...vinculo }
    await (t ? m.api.put(`/tareas/${t.id}`, { ...d, vinculo: lazo }) : m.api.post('/tareas', { ...d, vinculo: lazo }))
    alGuardar()
  })
  const atajos = [{ texto: 'Hoy', dias: 0 }, { texto: 'Mañana', dias: 1 }, { texto: 'En 3 días', dias: 3 }, { texto: 'En una semana', dias: 7 }]
  const personas = $derived(t && !base.personas.some((p) => p.id === t.responsable) ? [...base.personas, { id: t.responsable, texto: t.responsable_nombre }] : base.personas)
</script>

<Ventana titulo={t ? 'Modificar tarea' : 'Nueva tarea'} accion="Guardar" {f} {alCerrar}>
  <Campo etiqueta="Qué hay que hacer" obligatorio bind:valor={f.valores.titulo} error={f.errores.titulo} autocomplete="off" />
  <Seleccion etiqueta="Tipo" obligatorio bind:valor={f.valores.tipo} opciones={TIPOS_TAREA} />
  <Fecha etiqueta="Para cuándo" obligatorio bind:valor={f.valores.vence} error={f.errores.vence} />
  <div>
    {#each atajos as a (a.dias)}
      {const d = $derived(sumarDias(hoy(), a.dias))}
      <button type="button" aria-pressed={f.valores.vence === d} onclick={() => (f.valores.vence = d)}>{a.texto}</button>
    {/each}
  </div>
  <Campo etiqueta="Hora" type="time" bind:valor={f.valores.hora} error={f.errores.hora} />
  {#if m.puede('crm.equipo')}
    <Seleccion etiqueta="Responsable" obligatorio bind:valor={f.valores.responsable} error={f.errores.responsable} opciones={personas} />
  {/if}
</Ventana>

<style>
  div { display: flex; flex-wrap: wrap; gap: var(--e2); }
  button { min-height: 2rem; padding: 0 var(--e3); border: 1px solid var(--borde); border-radius: 1rem; background: var(--tenue); cursor: pointer; }
  button[aria-pressed='true'] { border-color: var(--acento); color: var(--acento); font-weight: 600; }
</style>
