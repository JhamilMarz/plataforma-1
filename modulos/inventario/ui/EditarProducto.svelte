<!-- Crea un producto en /productos/nuevo o lo modifica en /productos/:id/editar. -->
<script lang="ts">
  import { Aviso, Cabecera, Campo, Formulario, Icono, Interruptor, comoError, crearFormulario, hoy, largo, requerido, type ContextoModulo } from '@plataforma/ui'
  import { decimal, editable, enviar } from './numeros.ts'
  import type { DatosArticulo, Ficha } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const id = $derived(m.params.id)
  let categorias = $state.raw<string[]>([])
  let veCosto = $state(true)
  let listo = $state(false)
  let error = $state('')
  let varias = $state(false)
  let tallas = $state('')
  let colores = $state('')
  let cuantos = $state<Record<string, string>>({})
  let sinEstas = $state<string[]>([])
  const partir = (t: string) => [...new Map(t.split(/[,;\n]/).map((x) => x.trim()).filter(Boolean).map((x) => [x.toLowerCase(), x])).values()]
  const todas = $derived.by(() => {
    const [a, b] = [partir(tallas), partir(colores)]
    return a.length && b.length ? b.flatMap((c) => a.map((x) => `${x} / ${c}`)) : [...a, ...b]
  })
  const combinaciones = $derived(todas.filter((c) => !sinEstas.includes(c)))

  const f = crearFormulario<DatosArticulo & Record<string, unknown>>({ sku: '', nombre: '', codigo: '', categoria: '', unidad: 'u', precio: '', costo: '', minimo: '', existencia: '', activo: true, fecha: hoy(), variantes: [] }, {
    nombre: [requerido(), largo(1, 200)], sku: [largo(0, 40)], codigo: [largo(0, 60)], categoria: [largo(0, 80)], unidad: [largo(0, 20)],
    precio: [decimal(2)], costo: [decimal(4)], minimo: [decimal(3)], existencia: [decimal(3)],
  }, async (d) => {
    if (varias && !combinaciones.length) return void (error = 'Escribe al menos una talla o un color.')
    error = ''
    const datos = { ...d, precio: enviar(d.precio), costo: enviar(d.costo), minimo: enviar(d.minimo), existencia: varias ? '' : enviar(d.existencia), codigo: varias ? '' : d.codigo,
      variantes: varias ? combinaciones.map((nombre) => ({ nombre, existencia: enviar(cuantos[nombre] ?? '') })) : [] }
    const r = await (id ? m.api.put<Ficha>(`/articulos/${id}`, datos) : m.api.post<Ficha>('/articulos', datos))
    m.ir(`/productos/${r.articulo.id}`)
  })

  const sinCero = (v: string | undefined) => (v && Number(v) ? editable(v) : '')
  // svelte-ignore state_referenced_locally
  m.api.get<string[]>('/articulos/categorias').then((c) => (categorias = c), () => {})
  $effect(() => {
    if (!id) { listo = true; return }
    m.api.get<Ficha>(`/articulos/${id}`).then(({ articulo: a }) => {
      veCosto = a.costo != null
      f.valores = { sku: a.sku, nombre: a.nombre, codigo: a.codigo, categoria: a.categoria, unidad: a.unidad, precio: sinCero(a.precio), costo: sinCero(a.costo), minimo: sinCero(a.minimo), existencia: '', activo: a.activo, fecha: hoy(), variantes: [] }
      listo = true
    }, (e) => (error = comoError(e).message))
  })
</script>

<Cabecera titulo={id ? 'Modificar producto' : 'Nuevo producto'} />
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if listo}
  <Formulario {f} enLinea cancelar={m.enlace(id ? `/productos/${id}` : '/productos')}>
    <Campo etiqueta="Nombre" obligatorio bind:valor={f.valores.nombre} error={f.errores.nombre} autocomplete="off" />
    <Campo etiqueta="Precio de venta" bind:valor={f.valores.precio} error={f.errores.precio} inputmode="decimal" autocomplete="off" />
    {#if veCosto}<Campo etiqueta="Costo" bind:valor={f.valores.costo} error={f.errores.costo} inputmode="decimal" autocomplete="off" ayuda={id ? 'Promedio de tus compras. Se actualiza solo al recibir.' : 'Lo que te cuesta cada unidad.'} />{/if}
    {#if !id}
      <Interruptor etiqueta="Tiene tallas o colores" bind:valor={varias} ayuda="Crea un producto por cada combinación, con su propia existencia." />
      {#if varias}
        <Campo etiqueta="Tallas" bind:valor={tallas} autocomplete="off" placeholder="S, M, L" ayuda="Separadas por comas. También sirve para medidas o modelos." />
        <Campo etiqueta="Colores" bind:valor={colores} autocomplete="off" placeholder="Blanco, Negro" />
        {#if combinaciones.length > 0}
          <fieldset>
            <legend>Cuánto hay de cada una</legend>
            {#each combinaciones as c, i (c)}
              <div>
                <label><span>{c}</span><input value={cuantos[c] ?? ''} oninput={(e) => (cuantos[c] = e.currentTarget.value)} inputmode="decimal" autocomplete="off" placeholder="0" /></label>
                <button type="button" aria-label="No crear {c}" title="No crear" onclick={() => sinEstas.push(c)}><Icono nombre="cerrar" medida={16} /></button>
                {#if f.errores[`variantes.${i}`]}<p>{f.errores[`variantes.${i}`]}</p>{/if}
              </div>
            {/each}
          </fieldset>
        {/if}
        {#if f.errores.variantes}<Aviso tipo="error">{f.errores.variantes}</Aviso>{/if}
      {/if}
    {/if}
    {#if !id && !varias}<Campo etiqueta="Existencia actual" bind:valor={f.valores.existencia} error={f.errores.existencia} inputmode="decimal" autocomplete="off" ayuda="Cuánto tienes hoy. Después cambia con cada compra y venta." />{/if}
    <Campo etiqueta="Avisar al llegar a" bind:valor={f.valores.minimo} error={f.errores.minimo} inputmode="decimal" autocomplete="off" ayuda="Con esta cantidad aparece en Por reponer. Vacío no avisa." />
    <Campo etiqueta="Unidad" bind:valor={f.valores.unidad} error={f.errores.unidad} list="unidades" autocomplete="off" ayuda="u, kg, litro, caja…" />
    <Campo etiqueta="Categoría" bind:valor={f.valores.categoria} error={f.errores.categoria} list="categorias" autocomplete="off" />
    {#if !varias}<Campo etiqueta="Código de barras" bind:valor={f.valores.codigo} error={f.errores.codigo} autocomplete="off" onkeydown={(e) => { if (e.key === 'Enter') e.preventDefault() }} />{/if}
    <Campo etiqueta="SKU" bind:valor={f.valores.sku} error={f.errores.sku} autocomplete="off" ayuda={id ? undefined : 'Tu código propio. Vacío se numera solo.'} />
    {#if id}<Interruptor etiqueta="Activo" bind:valor={f.valores.activo} ayuda="Apagado no aparece al vender ni comprar. Su historial se conserva." />{/if}
  </Formulario>
  <datalist id="unidades">{#each ['u', 'kg', 'g', 'litro', 'metro', 'caja', 'paquete', 'par', 'docena'] as u (u)}<option value={u}></option>{/each}</datalist>
  <datalist id="categorias">{#each categorias as c (c)}<option value={c}></option>{/each}</datalist>
{/if}

<style>
  fieldset { display: grid; gap: var(--e2); margin: 0; padding: 0; border: 0; }
  legend { margin-bottom: var(--e2); font-weight: 550; }
  fieldset div { display: grid; grid-template-columns: minmax(0, 1fr) var(--control); gap: var(--e2); align-items: center; }
  label { display: grid; grid-template-columns: minmax(0, 1fr) 7rem; gap: var(--e3); align-items: center; }
  input { min-height: var(--control); width: 100%; padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto); text-align: right; }
  button { display: grid; place-items: center; height: var(--control); padding: 0; border: 0; background: none; color: var(--texto-suave); cursor: pointer; }
  fieldset p { grid-column: 1 / -1; margin: 0; color: var(--peligro); font-size: 0.875rem; }
</style>
