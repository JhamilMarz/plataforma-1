<script lang="ts">
  import { Aviso, Paginador, Tabla, crearLista, escribirFecha, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import { mirada, usarBase } from './base.svelte.ts'
  import { dinero, espero } from './formato.ts'
  import type { Oportunidad } from './tipos.gen.ts'

  let { m, estado, busca }: { m: ContextoModulo; estado: string; busca: string } = $props()
  const base = usarBase(() => m)
  const lista = crearLista((c) => m.api.get<Pagina<Oportunidad>>('/oportunidades', c), {
    filtros: () => ({ q: busca, estado, responsable: mirada.quien }),
    contar: async (f) => (await m.api.get<{ total: number }>('/oportunidades/total', f)).total,
  })
  const propias = $derived(estado === 'abierta' ? ['Etapa', 'Cierre previsto'] : estado === 'espera' ? ['Etapa', 'Espera hace'] : estado === 'perdida' ? ['Motivo', 'Cerrada'] : ['Cerrada'])
  const columnas = $derived(['Venta', 'Cliente', ...propias, 'Responsable', { texto: 'Monto', numero: true }])
</script>

{#if lista.error}<Aviso tipo="error">{lista.error}</Aviso>{/if}
{#if lista.items.length > 0}
  <Tabla acciones={false} {columnas}>
    {#each lista.items as o (o.id)}
      <tr>
        <td><a href={m.enlace(`/ventas/${o.id}`)}>{o.titulo}</a></td>
        <td>{o.contacto}</td>
        {#if estado === 'abierta'}<td>{o.etapa}</td><td>{escribirFecha(o.cierre_previsto ?? '')}</td>
        {:else if estado === 'espera'}<td>{o.etapa}</td><td>{o.espera_desde ? espero(o.espera_desde) : ''}</td>
        {:else if estado === 'perdida'}<td>{o.motivo}</td><td>{escribirFecha(o.cerrada_el ?? '')}</td>
        {:else}<td>{escribirFecha(o.cerrada_el ?? '')}</td>{/if}
        <td>{o.responsable_nombre}</td>
        <td class="numero fin">{dinero(o.monto, base.moneda)}</td>
      </tr>
    {/each}
  </Tabla>
  <Paginador {lista} />
{:else if !lista.cargando && !lista.error}
  <Aviso>{busca ? `Ninguna venta coincide con «${busca}».` : estado === 'espera' ? 'Nadie espera respuesta.' : 'No hay ventas aquí.'}</Aviso>
{/if}
