<!-- Elegir un cliente, o agregar uno nuevo sin salir del formulario. -->
<script module lang="ts">
  import { largo, type Regla } from '@plataforma/ui'
  import type { Cliente } from './tipos.gen.ts'

  export interface ValoresCliente { contacto_id: string; es_nuevo: boolean; nuevo_nombre: string; nuevo_empresa: string; nuevo_telefono: string; nuevo_origen: string }
  export const clienteVacio = (id = ''): ValoresCliente => ({ contacto_id: id, es_nuevo: false, nuevo_nombre: '', nuevo_empresa: '', nuevo_telefono: '', nuevo_origen: '' })
  export const reglasCliente: Record<string, Regla[]> = {
    contacto_id: [(v, t) => (t.es_nuevo || v ? '' : 'Elige un cliente o agrega uno nuevo.')],
    nuevo_nombre: [(v, t) => (!t.es_nuevo || String(v).trim() ? '' : 'Completa este dato.'), largo(0, 120)],
  }
  export function leerCliente(v: ValoresCliente): Cliente {
    if (!v.es_nuevo) return { contacto_id: v.contacto_id }
    return { contacto_id: '', nuevo: { nombre: v.nuevo_nombre, empresa: v.nuevo_empresa, telefono: v.nuevo_telefono, cargo: '', correo: '', origen: v.nuevo_origen, notas: '' } }
  }
</script>

<script lang="ts">
  import { Campo, Seleccion, SeleccionBuscable, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import type { Contacto } from './tipos.gen.ts'

  let { m, f, texto = '' }: { m: ContextoModulo; f: { valores: ValoresCliente; errores: Record<string, string> }; /** Nombre del ya elegido. */ texto?: string } = $props()

  const base = usarBase(() => m)
  const buscar = async (q: string) =>
    (await m.api.get<Pagina<Contacto>>('/contactos', { q, limite: 20 })).items.map((c) => ({ id: c.id, texto: c.nombre, detalle: c.empresa || c.telefono }))

  // Avisa si ese teléfono ya está registrado, para no duplicar al cliente.
  let parecido = $state<Contacto | null>(null)
  let usado = $state('')
  $effect(() => {
    const cifras = f.valores.nuevo_telefono.replace(/\D/g, '')
    parecido = null
    if (!f.valores.es_nuevo || cifras.length < 7) return
    let vigente = true
    const espera = setTimeout(() => {
      m.api.get<Pagina<Contacto>>('/contactos', { q: cifras, limite: 1 }).then((p) => { if (vigente) parecido = p.items[0] ?? null }, () => {})
    }, 400)
    return () => { vigente = false; clearTimeout(espera) }
  })
  function usar(c: Contacto) {
    usado = c.nombre
    f.valores.contacto_id = c.id
    f.valores.es_nuevo = false
  }
</script>

{#if f.valores.es_nuevo}
  <Campo etiqueta="Nombre del cliente" obligatorio bind:valor={f.valores.nuevo_nombre} error={f.errores.nuevo_nombre} autocomplete="off" />
  <Campo etiqueta="Teléfono" type="tel" bind:valor={f.valores.nuevo_telefono} error={f.errores.nuevo_telefono} ayuda={base.codigoPais ? undefined : 'Con código de país para usar WhatsApp: +591 70000000'} autocomplete="off" />
  {#if parecido}
    {const c = $derived(parecido)}
    <p>Ese teléfono ya es de <strong>{c.nombre}</strong>. <button type="button" onclick={() => usar(c)}>Usar ese cliente</button></p>
  {/if}
  <Seleccion etiqueta="Por dónde llegó" bind:valor={f.valores.nuevo_origen} error={f.errores.nuevo_origen} vacio="Sin dato" opciones={base.origenes.map((x) => ({ id: x, texto: x }))} />
  <Campo etiqueta="Empresa" bind:valor={f.valores.nuevo_empresa} error={f.errores.nuevo_empresa} autocomplete="off" />
  <button type="button" onclick={() => (f.valores.es_nuevo = false)}>Elegir uno que ya existe</button>
{:else}
  <SeleccionBuscable etiqueta="Cliente" obligatorio bind:valor={f.valores.contacto_id} texto={usado || texto} {buscar} error={f.errores.contacto_id} />
  <button type="button" onclick={() => (f.valores.es_nuevo = true)}>Es un cliente nuevo</button>
{/if}

<style>
  button { justify-self: start; min-height: 1.75rem; padding: 0; border: 0; background: none; color: var(--acento); font-weight: 550; cursor: pointer; }
  button:hover { text-decoration: underline; }
  p { margin: 0; color: var(--alerta); }
</style>
