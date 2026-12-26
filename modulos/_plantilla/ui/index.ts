import type { DefinicionModulo } from '@plataforma/ui'
import Lista from './Lista.svelte'

export default {
  id: 'plantilla',
  pantallas: { '/': Lista },
} satisfies DefinicionModulo
