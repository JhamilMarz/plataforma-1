<!-- Radiografías, fotos y documentos de un paciente. -->
<script lang="ts">
  import { Archivo as ElegirArchivo, Aviso, Boton, Campo, Cargando, Confirmar, ErrorApi, Menu, Seleccion, Vacio, Ventana, comoError, crearFormulario, notificar, type ContextoModulo } from '@plataforma/ui'
  import { CLASES, texto } from './comun.ts'
  import type { Archivo } from './tipos.gen.ts'
  let { m, paciente }: { m: ContextoModulo; paciente: string } = $props()

  let archivos = $state.raw<Archivo[]>()
  let error = $state('')
  let subiendo = $state(false)
  let elegido = $state<File | null>(null)
  let avance = $state(0)
  let porBorrar = $state.raw<Archivo | null>(null)

  async function traer() {
    try { archivos = await m.api.get<Archivo[]>(`/pacientes/${paciente}/archivos`) } catch (e) { error = comoError(e).message }
  }
  traer()
  const f = crearFormulario({ clase: 'radiografia', pieza: '' }, { pieza: [(v) => (!v || /^[1-8][1-8]$/.test(String(v)) ? '' : 'Escribe su número, como 16.')] }, async (d) => {
    if (!elegido) throw new ErrorApi(422, 'datos_invalidos', 'Elige un archivo.')
    const q = new URLSearchParams({ nombre: elegido.name, clase: d.clase, pieza: d.pieza })
    await m.api.subir(`/pacientes/${paciente}/archivos?${q}`, elegido, (x) => (avance = x))
    subiendo = false
    notificar('Archivo guardado')
    await traer()
  })
  function abrir() {
    f.reiniciar()
    elegido = null
    avance = 0
    subiendo = true
  }
  const fecha = new Intl.DateTimeFormat('es', { day: 'numeric', month: 'short', year: 'numeric' })
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if m.puede('dental.atender')}<p><Boton onclick={abrir}>Subir archivo</Boton></p>{/if}
{#if !archivos}
  {#if !error}<Cargando />{/if}
{:else if archivos.length === 0}
  <Vacio titulo="Sin archivos" detalle="Guarda aquí radiografías, fotos, estudios y consentimientos firmados." icono="subir" />
{:else}
  <ul>
    {#each archivos as a (a.id)}
      <li>
        <a href={m.api.url(`/archivos/${a.id}`)} target="_blank" rel="noopener">
          {#if a.tipo.startsWith('image/')}<img src={m.api.url(`/archivos/${a.id}`)} alt={a.nombre} loading="lazy" />{:else}<span class="pdf">PDF</span>{/if}
        </a>
        <div><span><strong>{a.nombre}</strong><small>{texto(CLASES, a.clase)}{a.pieza ? `, pieza ${a.pieza}` : ''}, {fecha.format(new Date(a.creado_en))}</small></span>
          {#if m.puede('dental.atender')}<Menu etiqueta="Acciones de {a.nombre}" opciones={[{ texto: 'Eliminar', peligro: true, alElegir: () => (porBorrar = a) }]} />{/if}</div>
      </li>
    {/each}
  </ul>
{/if}

{#if subiendo}
  <Ventana titulo="Subir archivo" accion={f.ocupado ? `Subiendo ${Math.round(avance * 100)} %` : 'Subir'} {f} alCerrar={() => (subiendo = false)}>
    <ElegirArchivo etiqueta="Archivo" obligatorio tipos={['.jpg', '.jpeg', '.png', '.pdf']} maximoMB={15} bind:archivo={elegido} />
    <Seleccion etiqueta="Qué es" opciones={CLASES} bind:valor={f.valores.clase} error={f.errores.clase} />
    <Campo etiqueta="Pieza" inputmode="numeric" maxlength={2} ayuda="Solo si muestra una sola pieza." bind:valor={f.valores.pieza} error={f.errores.pieza} />
  </Ventana>
{/if}
{#if porBorrar}
  <Confirmar titulo="¿Eliminar este archivo?" detalle="{porBorrar.nombre} se borrará y no se podrá recuperar." accion="Eliminar"
    alConfirmar={async () => { await m.api.delete(`/archivos/${porBorrar!.id}`); porBorrar = null; await traer() }} alCerrar={() => (porBorrar = null)} />
{/if}

<style>
  ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(13rem, 1fr)); gap: var(--e4); margin: 0; padding: 0; list-style: none; }
  li { border: 1px solid var(--borde); border-radius: var(--radio); overflow: hidden; }
  a { display: grid; place-items: center; height: 9rem; background: var(--tenue); text-decoration: none; }
  img { width: 100%; height: 100%; object-fit: cover; min-height: 0; }
  .pdf { font-weight: 650; }
  div { display: flex; align-items: center; gap: var(--e2); padding: var(--e2) var(--e3); }
  div span { flex: 1; min-width: 0; display: grid; }
  strong { overflow: hidden; font-weight: 550; text-overflow: ellipsis; white-space: nowrap; }
  small { color: var(--texto-suave); }
</style>
