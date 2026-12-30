<!-- Crea o cambia una cita. El paciente nuevo se registra aquí mismo, con su
     nombre y teléfono. -->
<script lang="ts">
  import { Campo, Fecha, Seleccion, SeleccionBuscable, Ventana, crearFormulario, largo, notificar, requerido, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { type Base } from './base.ts'
  import Turnos from './Turnos.svelte'
  import { deHora, hora } from './comun.ts'
  import type { Cita, Paciente } from './tipos.gen.ts'
  let { m, base, inicial, alGuardar, alCerrar }: { m: ContextoModulo; base: Base; inicial: Partial<Cita>; alGuardar: (c: Cita) => void; alCerrar: () => void } = $props()

  const DURACIONES = [10, 15, 20, 30, 45, 60, 75, 90, 120, 150, 180, 240, 300, 360, 480]
  // svelte-ignore state_referenced_locally
  const [i, b] = [inicial, base]
  let nuevo = $state(false)
  const f = crearFormulario({
    paciente_id: i.paciente_id ?? '', nombre: '', telefono: '', especialista_id: i.especialista_id ?? b.especialistas.find((p) => p.activo)?.id ?? '',
    fecha: i.fecha ?? b.hoy, inicio: hora(i.inicio ?? b.ajustes.abre), minutos: String(i.minutos ?? 30), motivo: i.motivo ?? '',
  }, {
    paciente_id: [(v) => (v || nuevo ? '' : 'Elige un paciente.')], nombre: [(v) => (!nuevo || String(v).trim() ? '' : 'Escribe el nombre.')],
    especialista_id: [requerido('Elige quién atiende.')], fecha: [requerido('Elige una fecha.')], inicio: [requerido()], motivo: [largo(0, 200)],
  }, async (v) => {
    if (nuevo) {
      const p = await m.api.post<Paciente>('/pacientes', { nombre: v.nombre, telefono: v.telefono, documento: '', nacimiento: '', sexo: '', correo: '', direccion: '', responsable: '', notas: '', proximo_control: '', activo: true })
      // Si la cita falla, al reintentar no se registra otra vez.
      f.valores.paciente_id = v.paciente_id = p.id
      elegido = p.nombre
      nuevo = false
    }
    const datos = { paciente_id: v.paciente_id, especialista_id: v.especialista_id, fecha: v.fecha, inicio: deHora(v.inicio), minutos: Number(v.minutos), motivo: v.motivo }
    const c = await (i.id ? m.api.put<Cita>(`/citas/${i.id}`, datos) : m.api.post<Cita>('/citas', datos))
    notificar(i.id ? 'Cita guardada' : 'Cita creada')
    alGuardar(c)
  })
  let elegido = $state(i.paciente ?? '')

  const buscar = async (q: string) => (await m.api.get<Pagina<Paciente>>('/pacientes', { q, limite: 20 })).items.map((p) => ({ id: p.id, texto: p.nombre, detalle: p.documento || p.telefono }))
  const opciones = $derived([...new Set([...DURACIONES, Number(f.valores.minutos)])].sort((a, b) => a - b).map((n) => ({ id: String(n), texto: n < 60 ? `${n} min` : `${Math.floor(n / 60)} h${n % 60 ? ` ${n % 60} min` : ''}` })))
  /** Al elegir un tratamiento conocido, propone su duración. */
  function alCambiarMotivo() {
    const t = base.tratamientos.find((x) => x.nombre === f.valores.motivo)
    if (t) f.valores.minutos = String(t.minutos)
  }
</script>

<Ventana titulo={i.id ? 'Cambiar cita' : 'Nueva cita'} accion={i.id ? 'Guardar' : 'Crear cita'} {f} {alCerrar}>
  {#if nuevo}
    <Campo etiqueta="Nombre del paciente nuevo" obligatorio autocomplete="off" bind:valor={f.valores.nombre} error={f.errores.nombre} />
    <Campo etiqueta="Teléfono" type="tel" autocomplete="off" bind:valor={f.valores.telefono} error={f.errores.telefono} />
  {:else}
    <SeleccionBuscable etiqueta="Paciente" obligatorio {buscar} texto={elegido} bind:valor={f.valores.paciente_id} error={f.errores.paciente_id} />
  {/if}
  {#if !i.paciente_id}<button type="button" onclick={() => { nuevo = !nuevo; f.valores.paciente_id = '' }}>{nuevo ? 'Buscar uno registrado' : 'Es un paciente nuevo'}</button>{/if}
  <Campo etiqueta="Motivo" list="motivos" autocomplete="off" bind:valor={f.valores.motivo} error={f.errores.motivo} onchange={alCambiarMotivo} />
  <datalist id="motivos">{#each base.tratamientos.filter((t) => t.activo) as t (t.id)}<option value={t.nombre}></option>{/each}</datalist>
  <Seleccion etiqueta="Atiende" obligatorio opciones={base.especialistas.filter((p) => p.activo || p.id === i.especialista_id).map((p) => ({ id: p.id, texto: p.nombre }))} bind:valor={f.valores.especialista_id} error={f.errores.especialista_id} />
  <div>
    <Fecha etiqueta="Fecha" obligatorio bind:valor={f.valores.fecha} error={f.errores.fecha} />
    <Campo etiqueta="Hora" obligatorio type="time" step="300" bind:valor={f.valores.inicio} error={f.errores.inicio} />
    <Seleccion etiqueta="Duración" {opciones} bind:valor={f.valores.minutos} error={f.errores.minutos} />
  </div>
  <Turnos {m} {base} especialista={f.valores.especialista_id} fecha={f.valores.fecha} minutos={Number(f.valores.minutos)} cita={i.id} proponer={i.inicio === undefined} bind:valor={f.valores.inicio} />
</Ventana>

<style>
  div { display: grid; grid-template-columns: 1.2fr 1fr 1fr; gap: var(--e3); align-items: start; }
  button { justify-self: start; min-height: 1.75rem; padding: 0; border: 0; background: none; color: var(--acento); cursor: pointer; }
  @media (max-width: 599px) { div { grid-template-columns: 1fr 1fr; } div > :global(:first-child) { grid-column: span 2; } }
</style>
