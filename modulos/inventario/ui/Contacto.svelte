<script lang="ts">
  import { Aviso, Boton, Cabecera, Cargando, Confirmar, Detalle, Indicador, Menu, Panel, Tablero, comoError, type ContextoModulo } from '@plataforma/ui'
  import EditarContacto from './EditarContacto.svelte'
  import ListaOrdenes from './ListaOrdenes.svelte'
  import { dinero } from './numeros.ts'
  import Pagar from './Pagar.svelte'
  import SaldoAnterior from './SaldoAnterior.svelte'
  import { TIPOS, enlaceWhatsApp, type Tipo } from './textos.ts'
  import type { Contacto } from './tipos.gen.ts'
  let { m, tipo, id }: { m: ContextoModulo; tipo: Tipo; id: string } = $props()
  const t = $derived(TIPOS[tipo])
  let c = $state.raw<Contacto>()
  let error = $state('')
  let ventana = $state<'editar' | 'eliminar' | 'pagar' | 'saldo' | ''>('')
  let vuelta = $state(0)
  const saldo = $derived(Number(c?.saldo ?? 0))
  const cambio = (n: Contacto) => { c = n; ventana = ''; vuelta++ }
  // svelte-ignore state_referenced_locally
  m.api.get<Contacto>(`${t.contactos}/${id}`).then((r) => (c = r), (e) => (error = comoError(e).message))
</script>

{#if error}<Aviso tipo="error">{error}</Aviso>
{:else if !c}<Cargando filas={4} />
{:else}
  <Cabecera titulo={c.nombre}>
    {#if saldo > 0}
      <Boton tono="principal" onclick={() => (ventana = 'pagar')}>{t.cobrar}</Boton>
      {#if tipo === 'venta'}<Boton href={enlaceWhatsApp(c.telefono, `Hola, ${c.nombre}. Te recordamos que tienes un saldo pendiente de ${dinero(m.empresa, saldo)} en ${m.empresa.nombre}.`)} target="_blank" rel="noreferrer">Recordar por WhatsApp</Boton>{/if}
    {/if}
    <Boton onclick={() => (ventana = 'editar')}>Modificar</Boton>
    <Menu etiqueta="Más acciones" opciones={[{ texto: 'Anotar deuda anterior', alElegir: () => (ventana = 'saldo') }, { texto: 'Eliminar', peligro: true, alElegir: () => (ventana = 'eliminar') }]} />
  </Cabecera>
  {#if saldo}<Tablero><Indicador etiqueta={saldo > 0 ? t.debe : 'A favor'} valor={dinero(m.empresa, Math.abs(saldo))} /></Tablero>{/if}
  <Panel>
    <Detalle datos={[{ nombre: 'Teléfono', valor: c.telefono }, { nombre: 'Documento', valor: c.documento }, { nombre: 'Correo', valor: c.correo }, { nombre: 'Dirección', valor: c.direccion }, { nombre: 'Nota', valor: c.nota }]} />
  </Panel>
  <h2>{t.titulo}</h2>
  {#key vuelta}<ListaOrdenes {m} {tipo} contacto={id} />{/key}
  {#if ventana === 'editar'}
    <EditarContacto {m} {tipo} contacto={c} alCerrar={() => (ventana = '')} alGuardar={(n) => { c = n; ventana = '' }} />
  {:else if ventana === 'pagar'}
    <Pagar {m} titulo="{t.cobrar} a {c.nombre}" url="{t.contactos}/{id}/pagos" falta={c.saldo} ayuda="Vacío registra todo. Una parte paga primero lo más antiguo." alCerrar={() => (ventana = '')} alGuardar={(r) => cambio(r as Contacto)} />
  {:else if ventana === 'saldo'}
    <SaldoAnterior {m} {tipo} {id} alCerrar={() => (ventana = '')} alGuardar={cambio} />
  {:else if ventana === 'eliminar'}
    <Confirmar titulo="¿Eliminar a {c.nombre}?" detalle="Se borran sus datos y no se pueden recuperar." accion="Eliminar" alCerrar={() => (ventana = '')}
      alConfirmar={async () => { await m.api.delete(`${t.contactos}/${id}`); m.ir(t.contactos) }} />
  {/if}
{/if}

<style>h2 { margin: var(--e5) 0 var(--e3); font-size: 1.0625rem; }</style>
