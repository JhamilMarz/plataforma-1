<!-- Ficha de un producto: cuánto hay, dónde está y todo lo que pasó con él. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Cargando, Confirmar, Detalle, Estado, Indicador, Menu, Panel, Seleccion, Tablero, Ventana, comoError, crearFormulario, hoy, notificar, requerido, type ContextoModulo, type Opcion } from '@plataforma/ui'
  import { achicar } from './archivos.ts'
  import Foto from './Foto.svelte'
  import { dinero } from './dinero.ts'
  import { cantidad, decimal, enviar } from './numeros.ts'
  import TablaMovimientos from './TablaMovimientos.svelte'
  import { MOTIVOS } from './textos.ts'
  import type { Ficha } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id!)
  let ficha = $state.raw<Ficha>()
  let error = $state('')
  let ventana = $state<'ajustar' | 'trasladar' | 'eliminar' | ''>('')
  let vuelta = $state(0) // vuelve a pedir el historial
  let entrada: HTMLInputElement
  const a = $derived(ficha?.articulo)
  const activos = $derived(ficha?.almacenes.filter((w) => w.activo) ?? [])
  const hay = (almacen: string) => ficha?.almacenes.find((w) => w.almacen_id === almacen)?.cantidad ?? '0'

  // Se pasa de una talla a otra sin salir de esta pantalla.
  $effect(() => {
    const este = id
    m.api.get<Ficha>(`/articulos/${este}`).then((r) => { if (este === id) { ficha = r; vuelta++ } }, (e) => { error = comoError(e).message })
  })

  function terminar(r: Ficha, mensaje: string) {
    ficha = r
    ventana = ''
    vuelta++
    notificar(mensaje)
  }
  const ajuste = crearFormulario({ almacen_id: '', cantidad: '', motivo: 'conteo', nota: '' }, { almacen_id: [requerido('Elige un almacén.')], cantidad: [requerido('Escribe cuánto hay.'), decimal(3)], motivo: [requerido('Elige un motivo.')] },
    async (d) => terminar(await m.api.post<Ficha>(`/articulos/${id}/ajuste`, { ...d, cantidad: enviar(d.cantidad), esperada: hay(d.almacen_id), fecha: hoy() }), 'Existencia ajustada'))
  const traslado = crearFormulario({ desde: '', hacia: '', cantidad: '', nota: '' }, { desde: [requerido('Elige de dónde sale.')], hacia: [requerido('Elige a dónde va.')], cantidad: [requerido('Escribe cuánto trasladas.'), decimal(3)] },
    async (d) => terminar(await m.api.post<Ficha>(`/articulos/${id}/traslado`, { ...d, cantidad: enviar(d.cantidad), esperada: hay(d.desde), fecha: hoy() }), 'Traslado registrado'))

  function ajustar() {
    ajuste.reiniciar({ almacen_id: activos[0]?.almacen_id ?? '', cantidad: '', motivo: 'conteo', nota: '' })
    ventana = 'ajustar'
  }
  function trasladar() {
    const desde = [...activos].sort((x, y) => Number(y.cantidad) - Number(x.cantidad))[0]!.almacen_id
    traslado.reiniciar({ desde, hacia: activos.length === 2 ? activos.find((w) => w.almacen_id !== desde)!.almacen_id : '', cantidad: '', nota: '' })
    ventana = 'trasladar'
  }
  async function cambiarFoto(archivo: File | undefined) {
    if (!archivo) return
    error = ''
    try {
      const chica = await achicar(archivo)
      if (!chica) return void (error = 'Esa imagen no se puede abrir. Usa JPG, PNG o WebP.')
      const { imagen } = await m.api.subir<{ imagen: string }>(`/articulos/${id}/imagen`, chica)
      ficha = { ...ficha!, articulo: { ...a!, imagen } }
    } catch (e) {
      error = comoError(e).message
    }
  }
  async function quitarFoto() {
    try {
      await m.api.delete(`/articulos/${id}/imagen`)
      ficha = { ...ficha!, articulo: { ...a!, imagen: undefined } }
    } catch (e) {
      error = comoError(e).message
    }
  }
  const opciones = $derived.by((): Opcion[] => [
    ...(m.puede('inventario.ajustar') && activos.length > 1 ? [{ texto: 'Trasladar a otro almacén', alElegir: trasladar }] : []),
    ...(m.puede('inventario.productos') ? [
      { texto: a?.imagen ? 'Cambiar foto' : 'Agregar foto', alElegir: () => entrada.click() },
      ...(a?.imagen ? [{ texto: 'Quitar foto', alElegir: quitarFoto }] : []),
      { texto: 'Eliminar', peligro: true, alElegir: () => (ventana = 'eliminar') },
    ] : []),
  ])
</script>

{#if error}<div class="aviso"><Aviso tipo="error">{error}</Aviso></div>{/if}
<input bind:this={entrada} type="file" accept="image/*" hidden onchange={() => { cambiarFoto(entrada.files?.[0]); entrada.value = '' }} />
{#if !ficha || !a}
  {#if !error}<Cargando filas={5} />{/if}
{:else}
  <Cabecera titulo={a.nombre}>
    {#if !a.activo}<Estado tipo="inactivo">Desactivado</Estado>{/if}
    {#if m.puede('inventario.ajustar') && activos.length > 0}<Boton onclick={ajustar}>Ajustar existencia</Boton>{/if}
    {#if m.puede('inventario.productos')}<Boton href={m.enlace(`/productos/${id}/editar`)}>Modificar</Boton>{/if}
    {#if opciones.length > 0}<Menu etiqueta="Más acciones" {opciones} />{/if}
  </Cabecera>

  <Tablero>
    <Indicador etiqueta="Hay" valor="{cantidad(a.existencia)} {a.unidad}" />
    <Indicador etiqueta="Disponible para vender" valor="{cantidad(ficha.disponible)} {a.unidad}" />
    <Indicador etiqueta="Vendido por entregar" valor={cantidad(ficha.por_salir)} />
    <Indicador etiqueta="Comprado por recibir" valor={cantidad(ficha.por_llegar)} />
    <Panel titulo="Datos">
      <div class="datos">
        <Foto {m} imagen={a.imagen} nombre={a.nombre} medida={96} />
        <Detalle datos={[
          { nombre: 'Precio', valor: dinero(m.empresa, a.precio) }, ...(a.costo != null ? [{ nombre: 'Costo promedio', valor: dinero(m.empresa, a.costo) }] : []),
          { nombre: 'SKU', valor: a.sku }, { nombre: 'Código de barras', valor: a.codigo }, { nombre: 'Categoría', valor: a.categoria },
          { nombre: 'Avisar al llegar a', valor: Number(a.minimo) ? `${cantidad(a.minimo)} ${a.unidad}` : '' },
        ]} />
      </div>
    </Panel>
    <Panel titulo="Por almacén">
      {#if ficha.almacenes.length > 0}
        <Detalle datos={ficha.almacenes.map((w) => ({ nombre: w.almacen, valor: `${cantidad(w.cantidad)} ${a.unidad}` }))} />
      {:else}Todavía no hay existencias.{/if}
    </Panel>
    {#if ficha.variantes.length > 0}
      <Panel titulo="Otras tallas o colores">
        <ul>{#each ficha.variantes as v (v.id)}<li><a href={m.enlace(`/productos/${v.id}`)}>{v.variante}</a> <span>{cantidad(v.existencia)} {v.unidad}</span></li>{/each}</ul>
      </Panel>
    {/if}
  </Tablero>

  <h2>Historial</h2>
  {#key vuelta}<TablaMovimientos {m} articulo={id} />{/key}

  {#if ventana === 'ajustar'}
    <Ventana titulo="Ajustar existencia" accion="Ajustar" f={ajuste} alCerrar={() => (ventana = '')}>
      {#if activos.length > 1}<Seleccion etiqueta="Almacén" obligatorio bind:valor={ajuste.valores.almacen_id} error={ajuste.errores.almacen_id} opciones={activos.map((w) => ({ id: w.almacen_id, texto: w.almacen }))} />{/if}
      <Campo etiqueta="Cuánto hay en realidad" obligatorio bind:valor={ajuste.valores.cantidad} error={ajuste.errores.cantidad} inputmode="decimal" autocomplete="off" ayuda="El sistema dice {cantidad(hay(ajuste.valores.almacen_id))} {a.unidad}." />
      <Seleccion etiqueta="Motivo" obligatorio bind:valor={ajuste.valores.motivo} error={ajuste.errores.motivo} opciones={MOTIVOS} />
      <Campo etiqueta="Nota" bind:valor={ajuste.valores.nota} error={ajuste.errores.nota} autocomplete="off" />
    </Ventana>
  {:else if ventana === 'trasladar'}
    <Ventana titulo="Trasladar" accion="Trasladar" f={traslado} alCerrar={() => (ventana = '')}>
      <Seleccion etiqueta="De" obligatorio bind:valor={traslado.valores.desde} error={traslado.errores.desde} opciones={activos.map((w) => ({ id: w.almacen_id, texto: `${w.almacen} (${cantidad(w.cantidad)})` }))} />
      <Seleccion etiqueta="A" obligatorio bind:valor={traslado.valores.hacia} error={traslado.errores.hacia} opciones={activos.filter((w) => w.almacen_id !== traslado.valores.desde).map((w) => ({ id: w.almacen_id, texto: w.almacen }))} />
      <Campo etiqueta="Cantidad" obligatorio bind:valor={traslado.valores.cantidad} error={traslado.errores.cantidad} inputmode="decimal" autocomplete="off" ayuda="Hay {cantidad(hay(traslado.valores.desde))} {a.unidad}." />
      <Campo etiqueta="Nota" bind:valor={traslado.valores.nota} error={traslado.errores.nota} autocomplete="off" />
    </Ventana>
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar este producto?" detalle="{a.nombre} se borra y no se puede recuperar. Si ya se vendió o compró, desactívalo desde Modificar." accion="Eliminar"
      alConfirmar={async () => { await m.api.delete(`/articulos/${id}`); m.ir('/productos') }} alCerrar={() => (ventana = '')} />
  {/if}
{/if}

<style>
  .aviso { margin-bottom: var(--e4); }
  .datos { display: flex; flex-wrap: wrap; gap: var(--e4); }
  .datos > :global(dl) { flex: 1 1 14rem; }
  ul { display: grid; gap: var(--e2); margin: 0; padding: 0; list-style: none; }
  li { display: flex; justify-content: space-between; gap: var(--e3); }
  h2 { margin: var(--e5) 0 var(--e3); font-size: 1.0625rem; }
</style>
