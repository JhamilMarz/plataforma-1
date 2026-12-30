<!-- Carga de cada persona, sus metas y el reparto del trabajo. -->
<script lang="ts">
  import { Aviso, Avatar, Cabecera, Campo, Cargando, Estado, Menu, Seleccion, Tabla, Ventana, crearFormulario, hoy, notificar, requerido, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import { mirada, usarBase } from './base.svelte.ts'
  import { crearFicha } from './ficha.svelte.ts'
  import { porcentaje, redondo } from './formato.ts'
  import type { Carga } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)
  const ficha = crearFicha(() => m.api.get<Carga[]>('/equipo', { hoy: hoy() }))
  let conMeta = $state<Carga | null>(null)
  let traspasa = $state<Carga | null>(null)

  const meta = crearFormulario({ meta: '' }, {}, async (d) => {
    await m.api.put(`/equipo/${conMeta!.id}`, { meta: d.meta, activo: conMeta!.activo })
    listo()
  })
  const traspaso = crearFormulario({ a: '' }, { a: [requerido('Elige quién lo recibe.')] }, async (d) => {
    const { movidos } = await m.api.post<{ movidos: number }>(`/equipo/${traspasa!.id}/traspaso`, d)
    notificar(movidos === 1 ? 'Se pasó 1 pendiente' : `Se pasaron ${movidos} pendientes`)
    listo()
  })
  function listo() {
    conMeta = traspasa = null
    ficha.recargar()
    base.recargar()
  }
  const activar = async (p: Carga) => {
    await ficha.hacer(() => m.api.put(`/equipo/${p.id}`, { meta: p.meta, activo: !p.activo }), p.activo ? 'Ya no recibirá trabajo nuevo' : 'Vuelve a recibir trabajo')
    base.recargar()
  }
  const opciones = (p: Carga): Opcion[] => [
    { texto: 'Ver sus ventas', alElegir: () => { mirada.quien = p.id; m.ir('/ventas') } },
    ...(p.abiertas + p.tareas + p.casos > 0 ? [{ texto: 'Pasar su trabajo a otra persona', alElegir: () => { traspaso.reiniciar({ a: '' }); traspasa = p } }] : []),
    ...(m.puede('crm.configurar') ? [
      { texto: 'Cambiar su meta', alElegir: () => { meta.reiniciar({ meta: String(Number(p.meta)) }); conMeta = p } },
      { texto: p.activo ? 'Dejar de asignarle trabajo' : 'Volver a asignarle trabajo', alElegir: () => activar(p) },
    ] : []),
  ]
</script>

<Cabecera titulo="Equipo" />
{#if ficha.error}<Aviso tipo="error">{ficha.error}</Aviso>{/if}
{#if ficha.valor}
  <Tabla columnas={['Persona', { texto: 'Meta del mes', numero: true }, { texto: 'Ganado este mes', numero: true }, { texto: 'Ventas abiertas', numero: true }, { texto: 'Tareas', numero: true }, { texto: 'Atrasadas', numero: true }, { texto: 'Casos', numero: true }]}>
    {#each ficha.valor as p (p.id)}
      {const avance = $derived(porcentaje(Number(p.ganado_mes), Number(p.meta)))}
      <tr>
        <td><span><Avatar nombre={p.nombre} />{p.nombre}{#if !p.activo}<Estado tipo="inactivo">Sin trabajo nuevo</Estado>{/if}</span></td>
        <td class="numero fin">{#if avance === null}Sin meta{:else}{avance} %{/if}</td>
        <td class="numero" data-unidad="ganado">{redondo(p.ganado_mes, base.moneda)}</td>
        <td class="numero" data-unidad={p.abiertas === 1 ? 'venta' : 'ventas'}>{p.abiertas}</td>
        <td class="numero" data-unidad={p.tareas === 1 ? 'tarea' : 'tareas'}>{p.tareas}</td>
        <td class={['numero', { mal: p.atrasadas }]} data-unidad={p.atrasadas === 1 ? 'atrasada' : 'atrasadas'}>{p.atrasadas}</td>
        <td class="numero" data-unidad={p.casos === 1 ? 'caso' : 'casos'}>{p.casos}</td>
        <td><Menu etiqueta="Acciones de {p.nombre}" opciones={opciones(p)} /></td>
      </tr>
    {/each}
  </Tabla>
  <p>Una persona aparece aquí la primera vez que abre el CRM. Lo que cada una puede hacer se decide con su rol, en el equipo de la empresa.</p>
{:else if !ficha.error}<Cargando />{/if}

{#if conMeta}
  <Ventana titulo="Meta de {conMeta.nombre}" accion="Guardar" f={meta} alCerrar={() => (conMeta = null)}>
    <Campo etiqueta="Ventas ganadas por mes" prefijo={base.moneda} bind:valor={meta.valores.meta} error={meta.errores.meta} ayuda="Cero quita la meta." inputmode="decimal" autocomplete="off" />
  </Ventana>
{/if}
{#if traspasa}
  {const p = $derived(traspasa)}
  <Ventana titulo="Pasar el trabajo de {p.nombre}" accion="Pasar" f={traspaso} alCerrar={() => (traspasa = null)}>
    <p>{p.abiertas} ventas abiertas, {p.tareas} tareas y {p.casos} casos. Lo ya terminado sigue a su nombre.</p>
    <Seleccion etiqueta="Quién lo recibe" obligatorio bind:valor={traspaso.valores.a} error={traspaso.errores.a} opciones={base.personas.filter((x) => x.id !== p.id)} />
  </Ventana>
{/if}

<style>
  p { color: var(--texto-suave); }
  td span { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--e2); }
  .mal { color: var(--peligro); }
  @media (max-width: 599px) { tr td.numero { white-space: normal; } }
</style>
