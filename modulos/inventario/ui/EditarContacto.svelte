<!-- Cliente o proveedor, en una ventana al costado. -->
<script lang="ts">
  import { Area, Campo, Ventana, correo, crearFormulario, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import { TIPOS, type Tipo } from './textos.ts'
  import type { Contacto } from './tipos.gen.ts'
  let { m, tipo, contacto, alGuardar, alCerrar }: { m: ContextoModulo; tipo: Tipo; contacto?: Contacto; alGuardar: (c: Contacto) => void; alCerrar: () => void } = $props()
  const t = $derived(TIPOS[tipo])
  // svelte-ignore state_referenced_locally
  const { nombre = '', documento = '', telefono = '', correo: email = '', direccion = '', nota = '' } = contacto ?? {}
  const f = crearFormulario({ nombre, documento, telefono, correo: email, direccion, nota }, {
    nombre: [requerido(), largo(1, 200)], documento: [largo(0, 40)], telefono: [largo(0, 40)], correo: [correo()], direccion: [largo(0, 300)], nota: [largo(0, 1000)],
  }, async (datos) => alGuardar(await (contacto ? m.api.put<Contacto>(`${t.contactos}/${contacto.id}`, datos) : m.api.post<Contacto>(t.contactos, datos))))
</script>

<Ventana lado titulo={contacto ? `Modificar ${t.contacto.toLowerCase()}` : `${t.contacto} nuevo`} accion="Guardar" {f} {alCerrar}>
  <Campo etiqueta="Nombre o empresa" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" />
  <Campo etiqueta="Teléfono o WhatsApp" bind:valor={f.valores.telefono} error={f.errores.telefono} type="tel" autocomplete="off" ayuda="Con código de país, como +591 70000000." />
  <Campo etiqueta="Documento o NIT" bind:valor={f.valores.documento} error={f.errores.documento} autocomplete="off" />
  <Campo etiqueta="Correo" bind:valor={f.valores.correo} error={f.errores.correo} type="email" autocomplete="off" />
  <Campo etiqueta="Dirección" bind:valor={f.valores.direccion} error={f.errores.direccion} autocomplete="off" />
  <Area etiqueta="Nota" bind:valor={f.valores.nota} error={f.errores.nota} />
</Ventana>
