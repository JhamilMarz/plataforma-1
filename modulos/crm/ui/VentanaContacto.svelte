<!-- Crear un cliente o cambiar sus datos. -->
<script lang="ts">
  import { Area, Campo, Seleccion, Ventana, correo, crearFormulario, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import type { Contacto } from './tipos.gen.ts'

  let { m, contacto, alGuardar, alCerrar }: { m: ContextoModulo; contacto?: Contacto; alGuardar: (id: string) => void; alCerrar: () => void } = $props()
  const base = usarBase(() => m)
  // svelte-ignore state_referenced_locally
  const c = contacto
  const f = crearFormulario({
    nombre: c?.nombre ?? '', empresa: c?.empresa ?? '', cargo: c?.cargo ?? '', telefono: c?.telefono ?? '', correo: c?.correo ?? '', origen: c?.origen ?? '', notas: c?.notas ?? '',
  }, { nombre: [requerido(), largo(1, 120)], correo: [correo()], notas: [largo(0, 2000)] }, async (d) => {
    if (c) await m.api.put(`/contactos/${c.id}`, d)
    alGuardar(c ? c.id : (await m.api.post<Contacto>('/contactos', d)).id)
  })
</script>

<Ventana titulo={c ? 'Modificar cliente' : 'Nuevo cliente'} accion="Guardar" lado {f} {alCerrar}>
  <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" />
  <Campo etiqueta="Teléfono" type="tel" bind:valor={f.valores.telefono} error={f.errores.telefono} ayuda={base.codigoPais ? undefined : 'Con código de país para usar WhatsApp: +591 70000000'} autocomplete="off" />
  <Campo etiqueta="Correo" type="email" bind:valor={f.valores.correo} error={f.errores.correo} autocomplete="off" />
  <Campo etiqueta="Empresa" bind:valor={f.valores.empresa} error={f.errores.empresa} autocomplete="off" />
  <Campo etiqueta="Cargo" bind:valor={f.valores.cargo} error={f.errores.cargo} autocomplete="off" />
  <Seleccion etiqueta="Por dónde llegó" bind:valor={f.valores.origen} error={f.errores.origen} vacio="Sin dato" opciones={base.origenes.map((x) => ({ id: x, texto: x }))} />
  <Area etiqueta="Notas" bind:valor={f.valores.notas} error={f.errores.notas} />
</Ventana>
