import type { DefinicionModulo } from '@plataforma/ui'
import Formulario from './Formulario.svelte'
import Lista from './Lista.svelte'

export default {
  id: 'productos',
  pantallas: {
    '/': Lista,
    '/nuevo': Formulario,
    '/:id': Formulario,
  },
} satisfies DefinicionModulo
