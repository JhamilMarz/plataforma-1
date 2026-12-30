import { codigoTelefono, comoError, notificar, simboloMoneda, type ContextoModulo } from '@plataforma/ui'
import type { Base } from './tipos.gen.ts'

const VACIA: Base = { codigo_pais: '', dias_cotizacion: 0, dias_inactivo: 0, plantillas: [], etapas: [], equipo: [], motivos: [], origenes: [] }
const DURA = 5 * 60_000

let guardada = $state.raw<{ clave: string; hasta: number; valor: Base } | null>(null)
let pidiendo = ''

const claveDe = (m: ContextoModulo) => `${m.empresa.id}/${m.usuario.id}`

async function cargar(m: ContextoModulo) {
  const clave = claveDe(m)
  if (pidiendo === clave) return
  pidiendo = clave
  try {
    // La primera vez registra a la persona en el equipo. El acceso de soporte
    // y una empresa sin plan vigente o en su límite solo leen.
    const valor = await m.api.post<Base>('/entrada', {}).catch((e) => {
      const { estado, codigo } = comoError(e)
      if (estado !== 403 && codigo !== 'limite_plan') throw e
      return m.api.get<Base>('/base')
    })
    guardar(m, valor)
  } catch (e) {
    notificar(comoError(e).message, { tipo: 'error' })
  } finally {
    pidiendo = ''
  }
}
function guardar(m: ContextoModulo, valor: Base) {
  guardada = { clave: claveDe(m), hasta: Date.now() + DURA, valor }
}

/** Etapas, equipo y ajustes. Se piden una vez y se comparten entre pantallas. */
export function usarBase(contexto: () => ContextoModulo) {
  const m = contexto() // no cambia mientras la pantalla está abierta
  const clave = claveDe(m)
  if (guardada?.clave !== clave || guardada.hasta < Date.now()) cargar(m)
  const moneda = simboloMoneda(m.empresa.moneda)
  const telefono = codigoTelefono(m.empresa.zona)
  const valor = $derived(guardada?.clave === clave ? guardada.valor : VACIA)
  return {
    get lista() { return valor !== VACIA },
    get moneda() { return moneda },
    get codigoPais() { return valor.codigo_pais || (telefono && `+${telefono}`) },
    get diasCotizacion() { return valor.dias_cotizacion },
    get diasInactivo() { return valor.dias_inactivo },
    get plantillas() { return valor.plantillas },
    get etapas() { return valor.etapas },
    get equipo() { return valor.equipo },
    get motivos() { return valor.motivos },
    get origenes() { return valor.origenes },
    /** Personas a quienes se puede asignar, para una lista de opciones. */
    get personas() { return valor.equipo.filter((p) => p.activo || p.id === m.usuario.id).map((p) => ({ id: p.id, texto: p.id === m.usuario.id ? `${p.nombre} (yo)` : p.nombre })) },
    guardar: (b: Base) => guardar(m, b),
    recargar: () => cargar(m),
  }
}

/** De quién se mira el trabajo. Se conserva al cambiar de pantalla. */
export const mirada = $state({ quien: '' })
