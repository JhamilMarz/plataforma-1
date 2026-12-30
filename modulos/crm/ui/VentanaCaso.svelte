<!-- Registrar un caso o cambiar sus datos. -->
<script lang="ts">
  import { Area, Campo, Seleccion, Ventana, crearFormulario, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import ElegirCliente, { clienteVacio, leerCliente, reglasCliente } from './ElegirCliente.svelte'
  import { usarBase } from './base.svelte.ts'
  import { PRIORIDADES } from './formato.ts'
  import type { Caso } from './tipos.gen.ts'

  let { m, caso, cliente, alGuardar, alCerrar }: { m: ContextoModulo; caso?: Caso; cliente?: { id: string; nombre: string }; alGuardar: (id: string) => void; alCerrar: () => void } = $props()
  const base = usarBase(() => m)
  // svelte-ignore state_referenced_locally
  const c = caso
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({
    ...clienteVacio(cliente?.id), asunto: c?.asunto ?? '', descripcion: c?.descripcion ?? '', prioridad: c?.prioridad ?? 'normal', responsable: c?.responsable ?? '',
  }, { asunto: [requerido(), largo(1, 160)], descripcion: [largo(0, 4000)], ...(c ? {} : reglasCliente) }, async (d) => {
    const datos = { asunto: d.asunto, descripcion: d.descripcion, prioridad: d.prioridad, responsable: d.responsable, cliente: leerCliente(d) }
    if (c) await m.api.put(`/casos/${c.id}`, datos)
    alGuardar(c ? c.id : (await m.api.post<{ id: string }>('/casos', datos)).id)
  })
  const personas = $derived.by(() => {
    const todas = m.puede('crm.equipo') ? base.personas : base.personas.filter((p) => p.id === m.usuario.id)
    return c?.responsable && !todas.some((p) => p.id === c.responsable) ? [...todas, { id: c.responsable, texto: c.responsable_nombre ?? '' }] : todas
  })
</script>

<Ventana titulo={c ? 'Modificar caso' : 'Nuevo caso'} accion="Guardar" lado {f} {alCerrar}>
  {#if !c}<ElegirCliente {m} {f} texto={cliente?.nombre} />{/if}
  <Campo etiqueta="Qué necesita" obligatorio bind:valor={f.valores.asunto} error={f.errores.asunto} autocomplete="off" />
  <Area etiqueta="Detalle" bind:valor={f.valores.descripcion} error={f.errores.descripcion} />
  <Seleccion etiqueta="Prioridad" obligatorio bind:valor={f.valores.prioridad} opciones={PRIORIDADES} />
  <Seleccion etiqueta="Responsable" bind:valor={f.valores.responsable} error={f.errores.responsable} vacio="Sin asignar, queda en la cola" opciones={personas} />
</Ventana>
