// Generado por make modulos. No se edita.
import type { Registro } from '../marco/rutas.ts'

// Cada módulo se descarga solo cuando alguien lo abre.
export const modulos: Registro = {
  musica: () => import('../../modulos/musica/ui/index.ts'),
  productos: () => import('../../modulos/productos/ui/index.ts'),
}
