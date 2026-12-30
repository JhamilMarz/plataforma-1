<!-- Tratamientos de un presupuesto o de una atención: se buscan, se agregan y
     se ajustan en la misma fila. -->
<script module lang="ts">
  export interface Fila { clave: number; tratamiento_id: string; nombre: string; por_pieza: boolean; pieza: string; caras: string; precio: string }
  let ultima = 0
  export const nuevaFila = (t: { id: string; nombre: string; por_pieza: boolean; precio: string }, pieza = '', caras = ''): Fila =>
    ({ clave: ++ultima, tratamiento_id: t.id, nombre: t.nombre, por_pieza: t.por_pieza, pieza, caras, precio: t.precio })
  /** Como las espera la API. */
  export const paraEnviar = (filas: Fila[]) => filas.map((f) => ({
    tratamiento_id: f.tratamiento_id, caras: f.pieza ? f.caras.toUpperCase().trim() : '', precio: f.precio.trim(), ...(f.pieza.trim() ? { pieza: Number(f.pieza) || 0 } : {}),
  }))
</script>

<script lang="ts">
  import { Icono, SeleccionBuscable } from '@plataforma/ui'
  import { dinero } from './comun.ts'
  import type { Tratamiento } from './tipos.gen.ts'
  let { filas = $bindable(), tratamientos, moneda, etiqueta = 'Agregar tratamiento', error }: {
    filas: Fila[]
    tratamientos: Tratamiento[]
    moneda: string
    etiqueta?: string
    error?: string
  } = $props()

  let elegido = $state('')
  let veces = $state(0) // reinicia el buscador después de agregar
  const opciones = $derived(tratamientos.filter((t) => t.activo).map((t) => ({ id: t.id, texto: t.nombre, detalle: dinero(t.precio, moneda) })))
  $effect(() => {
    const t = tratamientos.find((x) => x.id === elegido)
    if (!t) return
    filas = [...filas, nuevaFila(t)]
    elegido = ''
    veces++
  })
</script>

{#if filas.length > 0}
  <ul>
    {#each filas as f, i (f.clave)}
      <li>
        <strong>{f.nombre}</strong>
        {#if f.por_pieza}
          <label>Pieza<input inputmode="numeric" maxlength="2" placeholder="16" bind:value={f.pieza} /></label>
          <label title="V vestibular, L lingual o palatina, M mesial, D distal, O oclusal">Caras<input maxlength="5" placeholder="MO" bind:value={f.caras} /></label>
        {/if}
        <label class="precio">Precio ({moneda})<input inputmode="decimal" bind:value={f.precio} /></label>
        <button type="button" aria-label="Quitar {f.nombre}" title="Quitar" onclick={() => (filas = filas.filter((_, j) => j !== i))}><Icono nombre="cerrar" medida={18} /></button>
      </li>
    {/each}
  </ul>
{/if}
{#key veces}<SeleccionBuscable {etiqueta} {opciones} bind:valor={elegido} {error} />{/key}

<style>
  ul { display: grid; gap: var(--e2); margin: 0 0 var(--e3); padding: 0; list-style: none; }
  li { position: relative; display: flex; flex-wrap: wrap; align-items: end; gap: var(--e2) var(--e3); padding: var(--e2) var(--e3); border: 1px solid var(--borde); border-radius: var(--radio); background: var(--superficie); }
  strong { flex: 1 1 12rem; align-self: center; font-weight: 550; }
  label { display: grid; color: var(--texto-suave); font-size: 0.8125rem; }
  input { width: 4rem; min-height: var(--control); padding: 0 var(--e2); border: 1px solid var(--borde-control); border-radius: var(--radio); background: var(--superficie); color: var(--texto); font-size: 0.9375rem; text-transform: uppercase; }
  .precio input { width: 6.5rem; text-align: right; font-variant-numeric: tabular-nums; }
  button { display: grid; place-items: center; width: var(--control); height: var(--control); padding: 0; border: 0; border-radius: var(--radio); background: none; cursor: pointer; }
  button:hover { background: var(--tenue); }
  @media (max-width: 599px) { strong { flex-basis: 100%; padding: var(--e2) 2.5rem var(--e2) 0; } button { position: absolute; top: var(--e1); right: var(--e1); } }
</style>
