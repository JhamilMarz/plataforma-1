// Generado por make modulos. No se edita.
import type { Registro } from '../marco/rutas.ts'

// Cada módulo se descarga solo cuando alguien lo abre.
export const modulos: Registro = {
  inventario: () => import('../../modulos/inventario/ui/index.ts'),
  musica: () => import('../../modulos/musica/ui/index.ts'),
  productos: () => import('../../modulos/productos/ui/index.ts'),
}
