# Componentes de pantalla

Todas las pantallas se arman con estas piezas, importadas de `@plataforma/ui`.
No hay librería visual detrás: son componentes de Svelte 5 con HTML y CSS del
navegador, así que se pueden leer y cambiar aquí mismo.

`make catalogo` los muestra funcionando en http://127.0.0.1:5173, con su código.
Cada ejemplo es un archivo de `web/catalogo/ejemplos/`: cópialo como punto de
partida. Las propiedades están escritas y explicadas al inicio de cada `.svelte`.

## Qué usar
| Necesito | Pieza | Ejemplo |
|---|---|---|
| Título de la pantalla y botón de crear | `Cabecera` | `pantalla.1.tabla` |
| Búsqueda en la barra superior, una por pantalla | `Buscador` | `pantalla.1.tabla` |
| Lista de registros con páginas | `crearLista`, `Tabla`, `Paginador` | `pantalla.1.tabla` |
| Acciones de una fila | `Menu` | `pantalla.1.tabla` |
| Partes de una ficha o filtros | `Pestanas` | `pantalla.2.pestanas` |
| Recuadro, datos de una ficha, iniciales | `Panel`, `Detalle`, `Avatar` | `pantalla.2.pestanas` |
| Proceso por pasos, contenido plegado | `Pasos`, `Acordeon` | `pantalla.3.pasos` |
| Icono | `Icono` | `pantalla.4.iconos` |
| Formulario con validación | `crearFormulario`, `Formulario` | `formularios.1.completo` |
| Texto, texto largo, lista corta, fecha | `Campo`, `Area`, `Seleccion`, `Fecha` | `formularios.1.completo` |
| Lista larga con búsqueda | `SeleccionBuscable` | `formularios.2.enlinea` |
| Una opción, varias, encender o apagar | `Eleccion`, `Opciones`, `Interruptor` | `formularios.3.opciones` |
| Archivo, firma o dibujo | `Archivo`, `Lienzo` | `formularios.4.archivo` |
| Botones y confirmar antes de borrar | `Boton`, `Confirmar` | `acciones.1.botones` |
| Formulario corto encima de la pantalla | `Ventana` | `acciones.2.ventana` |
| Mensaje que se va solo | `notificar()` | `acciones.1.botones` |
| Mensaje fijo, estado, avance, vacío, espera | `Aviso`, `Estado`, `Progreso`, `Vacio`, `Cargando` | `acciones.3.mensajes` |
| Citas o vencimientos por mes | `Agenda` | `agenda.1.mes` |
| Dashboard | `Tablero`, `Indicador`, `Panel` | `dashboard.1.tablero` |
| Comparar, ver el cambio, repartir, ordenar | `Barras`, `Lineas`, `Dona`, `Ranking` | `dashboard.1.tablero` |

## Validación
Las reglas van en `crearFormulario`: `requerido`, `correo`, `largo`, `numero`,
`patron`, `entreFechas` e `igualA`. Una regla propia es una función que recibe
el valor y devuelve un mensaje, o `''` si está bien. El servidor valida siempre:
estas reglas solo evitan esperar. Sus errores por campo (`sdk.ErrDatos`) se
muestran en el mismo lugar, sin código adicional.

## Datos
- Una fecha es texto `AAAA-MM-DD`; el dinero, texto como `"12.50"`.
- El dinero se escribe con `simboloMoneda(m.empresa.moneda)`, y el código de país
  de un teléfono sale de `codigoTelefono(m.empresa.zona)`. No los preguntes.
- Los datos de un dashboard se suman en SQL. La pantalla recibe totales, nunca
  la lista completa para sumarla.

## Agregar o cambiar una pieza
1. Se agrega cuando una pantalla real la necesita y ninguna de la tabla sirve.
2. Colores, espacios y letra salen de `web/estilos/tokens.css`. Los cortes son
   600 y 1024 píxeles.
3. Funciona con teclado, en claro y oscuro, y en celular. Los botones miden
   `var(--control)`, que crece en pantallas táctiles.
4. Prefiere lo que ya trae el navegador (`dialog`, `popover`, `details`) y no
   instales librerías.
5. Expórtala en `index.ts`, agrega su ejemplo y una fila en la tabla de arriba.

`Envoltura`, `Calendario`, `graficas/Ejes` y `graficas/Leyenda` son internas.
Las reglas sin pantalla se prueban en `ui.test.ts`.
