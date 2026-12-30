import { crearApi } from '@plataforma/ui'

export const api = crearApi('/api')

/** Quién entró. Corresponde a respuestaYo. */
export interface Yo {
  id: string
  nombre: string
  correo: string
  super_admin: '' | 'falta_codigo' | 'activo'
  empresas: { slug: string; nombre: string }[]
  /** Empresas que un super admin puede ver ahora, solo lectura. */
  soporte: { slug: string; nombre: string }[]
  /** Se pueden registrar empresas. */
  registro: boolean
}

export async function salir() {
  await crearApi('/auth').post('/salir', {})
  location.assign('/entrar')
}
