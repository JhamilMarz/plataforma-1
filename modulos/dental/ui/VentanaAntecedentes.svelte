<script lang="ts">
  import { Area, Opciones, Ventana, crearFormulario, largo, notificar, type ContextoModulo } from '@plataforma/ui'
  import type { Antecedentes } from './tipos.gen.ts'
  let { m, paciente, inicial, condiciones, alGuardar, alCerrar }: { m: ContextoModulo; paciente: string; inicial: Antecedentes; condiciones: string[]; alGuardar: () => void; alCerrar: () => void } = $props()
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({ alergias: inicial.alergias, medicamentos: inicial.medicamentos, condiciones: [...inicial.condiciones], observaciones: inicial.observaciones }, {
    alergias: [largo(0, 500)], medicamentos: [largo(0, 500)], observaciones: [largo(0, 2000)],
  }, async (d) => {
    await m.api.put(`/pacientes/${paciente}/antecedentes`, { ...d, revisado: true })
    notificar('Antecedentes guardados')
    alGuardar()
  })
</script>

<Ventana titulo="Antecedentes médicos" accion="Guardar" lado {f} {alCerrar}>
  <Area etiqueta="Alergias" bind:valor={f.valores.alergias} error={f.errores.alergias} ayuda="Se muestran en rojo al atender." />
  <Area etiqueta="Medicamentos que toma" bind:valor={f.valores.medicamentos} error={f.errores.medicamentos} />
  <Opciones titulo="Condiciones" opciones={condiciones.map((c) => ({ id: c, texto: c }))} bind:elegidas={f.valores.condiciones} error={f.errores.condiciones} />
  <Area etiqueta="Observaciones" bind:valor={f.valores.observaciones} error={f.errores.observaciones} ayuda="Cirugías, antecedentes familiares u otros datos." />
</Ventana>
