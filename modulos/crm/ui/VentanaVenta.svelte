<!-- Crear una venta, o cambiar una abierta. -->
<script lang="ts">
  import { Campo, Fecha, Seleccion, Ventana, crearFormulario, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import ElegirCliente, { clienteVacio, leerCliente, reglasCliente } from './ElegirCliente.svelte'
  import { usarBase } from './base.svelte.ts'
  import type { Oportunidad } from './tipos.gen.ts'

  let { m, venta, cliente, etapa = '', alGuardar, alCerrar }: {
    m: ContextoModulo
    /** Sin venta, crea una. */
    venta?: Oportunidad
    cliente?: { id: string; nombre: string }
    etapa?: string
    alGuardar: (id: string) => void
    alCerrar: () => void
  } = $props()

  const base = usarBase(() => m)
  // svelte-ignore state_referenced_locally
  const v = venta
  // svelte-ignore state_referenced_locally
  const f = crearFormulario({
    ...clienteVacio(cliente?.id), titulo: v?.titulo ?? '', monto: v ? String(Number(v.monto)) : '',
    etapa_id: v?.etapa_id ?? etapa, cierre_previsto: v?.cierre_previsto ?? '', responsable: v?.responsable ?? m.usuario.id, espera: false,
  }, { titulo: [requerido(), largo(1, 160)], ...(v ? {} : reglasCliente) }, async (d) => {
    const datos = { titulo: d.titulo, monto: d.monto, etapa_id: d.etapa_id, cierre_previsto: d.cierre_previsto, responsable: d.responsable, cliente: leerCliente(d), espera: d.espera }
    if (v) await m.api.put(`/oportunidades/${v.id}`, datos)
    alGuardar(v ? v.id : (await m.api.post<{ id: string }>('/oportunidades', datos)).id)
  })
  const personas = $derived(v && !base.personas.some((p) => p.id === v.responsable) ? [...base.personas, { id: v.responsable, texto: v.responsable_nombre }] : base.personas)
</script>

<Ventana titulo={v ? 'Modificar venta' : 'Nueva venta'} accion="Guardar" lado {f} {alCerrar}>
  {#if !v}<ElegirCliente {m} {f} texto={cliente?.nombre} />{/if}
  <Campo etiqueta="Qué quiere comprar" obligatorio bind:valor={f.valores.titulo} error={f.errores.titulo} autocomplete="off" />
  <Campo etiqueta="Monto estimado" prefijo={base.moneda} bind:valor={f.valores.monto} error={f.errores.monto} inputmode="decimal" autocomplete="off" />
  {#if !v}<label><input type="checkbox" bind:checked={f.valores.espera} /> Falta responderle al cliente</label>{/if}
  <Fecha etiqueta="Cierre previsto" bind:valor={f.valores.cierre_previsto} error={f.errores.cierre_previsto} />
  <Seleccion etiqueta="Etapa" bind:valor={f.valores.etapa_id} vacio={base.etapas[0]?.nombre ?? 'Selecciona'} error={f.errores.etapa_id} opciones={base.etapas.map((e) => ({ id: e.id, texto: e.nombre }))} />
  {#if m.puede('crm.equipo')}
    <Seleccion etiqueta="Responsable" obligatorio bind:valor={f.valores.responsable} error={f.errores.responsable} opciones={personas} />
  {/if}
</Ventana>

<style>
  label { display: flex; align-items: center; gap: var(--e2); min-height: var(--control); cursor: pointer; }
  input { width: 1.25rem; height: 1.25rem; margin: 0; accent-color: var(--acento); }
</style>
