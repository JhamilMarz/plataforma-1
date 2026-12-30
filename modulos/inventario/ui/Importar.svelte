<!-- Trae productos desde Excel o CSV, y sus fotos. El archivo se lee en el
     navegador y se envía de a 500 filas: el servidor no guarda nada de él. -->
<script lang="ts">
  import { onDestroy } from 'svelte'
  import { Archivo, Aviso, Boton, Cabecera, Opciones, Panel, Pestanas, Progreso, comoError, entero, hoy, type ContextoModulo } from '@plataforma/ui'
  import { achicar, descargar } from './archivos.ts'
  import { DATOS, armar, filaDeTitulos, reconocer, type Dato } from './columnas.ts'
  import { ErrorHoja, leerHoja, numeroDeFila, type Celda } from './hoja.ts'
  import { MaximoArticulos, MaximoFilas, type PorSKU, type ResultadoImportacion } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  let parte = $state('productos')
  let archivo = $state<File | null>(null)
  let error = $state('')
  let leyendo = $state(false)
  let titulos = $state.raw<Celda[]>([])
  let filas = $state.raw<Celda[][]>([])
  let columnas = $state<(Dato | '')[]>([])
  let actualizar = $state<string[]>([])
  let estado = $state<'elegir' | 'revisar' | 'enviando' | 'listo'>('elegir')
  let hechas = $state(0)
  let total = $state(0)
  let resultado = $state({ creados: 0, actualizados: 0, omitidos: 0 })
  let fallas = $state.raw<{ fila: number; mensaje: string }[]>([])
  let salir = false
  onDestroy(() => (salir = true))

  const muestra = $derived(armar(filas.slice(0, 5), columnas))
  const usados = $derived(DATOS.filter((d) => columnas.includes(d.id)))
  const sinNombre = $derived(!columnas.includes('nombre') && !(actualizar.length > 0 && (columnas.includes('sku') || columnas.includes('codigo'))))
  const enviando = $derived(estado === 'enviando')

  $effect(() => {
    if (archivo) abrir(archivo)
  })
  async function abrir(f: File) {
    error = ''
    leyendo = true
    try {
      const todas = await leerHoja(f, MaximoArticulos)
      const n = filaDeTitulos(todas)
      if (todas.length < n + 2) throw new ErrorHoja('El archivo no tiene productos. La primera fila son los títulos y debajo va cada producto.')
      titulos = todas[n]!
      filas = todas.slice(n + 1)
      columnas = reconocer(titulos)
      estado = 'revisar'
    } catch (e) {
      error = e instanceof ErrorHoja ? e.message : 'No se pudo leer el archivo. Ábrelo y guárdalo otra vez como .xlsx.'
    } finally {
      archivo = null
      leyendo = false
    }
  }
  function usar(i: number, d: Dato | '') {
    columnas = columnas.map((c, j) => (j === i ? d : c === d ? '' : c))
  }

  /** Reintenta si se corta la conexión. Repetir una parte no duplica nada. */
  async function insistir<T>(f: () => Promise<T>): Promise<T> {
    for (let n = 1; ; n++) {
      try {
        return await f()
      } catch (e) {
        if (n > 4 || salir || ![0, 500, 502, 503, 504].includes(comoError(e).estado)) throw e
        await new Promise((r) => setTimeout(r, n * 2000))
      }
    }
  }
  async function importar() {
    estado = 'enviando'
    error = ''
    hechas = 0
    total = filas.length
    resultado = { creados: 0, actualizados: 0, omitidos: 0 }
    fallas = []
    const lotes = armar(filas, columnas)
    const fecha = hoy()
    try {
      while (hechas < lotes.length && !salir) {
        const desde = hechas
        const r = await insistir(() => m.api.post<ResultadoImportacion>('/articulos/importar', { filas: lotes.slice(desde, desde + MaximoFilas), actualizar: actualizar.length > 0, fecha }))
        resultado = { creados: resultado.creados + r.creados, actualizados: resultado.actualizados + r.actualizados, omitidos: resultado.omitidos + r.omitidos }
        if (r.errores.length) fallas = [...fallas, ...r.errores.map((e) => ({ fila: desde + e.fila, mensaje: e.mensaje }))]
        hechas = Math.min(desde + MaximoFilas, lotes.length)
      }
    } catch (e) {
      error = `${comoError(e).message} Se cargaron ${entero(hechas)} de ${entero(total)} filas. Puedes importar el mismo archivo otra vez: no se duplica nada.`
    }
    estado = 'listo'
  }
  const bajarFallas = () => descargar('filas-con-error.csv', [['Error', ...titulos], ...fallas.map((f) => [f.mensaje, ...filas[f.fila]!])])
  const bajarModelo = () => descargar('modelo-productos.csv', [DATOS.map((d) => d.texto), ['Café molido 250 g', 'CAF-250', '7770000000011', 'Café y té', 'u', '38,50', '24', '80', '20']])

  // Fotos: el nombre de cada archivo es el SKU o el código de barras.
  let carpeta = $state<HTMLInputElement>()!
  let sueltas = $state<HTMLInputElement>()!
  let fotos = $state<{ estado: 'enviando' | 'listo'; hechas: number; total: number; subidas: number; sinProducto: string[]; malas: string[]; yaTenian: number } | null>(null)
  let reemplazar = $state<string[]>([])
  async function subirFotos(lista: FileList | null) {
    const archivos = [...(lista ?? [])].filter((f) => /\.(jpe?g|png|webp|gif|avif)$/i.test(f.name))
    error = ''
    if (archivos.length === 0) return void (error = 'Ahí no hay fotos. Usa JPG, PNG o WebP.')
    fotos = { estado: 'enviando', hechas: 0, total: archivos.length, subidas: 0, sinProducto: [], malas: [], yaTenian: 0 }
    const f = fotos
    const sku = (a: File) => a.name.replace(/\.[^.]+$/, '').trim()
    try {
      for (let i = 0; i < archivos.length && !salir; i += MaximoFilas) {
        const lote = archivos.slice(i, i + MaximoFilas)
        const hay = new Map((await insistir(() => m.api.post<PorSKU[]>('/articulos/skus', [...new Set(lote.map(sku))]))).map((p) => [p.sku, p]))
        const cola = [...lote]
        // De a tres: rápido sin ocupar todo el servidor.
        await Promise.all([1, 2, 3].map(async () => {
          for (let a = cola.shift(); a && !salir; a = cola.shift()) {
            const p = hay.get(sku(a))
            if (!p) f.sinProducto.push(a.name)
            else if (p.tiene_imagen && !reemplazar.length) f.yaTenian++
            else {
              const chica = await achicar(a)
              if (!chica) f.malas.push(a.name)
              else {
                await insistir(() => m.api.subir(`/articulos/${p.id}/imagen`, chica))
                f.subidas++
              }
            }
            f.hechas++
          }
        }))
      }
    } catch (e) {
      error = `${comoError(e).message} Puedes volver a elegir la misma carpeta: sigue con las que faltan.`
    }
    f.estado = 'listo'
    fotos = { ...f }
  }
  const ocupado = $derived(enviando || fotos?.estado === 'enviando')
</script>

<svelte:window onbeforeunload={(e) => { if (ocupado) e.preventDefault() }} />
<Cabecera titulo="Importar" />
{#if !ocupado}<Pestanas etiqueta="Qué importar" bind:valor={parte} opciones={[{ id: 'productos', texto: 'Productos' }, { id: 'fotos', texto: 'Fotos' }]} />{/if}
{#if error}<div class="aviso"><Aviso tipo="error">{error}</Aviso></div>{/if}

{#if parte === 'productos'}
  {#if estado === 'elegir'}
    <div class="angosto">
      {#if leyendo}<Aviso>Leyendo el archivo…</Aviso>{:else}
        <Archivo etiqueta="Tu lista de productos" bind:archivo tipos={['.xlsx', '.csv']} maximoMB={60} ayuda="Excel (.xlsx) o CSV, hasta 100.000 productos. Sirve el que ya tienes: reconocemos las columnas." />
        <p>¿No tienes una lista? <button type="button" class="enlace" onclick={bajarModelo}>Descarga un modelo</button> y complétalo.</p>
      {/if}
    </div>
  {:else if estado === 'revisar'}
    <p>Encontramos <strong>{entero(filas.length)}</strong> {filas.length === 1 ? 'producto' : 'productos'}. Revisa a qué corresponde cada columna.</p>
    <div class="columnas">
      {#each titulos as t, i (i)}
        {#if t !== '' || filas.slice(0, 20).some((f) => (f[i] ?? '') !== '')}
          <label>
            <span>{t === '' ? `Columna ${i + 1}` : t}<small>{filas.slice(0, 20).map((f) => f[i]).find((c) => c !== undefined && c !== '') ?? 'vacía'}</small></span>
            <select value={columnas[i]} onchange={(e) => usar(i, e.currentTarget.value as Dato | '')}>
              <option value="">No importar</option>
              {#each DATOS as d (d.id)}<option value={d.id}>{d.texto}</option>{/each}
            </select>
          </label>
        {/if}
      {/each}
    </div>
    {#if usados.length > 0}
      <Panel titulo="Así van a quedar" detalle="Los primeros {Math.min(5, filas.length)}">
        <div class="muestra">
          <table>
            <thead><tr>{#each usados as d (d.id)}<th class={{ numero: d.decimales !== undefined }}>{d.texto}</th>{/each}</tr></thead>
            <tbody>{#each muestra as f, i (i)}<tr>{#each usados as d (d.id)}<td class={{ numero: d.decimales !== undefined }}>{f[d.id] ?? ''}</td>{/each}</tr>{/each}</tbody>
          </table>
        </div>
      </Panel>
    {/if}
    <Opciones titulo="Si un producto ya existe" bind:elegidas={actualizar} opciones={[{ id: 'si', texto: 'Actualizar sus datos' }]} />
    <p class="detalle">Se reconoce por su SKU, su código de barras o su nombre. Su existencia no cambia. Sin marcar, se deja como está.</p>
    {#if !sinNombre && !columnas.includes('precio') && !actualizar.length}<Aviso>Ninguna columna es el precio de venta. Los productos quedarán en 0.</Aviso>{/if}
    {#if sinNombre}<Aviso>Elige qué columna es el nombre del producto.</Aviso>{/if}
    <div class="botones">
      <Boton tono="principal" disabled={sinNombre} onclick={importar}>Importar {entero(filas.length)}</Boton>
      <Boton onclick={() => { estado = 'elegir'; error = '' }}>Elegir otro archivo</Boton>
    </div>
  {:else}
    <div class="angosto">
      <Progreso etiqueta={enviando ? 'Importando. No cierres esta pantalla' : 'Terminado'} valor={hechas} maximo={total} texto="{entero(hechas)} de {entero(total)}" />
      <ul>
        <li><strong>{entero(resultado.creados)}</strong> creados</li>
        {#if resultado.actualizados}<li><strong>{entero(resultado.actualizados)}</strong> actualizados</li>{/if}
        {#if resultado.omitidos}<li><strong>{entero(resultado.omitidos)}</strong> ya existían y se dejaron igual</li>{/if}
        {#if fallas.length}<li><strong>{entero(fallas.length)}</strong> con error</li>{/if}
      </ul>
      {#if fallas.length > 0 && !enviando}
        <Panel titulo="Filas con error" detalle="Las demás ya se cargaron">
          {#snippet acciones()}<Boton onclick={bajarFallas}>Descargar para corregir</Boton>{/snippet}
          <ul>{#each fallas.slice(0, 10) as f (f.fila)}<li>Fila {entero(numeroDeFila.get(filas[f.fila]!) ?? 0)}: {f.mensaje}</li>{/each}</ul>
          {#if fallas.length > 10}<p>Y {entero(fallas.length - 10)} más en la descarga.</p>{/if}
        </Panel>
      {/if}
      {#if !enviando}
        <div class="botones">
          <Boton tono="principal" href={m.enlace('/productos')}>Ver productos</Boton>
          <Boton onclick={() => { estado = 'elegir'; error = '' }}>Importar otro archivo</Boton>
        </div>
      {/if}
    </div>
  {/if}
{:else}
  <div class="angosto">
    {#if !fotos || fotos.estado === 'listo'}
      <p>Nombra cada foto con el SKU o el código de barras de su producto, como <strong>CAF-250.jpg</strong>. Se achican antes de subir, así que no importa su tamaño.</p>
      <Opciones titulo="Si un producto ya tiene foto" bind:elegidas={reemplazar} opciones={[{ id: 'si', texto: 'Reemplazarla' }]} />
      <div class="botones">
        <Boton tono="principal" onclick={() => sueltas.click()}>Elegir fotos</Boton>
        <Boton onclick={() => carpeta.click()}>Elegir una carpeta</Boton>
      </div>
    {/if}
    {#if fotos}
      <Progreso etiqueta={fotos.estado === 'enviando' ? 'Subiendo. No cierres esta pantalla' : 'Terminado'} valor={fotos.hechas} maximo={fotos.total} texto="{entero(fotos.hechas)} de {entero(fotos.total)}" />
      {#if fotos.estado === 'listo'}
        <ul>
          <li><strong>{entero(fotos.subidas)}</strong> subidas</li>
          {#if fotos.yaTenian}<li><strong>{entero(fotos.yaTenian)}</strong> ya tenían foto</li>{/if}
          {#if fotos.sinProducto.length}<li><strong>{entero(fotos.sinProducto.length)}</strong> sin un producto con ese código: {fotos.sinProducto.slice(0, 5).join(', ')}{fotos.sinProducto.length > 5 ? '…' : ''}</li>{/if}
          {#if fotos.malas.length}<li><strong>{entero(fotos.malas.length)}</strong> no se pudieron abrir: {fotos.malas.slice(0, 5).join(', ')}</li>{/if}
        </ul>
      {/if}
    {/if}
    <input bind:this={sueltas} type="file" accept="image/*" multiple hidden onchange={() => { subirFotos(sueltas.files).finally(() => (sueltas.value = '')) }} />
    <input bind:this={carpeta} type="file" webkitdirectory multiple hidden onchange={() => { subirFotos(carpeta.files).finally(() => (carpeta.value = '')) }} />
  </div>
{/if}

<style>
  .aviso { margin-bottom: var(--e4); }
  .angosto { display: grid; gap: var(--e4); max-width: 40rem; }
  p { margin: 0; }
  ul { margin: 0; padding-left: 1.25rem; }
  .enlace { padding: 0; border: 0; background: none; color: var(--acento); text-decoration: underline; cursor: pointer; }
  .columnas { display: grid; grid-template-columns: repeat(auto-fill, minmax(15rem, 1fr)); gap: var(--e3) var(--e4); margin: var(--e4) 0; }
  label { display: grid; gap: var(--e1); min-width: 0; }
  label span { overflow: hidden; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
  small { display: block; overflow: hidden; color: var(--texto-suave); font-weight: 400; text-overflow: ellipsis; }
  select { width: 100%; min-height: var(--control); padding: 0 var(--e3); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); }
  .detalle { margin: var(--e2) 0 var(--e4); color: var(--texto-suave); }
  .muestra { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; }
  th, td { padding: var(--e2) var(--e3); border-bottom: 1px solid var(--borde); text-align: left; white-space: nowrap; }
  th { color: var(--texto-suave); font-size: 0.8125rem; font-weight: 600; }
  .numero { text-align: right; font-variant-numeric: tabular-nums; }
  .botones { display: flex; flex-wrap: wrap; gap: var(--e2); }
  .columnas ~ :global(fieldset), .columnas ~ .botones { margin-top: var(--e4); }
</style>
