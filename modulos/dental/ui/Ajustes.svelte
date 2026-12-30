<!-- Consultorio, especialistas y tratamientos. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Campo, Cargando, Estado, Formulario, Opciones, Pestanas, Seleccion, Tabla, Vacio, Ventana, comoError, crearFormulario, largo, notificar, numero, patron, requerido, type ContextoModulo } from '@plataforma/ui'
  import { deHora, dinero, hora, olvidarBase, pedirBase } from './comun.ts'
  import type { Base, Especialista, Tratamiento } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()

  let base = $state.raw<Base>()
  let error = $state('')
  let parte = $state('consultorio')
  let ventana = $state<'' | 'especialista' | 'tratamiento'>('')
  let id = $state('')

  // Horarios de América. Se propone el del navegador, sin pedir la ubicación.
  const propia = Intl.DateTimeFormat().resolvedOptions().timeZone
  const ZONAS = $derived([...new Set([base?.ajustes.zona, propia, ...Intl.supportedValuesOf('timeZone').filter((z) => z.startsWith('America/'))])].filter((z) => z && z !== 'UTC').map((z) => ({ id: z!, texto: z!.replace('America/', '').replaceAll('_', ' ').replace('/', ', ') })))

  async function traer() {
    olvidarBase()
    try {
      const b = await pedirBase(m)
      const a = b.ajustes
      c.valores = { moneda: a.moneda, codigo_pais: a.codigo_pais, zona: a.guardado || !propia.startsWith('America/') ? a.zona : propia, abre: hora(a.abre), cierra: hora(Math.min(a.cierra, 1439)), telefono: a.telefono, direccion: a.direccion, especialidades: [...a.especialidades], sillones: a.sillones ? String(a.sillones) : '' }
      base = b
    } catch (e) {
      error = comoError(e).message
    }
  }
  const c = crearFormulario({ moneda: '', codigo_pais: '', zona: '', abre: '', cierra: '', telefono: '', direccion: '', especialidades: [] as string[], sillones: '' }, {
    moneda: [requerido(), largo(1, 5)], codigo_pais: [requerido(), patron(/^\d{1,4}$/, 'Escribe solo números. Ejemplo: 591')], zona: [requerido()], abre: [requerido()],
    cierra: [requerido(), (v, t) => (deHora(String(v)) > deHora(String(t.abre)) ? '' : 'Debe cerrar después de abrir.')], telefono: [largo(0, 40)], direccion: [largo(0, 200)], especialidades: [requerido('Elige al menos una.')], sillones: [numero({ min: 0, max: 100, decimales: 0 })],
  }, async (d) => {
    await m.api.put('/ajustes', { ...d, sillones: Number(d.sillones || 0), abre: deHora(d.abre), cierra: d.cierra === '23:59' ? 1440 : deHora(d.cierra), guardado: true })
    notificar('Ajustes guardados')
    await traer()
    if (base!.especialistas.length === 0) parte = 'especialistas'
  })
  const COLORES = ['Azul', 'Naranja', 'Turquesa', 'Amarillo', 'Rosado', 'Verde', 'Morado', 'Rojo'].map((texto, i) => ({ id: String(i + 1), texto }))
  const e = crearFormulario({ nombre: '', especialidad: '', matricula: '', color: '1', comision: '0', activo: ['si'] }, {
    nombre: [requerido(), largo(1, 120)], especialidad: [largo(0, 80)], matricula: [largo(0, 40)], comision: [numero({ min: 0, max: 100 })],
  }, async (d) => guardar('/especialistas', { ...d, color: Number(d.color), activo: d.activo.length > 0 }))
  const t = crearFormulario({ nombre: '', categoria: '', precio: '', minutos: '30', opciones: ['activo'], atiende: '', deja: '' }, {
    nombre: [requerido(), largo(1, 120)], categoria: [largo(0, 60)], precio: [requerido('Escribe el precio.'), numero({ min: 0 })], minutos: [requerido(), numero({ min: 5, max: 480, decimales: 0 })],
  }, async (d) => {
    const pieza = d.opciones.includes('pieza')
    await guardar('/tratamientos', { nombre: d.nombre, categoria: d.categoria, precio: d.precio, minutos: Number(d.minutos), por_pieza: pieza, activo: d.opciones.includes('activo'), atiende: pieza ? d.atiende : '', deja: pieza ? d.deja : '' })
  })
  async function guardar(ruta: string, datos: unknown) {
    await (id ? m.api.put(`${ruta}/${id}`, datos) : m.api.post(ruta, datos))
    ventana = ''
    notificar('Guardado')
    await traer()
  }
  traer()

  function editarEspecialista(x?: Especialista) {
    id = x?.id ?? ''
    e.reiniciar(x ? { nombre: x.nombre, especialidad: x.especialidad, matricula: x.matricula, color: String(x.color), comision: String(Number(x.comision)), activo: x.activo ? ['si'] : [] }
      : { nombre: '', especialidad: '', matricula: '', color: String((base!.especialistas.length % 8) + 1), comision: '0', activo: ['si'] })
    ventana = 'especialista'
  }
  function editarTratamiento(x?: Tratamiento) {
    id = x?.id ?? ''
    t.reiniciar(x ? { nombre: x.nombre, categoria: x.categoria, precio: x.precio, minutos: String(x.minutos), opciones: [...(x.activo ? ['activo'] : []), ...(x.por_pieza ? ['pieza'] : [])], atiende: x.atiende, deja: x.deja }
      : { nombre: '', categoria: '', precio: '', minutos: '30', opciones: ['activo'], atiende: '', deja: '' })
    ventana = 'tratamiento'
  }
  async function habituales() {
    try {
      await m.api.post('/tratamientos/habituales', {})
      notificar('Tratamientos agregados. Ponles su precio.')
      await traer()
    } catch (x) { error = comoError(x).message }
  }
  const sinPrecio = $derived(base?.tratamientos.filter((x) => x.activo && Number(x.precio) === 0).length ?? 0)
  const marcas = (pendiente: boolean) => (base?.marcas ?? []).filter((x) => x.pendiente === pendiente).map((x) => ({ id: x.id, texto: x.nombre }))
</script>

<Cabecera titulo="Ajustes" accion={parte === 'especialistas' ? { texto: 'Nuevo especialista', onclick: () => editarEspecialista() } : parte === 'tratamientos' ? { texto: 'Nuevo tratamiento', onclick: () => editarTratamiento() } : undefined}>
  {#if parte === 'tratamientos' && base}<Boton onclick={habituales}>Agregar los habituales</Boton>{/if}
</Cabecera>
{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
<Pestanas etiqueta="Parte" bind:valor={parte} opciones={[{ id: 'consultorio', texto: 'Consultorio' }, { id: 'especialistas', texto: 'Especialistas' }, { id: 'tratamientos', texto: 'Tratamientos' }]} />

{#if !base}
  {#if !error}<Cargando />{/if}
{:else if parte === 'consultorio'}
  <Formulario f={c}>
    <Opciones titulo="Especialidades que atiende" opciones={base.especialidades.map((x) => ({ id: x.id, texto: x.nombre }))} bind:elegidas={c.valores.especialidades} error={c.errores.especialidades} />
    {#each base.especialidades.filter((x) => x.aviso && c.valores.especialidades.includes(x.id)) as x (x.id)}<Aviso>{x.nombre}: {x.aviso}</Aviso>{/each}
    <Campo etiqueta="Sillones o salas" inputmode="numeric" autocomplete="off" bind:valor={c.valores.sillones} error={c.errores.sillones} ayuda="Cuántos pacientes se atienden a la vez. La agenda no dejará pasar de ese número. Vacío: no se controla." />
    <Campo etiqueta="Abre" obligatorio type="time" bind:valor={c.valores.abre} error={c.errores.abre} />
    <Campo etiqueta="Cierra" obligatorio type="time" bind:valor={c.valores.cierra} error={c.errores.cierra} />
    <Campo etiqueta="Moneda" obligatorio bind:valor={c.valores.moneda} error={c.errores.moneda} ayuda="Como se escribe junto al monto: Bs, S/, $." />
    <Campo etiqueta="Código de país para WhatsApp" obligatorio inputmode="numeric" bind:valor={c.valores.codigo_pais} error={c.errores.codigo_pais} ayuda="Bolivia 591, Perú 51, México 52." />
    <Seleccion etiqueta="Zona horaria" obligatorio opciones={ZONAS} bind:valor={c.valores.zona} error={c.errores.zona} />
    <Campo etiqueta="Teléfono" type="tel" bind:valor={c.valores.telefono} error={c.errores.telefono} ayuda="Sale en presupuestos y recibos." />
    <Campo etiqueta="Dirección" bind:valor={c.valores.direccion} error={c.errores.direccion} />
  </Formulario>
{:else if parte === 'especialistas'}
  {#if base.especialistas.length === 0}<Vacio titulo="Agrega a quienes atienden" detalle="Cada uno tiene su columna en la agenda y su comisión en los reportes." icono="personas" />{:else}
    <Tabla acciones={false} columnas={['Nombre', 'Especialidad', 'Matrícula', 'Estado', { texto: 'Comisión', numero: true }]}>
      {#each base.especialistas as x (x.id)}
        <tr><td><i style:background="var(--serie-{x.color})"></i><button type="button" onclick={() => editarEspecialista(x)}>{x.nombre}</button></td><td>{x.especialidad}</td><td>{x.matricula}</td><td><Estado tipo={x.activo ? 'bien' : 'inactivo'}>{x.activo ? 'Activo' : 'Ya no atiende'}</Estado></td><td class="numero fin">{Number(x.comision)} %</td></tr>
      {/each}
    </Tabla>
  {/if}
{:else}
  {#if sinPrecio > 0}<Aviso>{sinPrecio === 1 ? 'Hay un tratamiento sin precio.' : `Hay ${sinPrecio} tratamientos sin precio.`} Toca su nombre para ponerlo.</Aviso>{/if}
  {#if base.tratamientos.length === 0}<Vacio titulo="Todavía no hay tratamientos" detalle="Usa «Agregar los habituales» para empezar con una lista común y solo pon los precios." />{:else}
    <Tabla acciones={false} columnas={['Tratamiento', 'Categoría', 'Duración', 'Estado', { texto: 'Precio', numero: true }]}>
      {#each base.tratamientos as x (x.id)}
        <tr><td><button type="button" onclick={() => editarTratamiento(x)}>{x.nombre}</button></td><td>{x.categoria}</td><td>{x.minutos} min</td><td>{#if !x.activo}<Estado tipo="inactivo">Inactivo</Estado>{:else}Activo{/if}</td><td class="numero fin">{dinero(x.precio, base.ajustes.moneda)}</td></tr>
      {/each}
    </Tabla>
  {/if}
{/if}

{#if ventana === 'especialista'}
  <Ventana titulo={id ? 'Modificar especialista' : 'Nuevo especialista'} accion="Guardar" f={e} alCerrar={() => (ventana = '')}>
    <Campo etiqueta="Nombre" obligatorio ayuda="Como lo verán los pacientes: Dra. Ana Salinas." autocomplete="off" bind:valor={e.valores.nombre} error={e.errores.nombre} />
    <Campo etiqueta="Especialidad" autocomplete="off" bind:valor={e.valores.especialidad} error={e.errores.especialidad} />
    <Campo etiqueta="Matrícula profesional" autocomplete="off" bind:valor={e.valores.matricula} error={e.errores.matricula} />
    <Campo etiqueta="Comisión (%)" inputmode="decimal" autocomplete="off" bind:valor={e.valores.comision} error={e.errores.comision} />
    <Seleccion etiqueta="Color en la agenda" opciones={COLORES} bind:valor={e.valores.color} error={e.errores.color} />
    <Opciones titulo="Estado" opciones={[{ id: 'si', texto: 'Atiende actualmente' }]} bind:elegidas={e.valores.activo} />
  </Ventana>
{:else if ventana === 'tratamiento'}
  <Ventana titulo={id ? 'Modificar tratamiento' : 'Nuevo tratamiento'} accion="Guardar" f={t} alCerrar={() => (ventana = '')}>
    <Campo etiqueta="Nombre" obligatorio autocomplete="off" bind:valor={t.valores.nombre} error={t.errores.nombre} />
    <Campo etiqueta="Precio" obligatorio prefijo={base!.ajustes.moneda} inputmode="decimal" autocomplete="off" bind:valor={t.valores.precio} error={t.errores.precio} />
    <Campo etiqueta="Duración en minutos" obligatorio inputmode="numeric" autocomplete="off" bind:valor={t.valores.minutos} error={t.errores.minutos} />
    <Campo etiqueta="Categoría" autocomplete="off" bind:valor={t.valores.categoria} error={t.errores.categoria} />
    <Opciones titulo="Opciones" opciones={[{ id: 'activo', texto: 'Se ofrece actualmente' }, { id: 'pieza', texto: 'Se hace en una pieza dental' }]} bind:elegidas={t.valores.opciones} />
    {#if t.valores.opciones.includes('pieza')}
      <Seleccion etiqueta="Resuelve en el odontograma" vacio="Nada" opciones={marcas(true)} bind:valor={t.valores.atiende} error={t.errores.atiende} />
      <Seleccion etiqueta="Deja marcado" vacio="Nada" opciones={marcas(false)} bind:valor={t.valores.deja} error={t.errores.deja} />
    {/if}
  </Ventana>
{/if}

<style>
  i { display: inline-block; width: 0.625rem; height: 0.625rem; margin-right: var(--e2); border-radius: 50%; }
  td button { min-height: 1.75rem; padding: 0; border: 0; background: none; color: var(--acento); font-weight: 550; text-align: left; cursor: pointer; }
  td button:hover { text-decoration: underline; }
</style>
