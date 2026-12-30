<!-- Anota lo que alguien ya debía antes de usar el sistema. -->
<script lang="ts">
  import { Campo, Fecha, Ventana, crearFormulario, hoy, requerido, type ContextoModulo } from '@plataforma/ui'
  import { decimal, enviar } from './numeros.ts'
  import { TIPOS, type Tipo } from './textos.ts'
  import type { Contacto } from './tipos.gen.ts'
  let { m, tipo, id, alGuardar, alCerrar }: { m: ContextoModulo; tipo: Tipo; id: string; alGuardar: (c: Contacto) => void; alCerrar: () => void } = $props()
  const clave = crypto.randomUUID()
  const f = crearFormulario({ importe: '', fecha: hoy() }, { importe: [requerido('Escribe el monto.'), decimal(2)], fecha: [requerido()] }, async (d) =>
    alGuardar(await m.api.post<Contacto>(`${TIPOS[tipo].contactos}/${id}/saldo`, { clave, importe: enviar(d.importe), fecha: d.fecha })))
</script>

<Ventana titulo="Anotar deuda anterior" accion="Anotar" {f} {alCerrar}>
  <Campo etiqueta={tipo === 'venta' ? 'Cuánto te debe' : 'Cuánto le debes'} obligatorio bind:valor={f.valores.importe} error={f.errores.importe} inputmode="decimal" autocomplete="off" ayuda="No cuenta como {TIPOS[tipo].una} en los reportes." />
  <Fecha etiqueta="Desde cuándo" obligatorio bind:valor={f.valores.fecha} error={f.errores.fecha} max={hoy()} />
</Ventana>
