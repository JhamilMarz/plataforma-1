<!-- Registra un pago: de una venta o compra, o el abono de alguien que debe. -->
<script lang="ts">
  import { Campo, Seleccion, Ventana, crearFormulario, hoy, notificar, requerido, type ContextoModulo } from '@plataforma/ui'
  import { dinero } from './dinero.ts'
  import { decimal, enviar } from './numeros.ts'
  import { MEDIOS } from './textos.ts'

  let { m, titulo, accion = 'Registrar', url, falta, ayuda, alGuardar, alCerrar }: {
    m: ContextoModulo
    titulo: string
    accion?: string
    url: string
    falta: string
    ayuda?: string
    alGuardar: (respuesta: unknown) => void
    alCerrar: () => void
  } = $props()
  const clave = crypto.randomUUID()
  const f = crearFormulario({ importe: '', medio: 'efectivo' }, { importe: [decimal(2)], medio: [requerido('Elige cómo se pagó.')] }, async (d) => {
    alGuardar(await m.api.post(url, { clave, medio: d.medio, importe: enviar(d.importe), fecha: hoy() }))
    notificar('Pago registrado')
  })
</script>

<Ventana {titulo} {accion} {f} {alCerrar}>
  <Campo etiqueta="Monto" bind:valor={f.valores.importe} error={f.errores.importe} inputmode="decimal" autocomplete="off" placeholder={dinero(m.empresa, falta)} ayuda={ayuda ?? 'Vacío registra todo lo que falta.'} />
  <Seleccion etiqueta="Con qué" obligatorio bind:valor={f.valores.medio} error={f.errores.medio} opciones={MEDIOS} />
</Ventana>
