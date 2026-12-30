<!-- Copia de la historia clínica, para entregarla o derivar al paciente. -->
<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, comoError, escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { pedirBase, type Base } from './base.ts'
  import Hoja from './Hoja.svelte'
  import Odontograma from './Odontograma.svelte'
  import { denticionDe } from './comun.ts'
  import type { Clinica, Paciente } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
  let base = $state.raw<Base>()
  let p = $state.raw<Paciente>()
  let c = $state.raw<Clinica>()
  let error = $state('')
  // svelte-ignore state_referenced_locally
  const ruta = `/pacientes/${m.params.id}`
  // svelte-ignore state_referenced_locally
  Promise.all([pedirBase(m), m.api.get<Paciente>(ruta), m.api.get<Clinica>(`${ruta}/clinica`)]).then((r) => { [base, p, c] = r }, (e) => (error = comoError(e).message))
  const atenciones = $derived((c?.evoluciones ?? []).filter((e) => !e.anulada_en).toReversed())
  const datos = $derived(!p || !c ? [] : [['Paciente', p.nombre], ['Documento', p.documento], ['Nacimiento', p.nacimiento && `${escribirFecha(p.nacimiento)} (${p.edad} años)`], ['Teléfono', p.telefono], ['Responsable', p.responsable],
    ['Alergias', c.antecedentes.alergias || (c.antecedentes.revisado ? 'Ninguna conocida' : 'Sin registrar')], ['Condiciones', c.antecedentes.condiciones.join(', ')], ['Medicamentos', c.antecedentes.medicamentos], ['Observaciones', c.antecedentes.observaciones]].filter(([, v]) => v))
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>{/if}
{#if !base || !p || !c}
  {#if !error}<Cargando />{/if}
{:else}
  <Cabecera titulo="Historia clínica"><Boton tono="principal" onclick={() => print()}>Imprimir o PDF</Boton><Boton href={m.enlace(ruta)}>Volver a la ficha</Boton></Cabecera>
  <Hoja empresa={m.empresa.nombre} ajustes={base.ajustes} titulo="Historia clínica" fecha={escribirFecha(base.hoy)} firmas={['Especialista, firma y matrícula']}>
    <dl>{#each datos as [n, v] (n)}<dt>{n}</dt><dd>{v}</dd>{/each}</dl>
    {#if c.hallazgos.length > 0}<h2>Odontograma actual</h2><Odontograma hallazgos={c.hallazgos} marcas={base.marcas} denticion={denticionDe(p.edad, c.hallazgos)} />{/if}
    <h2>Atenciones</h2>
    {#each atenciones as e (e.id)}
      <section><strong>{escribirFecha(e.fecha)}</strong>, {base.especialistas.find((x) => x.id === e.especialista_id)?.nombre}
        {#if e.hecho.length > 0}<p>{e.hecho.join('; ')}</p>{/if}{#if e.nota}<p>{e.nota}</p>{/if}{#if e.indicaciones}<p>Indicaciones: {e.indicaciones}</p>{/if}</section>
    {:else}<p>Sin atenciones registradas.</p>{/each}
  </Hoja>
{/if}

<style>
  dl { display: grid; grid-template-columns: 9rem 1fr; gap: var(--e1) var(--e4); margin: 0; }
  dt { color: var(--texto-suave); }
  dd { margin: 0; overflow-wrap: anywhere; }
  h2 { margin: var(--e5) 0 var(--e2); font-size: 1rem; }
  section { padding: var(--e2) 0; border-top: 1px solid var(--borde); break-inside: avoid; }
  p { margin: var(--e1) 0 0; white-space: pre-wrap; overflow-wrap: anywhere; }
</style>
