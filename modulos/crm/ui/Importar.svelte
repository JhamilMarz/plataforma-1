<!-- Traer clientes desde Excel, Google o el teléfono. Se lee en el navegador y
     se revisa antes de guardar. -->
<script lang="ts">
  import { Archivo, Aviso, Boton, Cabecera, Progreso, Tabla, comoError, type ContextoModulo } from '@plataforma/ui'
  import { decodificar, interpretar, leerCsv, type Lectura } from './importar.ts'
  import type { ErrorFila, Importado } from './tipos.gen.ts'

  let { m }: { m: ContextoModulo } = $props()
  const POR_ENVIO = 200 // lo que admite el servidor
  const MAXIMO = 5000

  let archivo = $state<File | null>(null)
  let leido = $state.raw<Lectura | null>(null)
  let error = $state('')
  let hechos = $state(-1) // -1: sin empezar
  let total = $state.raw<Importado | null>(null)

  $effect(() => {
    const a = archivo
    leido = total = null
    error = ''
    hechos = -1
    if (!a) return
    let vigente = true
    a.arrayBuffer().then((d) => {
      if (!vigente) return
      const l = interpretar(leerCsv(decodificar(d)))
      if (l.contactos.length === 0) error = 'El archivo no tiene clientes. Revisa que cada fila tenga un nombre.'
      else if (l.contactos.length > MAXIMO) error = `Tiene ${l.contactos.length} clientes. Divídelo en archivos de hasta ${MAXIMO}.`
      else leido = l
    }, () => { if (vigente) error = 'No se pudo leer el archivo. Elígelo otra vez.' })
    return () => { vigente = false }
  })

  async function importar(l: Lectura) {
    error = ''
    hechos = 0
    const suma: Importado = { creados: 0, repetidos: 0, errores: [] as ErrorFila[] }
    try {
      for (let i = 0; i < l.contactos.length; i += POR_ENVIO) {
        const r = await m.api.post<Importado>('/contactos/importar', { contactos: l.contactos.slice(i, i + POR_ENVIO) })
        suma.creados += r.creados
        suma.repetidos += r.repetidos
        suma.errores.push(...r.errores.map((e) => ({ ...e, fila: l.filas[i + e.fila]! })))
        hechos = Math.min(i + POR_ENVIO, l.contactos.length)
      }
      total = suma
    } catch (e) {
      error = `${comoError(e).message} Se agregaron ${suma.creados}. Puedes volver a intentarlo: los que ya entraron no se repiten.`
      hechos = -1
    }
  }
  const clientes = (n: number) => `${n} ${n === 1 ? 'cliente' : 'clientes'}`
</script>

<Cabecera titulo="Importar clientes" />
<div class="todo">
  {#if total}
    <Aviso>Se {total.creados === 1 ? 'agregó' : 'agregaron'} {clientes(total.creados)}.{total.repetidos ? ` ${total.repetidos} ya ${total.repetidos === 1 ? 'estaba' : 'estaban'} y no se ${total.repetidos === 1 ? 'repitió' : 'repitieron'}.` : ''}</Aviso>
    {#if total.errores.length}
      <Aviso tipo="error">{total.errores.length} {total.errores.length === 1 ? 'fila no entró. Corrígela' : 'filas no entraron. Corrígelas'} en el archivo y vuelve a importarlo: los demás no se repiten.</Aviso>
      <ul>{#each total.errores.slice(0, 50) as e (e.fila)}<li>Fila {e.fila}: {e.mensaje}</li>{/each}</ul>
    {/if}
    <div class="botones"><Boton tono="principal" href={m.enlace('/clientes')}>Ver los clientes</Boton><Boton onclick={() => (archivo = null)}>Importar otro archivo</Boton></div>
  {:else}
    <p>En Excel elige «Guardar como» y el tipo CSV. En Google Contactos, «Exportar» y «CSV de Google». Sirven las columnas nombre, teléfono, correo, empresa, cargo y notas, en cualquier orden.</p>
    <Archivo etiqueta="Archivo CSV" tipos={['.csv', '.txt']} bind:archivo />
    {#if error}<Aviso tipo="error">{error}</Aviso>{/if}
    {#if leido}
      {const l = $derived(leido)}
      {#if !l.conTitulos}<Aviso>El archivo no tiene títulos, así que se tomó este orden: nombre, teléfono, correo y empresa. Revisa que esté bien.</Aviso>{/if}
      <Tabla acciones={false} columnas={['Nombre', 'Teléfono', 'Correo', 'Empresa']}>
        {#each l.contactos.slice(0, 5) as c, i (i)}<tr><td>{c.nombre}</td><td>{c.telefono}</td><td>{c.correo}</td><td>{c.empresa}</td></tr>{/each}
      </Tabla>
      {#if l.contactos.length > 5}<p>Y {l.contactos.length - 5} más.</p>{/if}
      {#if hechos >= 0}<Progreso etiqueta="Importando" valor={hechos} maximo={l.contactos.length} texto="{hechos} de {l.contactos.length}" />
      {:else}<div class="botones"><Boton tono="principal" onclick={() => importar(l)}>Importar {clientes(l.contactos.length)}</Boton><Boton href={m.enlace('/clientes')}>Cancelar</Boton></div>{/if}
    {/if}
  {/if}
</div>

<style>
  .todo { display: grid; gap: var(--e4); max-width: 48rem; }
  .botones { display: flex; flex-wrap: wrap; gap: var(--e2); }
  p, ul { margin: 0; color: var(--texto-suave); }
</style>
