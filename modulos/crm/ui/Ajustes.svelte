<!-- Moneda, etapas de venta, avisos y mensajes listos. -->
<script lang="ts">
  import { Area, Cabecera, Campo, Cargando, Boton, Formulario, Menu, crearFormulario, notificar, requerido, type ContextoModulo } from '@plataforma/ui'
  import { usarBase } from './base.svelte.ts'
  import type { Base } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const base = usarBase(() => m)

  interface Fila { clave: number; id: string; nombre: string; probabilidad: string }
  let ultima = 0
  const fila = (id = '', nombre = '', probabilidad = 50): Fila => ({ clave: ++ultima, id, nombre, probabilidad: String(probabilidad) })
  const mensaje = (nombre = '', texto = '') => ({ clave: ++ultima, nombre, texto })
  const dias = (v: unknown) => (/^\d{1,3}$/.test(String(v).trim()) ? '' : 'Escribe los días, sin decimales. Cero lo apaga.')
  const valores = () => ({ moneda: base.moneda, codigo_pais: base.codigoPais, dias_cotizacion: String(base.diasCotizacion), dias_inactivo: String(base.diasInactivo), plantillas: base.plantillas.map((p) => mensaje(p.nombre, p.texto)), etapas: base.etapas.map((e) => fila(e.id, e.nombre, e.probabilidad)) })

  const f = crearFormulario({ moneda: '', codigo_pais: '', dias_cotizacion: '', dias_inactivo: '', plantillas: [] as ReturnType<typeof mensaje>[], etapas: [] as Fila[] }, {
    moneda: [requerido()],
    dias_cotizacion: [dias],
    dias_inactivo: [dias],
    etapas: [(v) => ((v as Fila[]).every((e) => /^\d{1,3}$/.test(e.probabilidad.trim()) && Number(e.probabilidad) <= 100) ? '' : 'La probabilidad va de 0 a 100, sin decimales.')],
  }, async (d) => {
    base.guardar(await m.api.put<Base>('/ajustes', {
      moneda: d.moneda, codigo_pais: d.codigo_pais, dias_cotizacion: Number(d.dias_cotizacion), dias_inactivo: Number(d.dias_inactivo),
      plantillas: d.plantillas.map(({ nombre, texto }) => ({ nombre, texto })),
      etapas: d.etapas.map((e) => ({ id: e.id, nombre: e.nombre, probabilidad: Number(e.probabilidad) })),
    }))
    f.valores = valores()
    notificar('Ajustes guardados')
  })
  let listo = $state(false)
  $effect(() => {
    if (listo || !base.lista) return
    f.valores = valores()
    listo = true
  })

  function mover(i: number, hacia: number) {
    const e = [...f.valores.etapas]
    ;[e[i], e[i + hacia]] = [e[i + hacia]!, e[i]!]
    f.valores.etapas = e
  }
  const opciones = (i: number) => [
    ...(i > 0 ? [{ texto: 'Subir', alElegir: () => mover(i, -1) }] : []),
    ...(i < f.valores.etapas.length - 1 ? [{ texto: 'Bajar', alElegir: () => mover(i, 1) }] : []),
    ...(f.valores.etapas.length > 1 ? [{ texto: 'Quitar', peligro: true, alElegir: () => { f.valores.etapas = f.valores.etapas.filter((_, j) => j !== i) } }] : []),
  ]
</script>

<Cabecera titulo="Ajustes del CRM" />
{#if listo}
  <Formulario {f}>
    <div class="moneda"><Campo etiqueta="Moneda" obligatorio bind:valor={f.valores.moneda} error={f.errores.moneda} ayuda="El símbolo que se muestra: $, Bs, S/, R$" maxlength={5} autocomplete="off" /></div>
    <div class="moneda"><Campo etiqueta="Código de país" bind:valor={f.valores.codigo_pais} error={f.errores.codigo_pais} ayuda="Para escribir por WhatsApp a teléfonos guardados sin él: +591" maxlength={5} autocomplete="off" /></div>
    <fieldset>
      <legend>Etapas de venta</legend>
      <p>Son las columnas del tablero, en orden. La probabilidad calcula el pronóstico.</p>
      {#each f.valores.etapas as e, i (e.clave)}
        <div class="etapa">
          <Campo etiqueta="Etapa {i + 1}" bind:valor={e.nombre} maxlength={40} autocomplete="off" />
          <Campo etiqueta="Probabilidad (%)" bind:valor={e.probabilidad} inputmode="numeric" autocomplete="off" />
          <Menu etiqueta="Acciones de la etapa {i + 1}" opciones={opciones(i)} />
        </div>
      {/each}
      {#if f.errores.etapas}<p class="error" role="alert">{f.errores.etapas}</p>{/if}
      {#if f.valores.etapas.length < 8}<div><Boton onclick={() => (f.valores.etapas = [...f.valores.etapas, fila()])}>Agregar etapa</Boton></div>{/if}
    </fieldset>
    <fieldset>
      <legend>Avisos</legend>
      <p>Escribe 0 para apagar cualquiera de los dos.</p>
      <Campo etiqueta="Días para preguntar por una cotización enviada" bind:valor={f.valores.dias_cotizacion} error={f.errores.dias_cotizacion} inputmode="numeric" autocomplete="off" />
      <Campo etiqueta="Días sin comprar para avisar de un cliente" bind:valor={f.valores.dias_inactivo} error={f.errores.dias_inactivo} inputmode="numeric" autocomplete="off" />
    </fieldset>
    <fieldset>
      <legend>Mensajes listos</legend>
      <p>Abren WhatsApp ya escritos. Se completan solos: {'{cliente}'}, {'{venta}'}, {'{vendedor}'} y {'{negocio}'}.</p>
      {#each f.valores.plantillas as p, i (p.clave)}
        <div class="mensaje" role="group" aria-label="Mensaje {i + 1}">
          <Campo etiqueta="Nombre" bind:valor={p.nombre} maxlength={40} autocomplete="off" />
          <Boton aria-label="Quitar el mensaje {i + 1}" onclick={() => (f.valores.plantillas = f.valores.plantillas.filter((x) => x.clave !== p.clave))}>Quitar</Boton>
          <Area etiqueta="Texto" bind:valor={p.texto} rows={3} />
        </div>
      {/each}
      {#if f.errores.plantillas}<p class="error" role="alert">{f.errores.plantillas}</p>{/if}
      {#if f.valores.plantillas.length < 12}<div><Boton onclick={() => (f.valores.plantillas = [...f.valores.plantillas, mensaje()])}>Agregar mensaje</Boton></div>{/if}
    </fieldset>
  </Formulario>
{:else}<Cargando />{/if}

<style>
  .moneda { max-width: 14rem; }
  fieldset { display: grid; gap: var(--e3); min-width: 0; margin: 0; padding: 0; border: 0; }
  legend { padding: 0 0 var(--e1); font-size: 1rem; font-weight: 600; }
  p { margin: 0; color: var(--texto-suave); }
  .error { color: var(--peligro); }
  .mensaje { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: end; gap: var(--e3); padding-bottom: var(--e4); border-bottom: 1px solid var(--borde); }
  .mensaje > :global(:last-child) { grid-column: 1 / -1; }
  .etapa { display: grid; grid-template-columns: minmax(0, 1fr) 8.5rem auto; align-items: end; gap: var(--e3); }
</style>
