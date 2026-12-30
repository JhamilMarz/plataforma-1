import { codigoTelefono, simboloMoneda, type ContextoModulo } from '@plataforma/ui'
import type { Base as Datos } from './tipos.gen.ts'

/** Lo que usan casi todas las pantallas, con el símbolo de la moneda. */
export type Base = Datos & { moneda: string }

// La base cambia poco: se pide una vez y se guarda cinco minutos por empresa.
const DURA = 5 * 60_000
let guardada: { empresa: string; hasta: number; base: Promise<Base> } | null = null

export function pedirBase(m: Pick<ContextoModulo, 'api' | 'empresa'>): Promise<Base> {
  if (guardada?.empresa === m.empresa.id && guardada.hasta > Date.now()) return guardada.base
  const base = m.api.get<Datos>('/base').then((b): Base => ({
    ...b,
    moneda: simboloMoneda(m.empresa.moneda),
    ajustes: { ...b.ajustes, codigo_pais: b.ajustes.codigo_pais || codigoTelefono(m.empresa.zona) },
  }))
  guardada = { empresa: m.empresa.id, hasta: Date.now() + DURA, base }
  base.catch(() => (guardada = null))
  return base
}
/** Después de cambiar ajustes, especialistas o tratamientos. */
export const olvidarBase = () => { guardada = null }
