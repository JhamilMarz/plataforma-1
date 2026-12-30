<!-- Lo que se imprime de una venta o compra. No se ve en pantalla. -->
<script lang="ts">
  import { escribirFecha, type ContextoModulo } from '@plataforma/ui'
  import { imprimir } from './archivos.ts'
  import { dinero } from './dinero.ts'
  import { cantidad } from './numeros.ts'
  import { TIPOS, numeroDe, type Tipo } from './textos.ts'
  import type { Orden } from './tipos.gen.ts'
  let { m, tipo, o }: { m: ContextoModulo; tipo: Tipo; o: Orden } = $props()
  const t = $derived(TIPOS[tipo])
  const numero = $derived(numeroDe(tipo, o.numero))
  let hoja: HTMLDivElement
  export const sacar = () => imprimir(hoja, numero)
</script>

<div bind:this={hoja} hidden>
  <h1>{m.empresa.nombre}</h1>
  <h2>{o.estado === 'borrador' && tipo === 'venta' ? 'Cotización' : tipo === 'venta' ? 'Nota de venta' : 'Orden de compra'} {numero}</h2>
  <p>Fecha: {escribirFecha(o.fecha)}<br />{t.contacto}: {o.contacto || t.sinContacto}{#if o.contacto_documento} ({o.contacto_documento}){/if}</p>
  <table>
    <thead><tr><th>Producto</th><th data-numero>Cantidad</th><th data-numero>Precio</th><th data-numero>Importe</th></tr></thead>
    <tbody>
      {#each o.lineas as l (l.id)}<tr><td>{l.descripcion}</td><td data-numero>{cantidad(l.cantidad)} {l.unidad}</td><td data-numero>{dinero(m.empresa, l.precio)}</td><td data-numero>{dinero(m.empresa, l.importe)}</td></tr>{/each}
      {#if Number(o.descuento)}<tr><td>Descuento</td><td></td><td></td><td data-numero>−{dinero(m.empresa, o.descuento)}</td></tr>{/if}
      <tr><td><strong>Total</strong></td><td></td><td></td><td data-numero><strong>{dinero(m.empresa, o.total)}</strong></td></tr>
      {#if o.estado !== 'borrador' && Number(o.saldo) > 0}
        <tr><td>Pagado</td><td></td><td></td><td data-numero>{dinero(m.empresa, o.pagado)}</td></tr>
        <tr><td><strong>Falta pagar</strong></td><td></td><td></td><td data-numero><strong>{dinero(m.empresa, o.saldo)}</strong></td></tr>
      {/if}
    </tbody>
  </table>
  {#if o.nota}<p>{o.nota}</p>{/if}
  <p><small>Documento interno, sin valor fiscal.</small></p>
</div>
