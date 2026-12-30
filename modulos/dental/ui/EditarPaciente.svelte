<!-- Registra un paciente o cambia sus datos. Solo el nombre es obligatorio. -->
<script lang="ts">
  import { Area, Aviso, Cabecera, Campo, Fecha, Formulario, Opciones, Seleccion, comoError, correo, crearFormulario, entreFechas, hoy, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import type { Paciente } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id)

  let listo = $state(false)
  let error = $state('')
  const vacio = { nombre: '', documento: '', telefono: '', nacimiento: '', sexo: '', correo: '', direccion: '', responsable: '', notas: '', proximo_control: '', archivado: [] as string[] }
  const f = crearFormulario(vacio, {
    nombre: [requerido(), largo(1, 150)], documento: [largo(0, 40)], telefono: [largo(0, 40)], correo: [correo()], nacimiento: [entreFechas('1900-01-01', hoy(), 'Elige una fecha pasada.')],
    direccion: [largo(0, 200)], responsable: [largo(0, 200)], notas: [largo(0, 1000)],
  }, async ({ archivado, ...datos }) => {
    const cuerpo = { ...datos, activo: archivado.length === 0 }
    const p = await (id ? m.api.put<Paciente>(`/pacientes/${id}`, cuerpo) : m.api.post<Paciente>('/pacientes', cuerpo))
    m.ir(`/pacientes/${p.id}`)
  })
  $effect(() => {
    if (!id) return void (listo = true)
    m.api.get<Paciente>(`/pacientes/${id}`).then((p) => {
      f.valores = { ...(Object.fromEntries(Object.keys(vacio).map((k) => [k, p[k as keyof Paciente]])) as unknown as typeof vacio), archivado: p.activo ? [] : ['si'] }
      listo = true
    }, (e) => (error = comoError(e).message))
  })
</script>

<Cabecera titulo={id ? 'Modificar paciente' : 'Nuevo paciente'} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if listo}
  <Formulario {f} cancelar={m.enlace(id ? `/pacientes/${id}` : '/pacientes')}>
    <Campo etiqueta="Nombre completo" obligatorio autocomplete="off" bind:valor={f.valores.nombre} error={f.errores.nombre} />
    <Campo etiqueta="Teléfono" type="tel" autocomplete="off" bind:valor={f.valores.telefono} error={f.errores.telefono} ayuda="Sirve para avisar por WhatsApp. De otro país, con + y su código." />
    <Campo etiqueta="Documento" autocomplete="off" bind:valor={f.valores.documento} error={f.errores.documento} />
    <Fecha etiqueta="Fecha de nacimiento" max={hoy()} bind:valor={f.valores.nacimiento} error={f.errores.nacimiento} />
    <Seleccion etiqueta="Sexo" vacio="Sin indicar" opciones={[{ id: 'F', texto: 'Femenino' }, { id: 'M', texto: 'Masculino' }]} bind:valor={f.valores.sexo} error={f.errores.sexo} />
    <Campo etiqueta="Correo" type="email" autocomplete="off" bind:valor={f.valores.correo} error={f.errores.correo} />
    <Campo etiqueta="Dirección" autocomplete="off" bind:valor={f.valores.direccion} error={f.errores.direccion} />
    <Campo etiqueta="Responsable o contacto de emergencia" autocomplete="off" bind:valor={f.valores.responsable} error={f.errores.responsable} ayuda="Nombre y teléfono. En menores de edad, su madre, padre o tutor." />
    <Area etiqueta="Notas de recepción" bind:valor={f.valores.notas} error={f.errores.notas} ayuda="Las ve todo el equipo. Lo médico va en Antecedentes." />
    {#if id}<Opciones titulo="Archivo" opciones={[{ id: 'si', texto: 'Archivar: ya no se atiende aquí. Su historia se conserva.' }]} bind:elegidas={f.valores.archivado} />{/if}
  </Formulario>
{/if}
