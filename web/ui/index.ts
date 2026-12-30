// Todo lo que una pantalla puede importar de la plataforma. La guía está en
// README.md y cada pieza funciona en `make catalogo`.

// Pantalla
export { default as Buscador } from './Buscador.svelte'
export { default as Cabecera } from './Cabecera.svelte'
export { default as Panel } from './Panel.svelte'
export { default as Pestanas } from './Pestanas.svelte'
export { default as Acordeon } from './Acordeon.svelte'
export { default as Pasos } from './Pasos.svelte'

// Acciones
export { default as Boton } from './Boton.svelte'
export { default as Menu, type Opcion } from './Menu.svelte'
export { default as Confirmar } from './Confirmar.svelte'
export { default as Ventana } from './Ventana.svelte'

// Mensajes
export { default as Aviso } from './Aviso.svelte'
export { default as Cargando } from './Cargando.svelte'
export { default as Notificaciones } from './Notificaciones.svelte'
export { default as Progreso } from './Progreso.svelte'
export { default as Vacio } from './Vacio.svelte'
export { notificar } from './notificar.svelte.ts'

// Datos
export { default as Agenda } from './Agenda.svelte'
export { default as Avatar } from './Avatar.svelte'
export { default as Detalle } from './Detalle.svelte'
export { default as Estado } from './Estado.svelte'
export { default as Icono, type NombreIcono } from './Icono.svelte'
export { default as Paginador } from './Paginador.svelte'
export { default as Tabla } from './Tabla.svelte'
export { crearLista } from './lista.svelte.ts'

// Formularios
export { default as Archivo } from './Archivo.svelte'
export { default as Area } from './Area.svelte'
export { default as Campo } from './Campo.svelte'
export { default as Eleccion } from './Eleccion.svelte'
export { default as Fecha } from './Fecha.svelte'
export { default as Formulario } from './Formulario.svelte'
export { default as Interruptor } from './Interruptor.svelte'
export { default as Lienzo, type Trazo } from './Lienzo.svelte'
export { default as Opciones } from './Opciones.svelte'
export { default as Seleccion } from './Seleccion.svelte'
export { default as SeleccionBuscable } from './SeleccionBuscable.svelte'
export { crearFormulario } from './formulario.svelte.ts'
export { correo, entreFechas, igualA, largo, numero, patron, requerido, validar, type Regla, type Reglas } from './validar.ts'
export { escribirFecha, hoy, sumarDias, sumarMeses } from './fechas.ts'
export { codigoTelefono, simboloMoneda } from './region.ts'

// Dashboard
export { default as Barras } from './graficas/Barras.svelte'
export { default as Dona } from './graficas/Dona.svelte'
export { default as Indicador } from './graficas/Indicador.svelte'
export { default as Lineas } from './graficas/Lineas.svelte'
export { default as Ranking } from './graficas/Ranking.svelte'
export { default as Tablero } from './Tablero.svelte'
export { entero, type Serie } from './graficas/escala.ts'

// Servidor
export { ErrorApi, comoError, crearApi, type Api } from './api.ts'
export type { ContextoModulo, DefinicionModulo, Pagina } from './contrato.ts'
