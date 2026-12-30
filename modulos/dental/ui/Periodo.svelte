<!-- Elegir un periodo con un toque, o con dos fechas. -->
<script lang="ts">
  import { Fecha, Pestanas, sumarDias, sumarMeses } from '@plataforma/ui'
  let { hoy, desde = $bindable(), hasta = $bindable() }: { hoy: string; desde: string; hasta: string } = $props()
  let cual = $state('mes')
  const inicio = $derived(`${hoy.slice(0, 7)}-01`)
  $effect(() => {
    if (cual === 'hoy') [desde, hasta] = [hoy, hoy]
    else if (cual === 'mes') [desde, hasta] = [inicio, hoy]
    else if (cual === 'anterior') [desde, hasta] = [sumarMeses(inicio, -1), sumarDias(inicio, -1)]
    else if (cual === 'anio') [desde, hasta] = [`${hoy.slice(0, 4)}-01-01`, hoy]
  })
</script>

<Pestanas etiqueta="Periodo" bind:valor={cual} opciones={[{ id: 'hoy', texto: 'Hoy' }, { id: 'mes', texto: 'Este mes' }, { id: 'anterior', texto: 'Mes pasado' }, { id: 'anio', texto: 'Este año' }, { id: 'otro', texto: 'Elegir fechas' }]} />
{#if cual === 'otro'}<div><Fecha etiqueta="Desde" max={hasta} bind:valor={desde} /><Fecha etiqueta="Hasta" min={desde} bind:valor={hasta} /></div>{/if}

<style>div { display: grid; grid-template-columns: repeat(2, minmax(0, 14rem)); gap: var(--e3); margin-bottom: var(--e4); }</style>
