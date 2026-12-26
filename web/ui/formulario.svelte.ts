import { comoError, type ErrorApi } from './api.ts'
import { validar, type Reglas } from './validar.ts'

/** Estado de un formulario: valores, errores y envío. Se usa con <Formulario>. */
export function crearFormulario<T extends Record<string, unknown>>(iniciales: T, reglas: Reglas<T>, enviarDatos: (valores: T) => Promise<unknown>) {
  let valores = $state(iniciales)
  let intentado = $state(false)
  let ocupado = $state(false)
  let fallo = $state<ErrorApi>()
  // Un error del servidor vale mientras no se cambie ese campo.
  let enviados = $state<Record<string, unknown>>({})

  const errores = $derived.by<Record<string, string>>(() => {
    if (!intentado) return {}
    const propios = validar(valores, reglas)
    const delServidor = Object.entries(fallo?.campos ?? {}).filter(([c]) => JSON.stringify(valores[c]) === enviados[c])
    return { ...Object.fromEntries(delServidor), ...propios }
  })

  return {
    get valores() { return valores },
    set valores(v: T) { valores = v },
    /** Mensaje por campo. Aparecen al intentar enviar. */
    get errores() { return errores },
    /** Mensaje general, por ejemplo sin conexión. */
    get error() { return fallo?.message ?? '' },
    get ocupado() { return ocupado },
    /** Vuelve a empezar, por ejemplo al abrir otra vez una ventana. */
    reiniciar(nuevos: T = iniciales) {
      valores = { ...nuevos }
      intentado = false
      fallo = undefined
    },
    /** Valida y envía. Devuelve si todo salió bien. */
    async enviar(): Promise<boolean> {
      if (ocupado) return false
      intentado = true
      fallo = undefined
      if (Object.keys(validar(valores, reglas)).length > 0) return false
      const datos = $state.snapshot(valores) as T
      enviados = Object.fromEntries(Object.entries(datos).map(([c, v]) => [c, JSON.stringify(v)]))
      ocupado = true
      try {
        await enviarDatos(datos)
        intentado = false
        return true
      } catch (e) {
        fallo = comoError(e)
        return false
      } finally {
        ocupado = false
      }
    },
  }
}
export type EstadoFormulario = Pick<ReturnType<typeof crearFormulario>, 'errores' | 'error' | 'ocupado' | 'enviar'>
