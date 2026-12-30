// Contrato entre el marco visual y las pantallas de un módulo.
import type { Component } from 'svelte'
import type { Api } from './api.ts'

/** Lo que recibe cada pantalla en la propiedad `m`. */
export interface ContextoModulo {
  /** Cliente de la API del módulo. Las rutas son relativas: `m.api.get('/')`. */
  api: Api
  /** moneda es un código como BOB; zona, una como America/La_Paz. */
  empresa: { id: string; slug: string; nombre: string; moneda: string; zona: string }
  usuario: { id: string; nombre: string }
  /** Oculta lo que la persona no puede usar. El servidor lo comprueba siempre. */
  puede(permiso: string): boolean
  /** Cambia de pantalla: `m.ir('/nuevo')`. */
  ir(ruta: string): void
  /** Dirección completa de una pantalla, para `href`. */
  enlace(ruta: string): string
  /** Partes variables de la ruta: en `/:id`, `m.params.id`. */
  params: Record<string, string>
}

export interface DefinicionModulo {
  id: string
  /** Ruta de pantalla -> componente. Las rutas fijas ganan a las variables. */
  pantallas: Record<string, Component<{ m: ContextoModulo }>>
  /** Se muestra al pie desde que se abre el módulo, por ejemplo un
      reproductor. Sigue al cambiar de pantalla, de módulo o de empresa, siempre
      con la empresa en la que se abrió. Aquí `m.params` está vacío. */
  barra?: Component<{ m: ContextoModulo }>
}

/** Respuesta de toda lista. Corresponde a sdk.Pagina. */
export interface Pagina<T> {
  items: T[]
  siguiente: string | null
}
