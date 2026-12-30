# Contrato de módulos (versión 1)

Un módulo es una carpeta en `modulos/<id>/` que solo depende de `plataforma/sdk`
y de `@plataforma/ui`. Cuando su código se ejecuta, la petición ya tiene sesión,
empresa, módulo activo y permiso comprobados.

| El módulo recibe | El módulo entrega |
|---|---|
| Empresa y usuario actuales | `modulo.yaml`: permisos, menú y tablas |
| Transacción limitada a la empresa | Rutas, cada una con su permiso |
| Comprobación de permisos | Migraciones de su esquema |
| Auditoría | Pantallas |
| Registro de errores | Datos de ejemplo y pruebas |

## Carpetas
```text
modulo.yaml          qué declara
MODULO.md            qué hace y sus reglas
modulo.go            punto de entrada: Nuevo() sdk.Modulo
modulo_test.go       llama a conformidad.Verificar y prueba sus reglas
dominio/             reglas de negocio. No importa el SDK, HTTP ni SQL
datos/               consultas, Ejemplos y migraciones/0001_nombre.sql
api/                 rutas y handlers
ui/                  pantallas. tipos.gen.ts se genera desde dominio/
cmd/dev/main.go      modo aislado. No se cambia
```

## modulo.yaml
```yaml
id: productos            # igual a la carpeta y al esquema de PostgreSQL
nombre: Productos
version: 0.1.0
sdk: 1
permisos:                # empiezan con el id
  productos.ver: Ver productos
roles_sugeridos:         # también son las personas simuladas de make dev
  Consulta: [productos.ver]
menu:
  - {texto: Productos, ruta: /, permiso: productos.ver}
tablas:                  # una tabla va después de las que referencia
  - {nombre: producto, datos_sensibles: false}
```
Un rol sugerido es un puesto, como Caja o Recepción. No uses «Administrador»: ya
existe en cada empresa y tiene todos los permisos.

`datos_sensibles: true` marca salud u otra información delicada.

## Tablas
```sql
CREATE TABLE productos.producto (
  tenant_id uuid NOT NULL DEFAULT sdk.tenant_actual(),
  id        uuid NOT NULL DEFAULT uuidv7(),
  sku       text NOT NULL,
  PRIMARY KEY (tenant_id, id),
  CONSTRAINT producto_sku UNIQUE (tenant_id, sku)
);
SELECT sdk.aislar('productos.producto');
```
- Escribe siempre el esquema: `productos.producto`.
- Toda clave única o foránea incluye `tenant_id`:
  `FOREIGN KEY (tenant_id, producto_id) REFERENCES productos.producto (tenant_id, id)`.
- Las vistas llevan `WITH (security_invoker = true)`. No se permiten vistas
  materializadas ni funciones `SECURITY DEFINER`.
- Una migración ya aplicada no se edita. Agrega `0002_...sql`.
- Las consultas no filtran por empresa ni la escriben: PostgreSQL lo hace.

## Rutas y handlers
Una ruta `Get` nunca cambia datos, porque el acceso de soporte solo permite `Get`.
```go
func Rutas(r sdk.Router) {                       // Get, Post, Put, Delete
	r.Get("/", "productos.ver", listar)
	r.Put("/{id}", "productos.editar", actualizar)
}

func actualizar(c *sdk.Ctx) error {
	id, err := c.ParamID("id")                   // 404 si no es un UUID
	if err != nil {
		return err
	}
	var d dominio.DatosProducto
	if err := c.Leer(&d); err != nil {           // 400 si el JSON no corresponde
		return err
	}
	d, errs := d.Normalizar()
	if len(errs) > 0 {
		return sdk.ErrDatos(errs)                // 422 con un mensaje por campo
	}
	return c.Tx(func(tx sdk.Tx) error {          // si falla, se deshace todo
		p, err := datos.Actualizar(tx, id, d)
		if err != nil {
			return err
		}
		if err := tx.Auditar("producto.modificado", id, nil); err != nil {
			return err
		}
		return c.JSON(200, p)                    // se envía después de confirmar
	})
}
```

| En `c` | Para qué |
|---|---|
| `c.Empresa()`, `c.Usuario()` | Quién y dónde: `ID`, `Nombre`. La empresa trae `Moneda` (`BOB`) y `Zona` (`America/La_Paz`) |
| `c.Equipo("agenda.atender")` | Personas de la empresa con ese permiso, para asignarles algo |
| `c.Puede("productos.editar")` | Comprobar un permiso adicional al de la ruta |
| `c.ParamID("id")`, `c.Param("x")` | Partes variables de la ruta |
| `c.Consulta("q")` | Parámetro de la URL, `""` si falta |
| `c.Cursor()` | Página pedida, para listas |
| `c.JSON(estado, v)`, `c.Vacio()`, `c.EnviarArchivo` | Responder. Una es obligatoria |
| `c.Contexto()` | Contexto que se cancela a los 15 segundos |

## Consultas
```go
ps, err := sdk.Filas[dominio.Producto](tx, `SELECT id::text, sku FROM productos.producto`)
p, err := sdk.Fila[dominio.Producto](tx, `... WHERE id = $1`, id)  // 404 si no hay fila
n, err := sdk.Valor[int](tx, `SELECT count(*) FROM productos.producto`)
filas, err := tx.Ejecutar(`DELETE FROM productos.producto WHERE id = $1`, id)
```
- Las columnas se asocian por nombre con los campos (`creado_en` con `CreadoEn`)
  y deben ser exactamente las mismas.
- Los valores van siempre en `$1`, `$2`; nunca se concatenan en el SQL.
- Los `uuid` se leen con `::text`. El dinero es `numeric` en la base y texto en
  Go y JSON, nunca `float`. Al escribirlo usa `$3::text::numeric`.
- `tx.UsuarioID()` sirve para columnas como `creado_por`.

## Listas
La consulta ordena por `id DESC`, filtra `($1::uuid IS NULL OR id < $1::uuid)`
con `cur.Despues` y pide `cur.Limite+1` filas. Luego:
```go
return c.JSON(200, sdk.NuevaPagina(ps, cur, func(p dominio.Producto) string { return p.ID }))
```
La respuesta es `{"items": [...], "siguiente": "<id>" | null}`. La URL acepta
`?limite=` (1 a 100) y `?despues=`. `crearLista` los maneja en la pantalla. Para
mostrar el total, agrega una ruta `/total` como la de `modulos/productos`.

## Errores
Todos responden `{"error": {"codigo", "mensaje", "campos"}}`. El mensaje se
muestra tal cual a la persona.

| Función | Estado |
|---|---|
| `sdk.ErrSolicitud(mensaje)` | 400 |
| `sdk.ErrNoEncontrado()` | 404 |
| `sdk.ErrConflicto(mensaje)` | 409 |
| `sdk.ErrDatos(campos)` | 422 |
| Límite del plan, lo devuelven `c.Tx` y `c.RecibirArchivo` | 409 |
| Cualquier otro error | 500, sin mostrar detalles |

`sdk.EsDuplicado(err, "producto_sku")` y `sdk.EsReferencia(err, "...")` reconocen
la restricción que falló, para convertirla en un mensaje útil.

## Límites del plan
Cada empresa tiene un plan con límites de personas, registros, movimientos y
espacio. El SDK los cuenta y los aplica: el módulo no hace nada.
- Un registro es una fila de cualquier tabla del módulo. No guardes filas que se
  puedan calcular.
- Un movimiento es una transacción que llama a `tx.Auditar`, una o varias veces.
- Al llegar al límite falla solo lo que agrega filas. Corregir y borrar sigue
  funcionando, así que no escondas esos botones.
- Devuelve sin cambiar el error de `c.Tx`: su mensaje ya le dice qué hacer a la
  persona.

## Archivos
Se guardan fuera de la base, separados por empresa y módulo. En la tabla va solo
su `ID`, en una columna `uuid`.
```go
a, err := c.RecibirArchivo(20 << 20)   // máximo en bytes; antes de c.Tx
f, err := c.AbrirArchivo(a.ID)         // para comprobar su contenido. Ciérralo
return c.EnviarArchivo(id, sdk.Envio{Tipo: "image/jpeg", Recordar: time.Hour})
c.BorrarArchivo(id)                    // se borra al terminar sin error
```
- `RecibirArchivo` da `ID`, `Tamano` y `Huella` (SHA-256). Si el handler falla,
  el archivo se borra solo. No carga el archivo en memoria.
- Comprueba siempre el contenido: el nombre y la extensión no prueban nada. El
  `Tipo` lo decide el módulo, y con datos sensibles no se usa `Recordar`.
- `EnviarArchivo` acepta pedidos parciales, para adelantar audio y video.
  `EnviarContenido` hace lo mismo con datos que ya tiene el módulo.
- `Ejemplos` no puede subir archivos: usa `//go:embed`.

## Auditoría
`tx.Auditar(accion, idObjeto, detalle)` en cada creación, cambio y borrado. El
usuario, la empresa y la hora se agregan solos. En `detalle` van nombres de
campos o cantidades, nunca datos personales.

## Pantallas
```ts
// ui/index.ts
export default {
  id: 'productos',
  pantallas: { '/': Lista, '/nuevo': Formulario, '/:id': Formulario },
} satisfies DefinicionModulo
```
Cada pantalla es un componente de Svelte 5 que recibe `m`:
```svelte
<script lang="ts">
  import { Tabla, crearLista, type ContextoModulo, type Pagina } from '@plataforma/ui'
  import type { Producto } from './tipos.gen.ts'
  let { m }: { m: ContextoModulo } = $props()
</script>
```

| En `m` | Para qué |
|---|---|
| `m.api.get<T>(ruta, consulta?)`, `post`, `put`, `delete` | Llamar a la API del módulo |
| `m.api.subir<T>(ruta, archivo, alAvanzar?)` | Enviar un archivo por `POST` |
| `m.api.url(ruta)` | Dirección para el `src` de una imagen o un audio |
| `m.puede('productos.editar')` | Ocultar lo que la persona no puede usar |
| `m.ir('/')`, `m.enlace('/nuevo')` | Navegar, o armar un `href` |
| `m.params.id` | Parte variable de la ruta |
| `m.empresa`, `m.usuario` | Quién y dónde. `m.empresa.moneda` y `m.empresa.zona` |

`barra: Componente` en `ui/index.ts` queda fija al pie y sigue al cambiar de
pantalla, de módulo o de empresa, como el reproductor de `modulos/musica`.

Los componentes de `@plataforma/ui` cubren tablas, formularios con validación,
ventanas, agenda, dibujo y gráficas. Elige en la tabla de `web/ui/README.md` y
copia el ejemplo que indica. Lo habitual:
- Lista: `Cabecera`, `Buscador`, `crearLista`, `Tabla` y `Paginador`. En el
  celular cada fila pasa a dos líneas: pon primero lo que identifica la fila y
  marca con `class="fin"` el dato que va a la derecha.
- Formulario: `crearFormulario` con sus reglas, `<Formulario {f}>` y los campos.
- Antes de borrar: `<Confirmar titulo detalle accion alConfirmar alCerrar />`.

`comoError(e)` da `.message` para mostrar y `.campos` para el formulario. Usa las
variables de `web/estilos/tokens.css`. No se permiten colores escritos a mano,
`{@html}`, `fetch`, `localStorage` ni otras bibliotecas.

## Pruebas
```go
func TestConformidad(t *testing.T) { conformidad.Verificar(t, Nuevo()) }

func TestReglaDelNegocio(t *testing.T) {
	c := conformidad.Preparar(t, Nuevo()).ClienteTotal(conformidad.EmpresaA)
	c.Pedir("POST", "/", dominio.DatosProducto{SKU: "A"}).Exigir(422)
}
```
`Verificar` comprueba el manifiesto, los `import`, el esquema, el aislamiento
entre empresas, los permisos de cada ruta y que una empresa se pueda exportar e
importar completa. `Ejemplos` debe llenar todas las tablas, porque esas pruebas
usan esos datos. Las reglas del negocio las prueba cada módulo.

`c.Como(id)` hace la petición como otra persona de la empresa. `Pedir` con
`[]byte` envía un archivo, y `e.EspacioUsado()` muestra si quedó alguno suelto.
Las reglas de pantalla sin componentes se prueban en `ui/*.test.ts` con `node:test`.
