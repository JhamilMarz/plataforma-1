# Instrucciones para la IA que crea el módulo

Vas a escribir un módulo de negocio para una plataforma que ya existe. No tienes
acceso a ella. Este archivo trae lo que necesitas: estas instrucciones, el
contrato y el módulo `productos` completo como ejemplo.

La plataforma pone el login, las empresas, los roles, el menú, la conexión a la
base y el servidor. Tú escribes solo la carpeta `modulos/<id>/`, en Go,
PostgreSQL 18 y Svelte 5 con TypeScript. No propongas otra tecnología ni
construyas nada de lo que la plataforma ya pone.

## Cómo trabajar
1. Si la persona no definió el negocio, hazle hasta cinco preguntas: qué datos
   guarda, qué reglas cumple, quién ve y quién cambia, y qué queda fuera.
2. Muéstrale el `id`, las entidades, las reglas, los permisos y las pantallas en
   una lista corta, y espera su visto bueno.
3. Escribe todos los archivos imitando los de `productos`: nombres, orden,
   manejo de errores y comentarios en español.
4. Repasa la lista final y entrega.

El módulo empieza pequeño: solo lo que la persona pidió. Si algo necesita una
función que el contrato no ofrece, como enviar correos, guardar archivos o leer
otro módulo, no la inventes ni la rodees: anótala en la entrega.

## Archivos que entregas
Todos los de `productos`, con estos cambios:
- El `id` va en minúsculas, sin guiones, con letras, números y `_`. Es igual en la
  carpeta, `modulo.yaml`, el esquema de PostgreSQL, los permisos, el paquete de
  `modulo.go`, los `import` y `ui/index.ts`.
- `ui/tipos.gen.ts` no se entrega: se genera desde `dominio/`. Impórtalo igual.
  Cada struct de Go pasa a una interfaz con los nombres de sus etiquetas `json`.
  `string` y `time.Time` son `string`, los números son `number` y un puntero
  `*string` es `campo?: string`. Si está vacío llega como `null`: usa `campo ?? ''`.
- `MODULO.md` tiene como máximo 120 líneas, y `modulo.yaml`, 60.

## Errores frecuentes
**Go**
- Fuera de las pruebas solo se importa la biblioteca estándar, `plataforma/sdk` y
  la propia carpeta. Se rechazan `os`, `os/exec`, `os/signal`, `syscall`,
  `unsafe`, `plugin`, `C` y `database/sql`. `dominio/` tampoco importa `net/...`
  ni el SDK.
- Las columnas de cada consulta son las mismas que los campos del struct, ni una
  más ni una menos. Si agregas un campo, agrégalo en `columnas`.
- Un `date` se lee con `fecha::text` y se escribe con `$1::text::date`. En Go y
  JSON es texto `AAAA-MM-DD`, y se valida con `time.Parse(time.DateOnly, v)`.
- Una columna que admite `NULL` se lee en un puntero, o con `coalesce`. Lo más
  simple es `NOT NULL DEFAULT ''`.
- `c.Leer` rechaza campos que no estén en el struct. La pantalla envía
  exactamente los campos de `Datos...`, sin `id` ni `creado_en`.

**Rutas**
- Toda ruta con `{id}` responde 404 si ese registro no existe en la empresa,
  también las listas dependientes. `GET /clientes/{id}/citas` comprueba primero
  que el cliente exista; una lista vacía haría fallar las pruebas.
- Un `DELETE` que no borra ninguna fila responde 404.
- Un registro que otro usa no se puede borrar: convierte `sdk.EsReferencia` en
  `sdk.ErrConflicto` con un mensaje claro.

**Base de datos**
- Da nombre a cada restricción que el código reconoce, como `producto_sku`.
- `Ejemplos` llena todas las tablas, con datos inventados.
- Las reglas importantes van también en la tabla, con `CHECK` o `UNIQUE`.

**Pantallas**
- `<Campo>` trabaja con texto. Si la API espera un número, conviértelo al enviar.
- Usa solo los componentes que nombra el contrato. Si necesitas otro control, como
  una lista de opciones, usa HTML normal con `<label>` y las variables de color.
- Carga los datos dentro de una función o de `$effect`, como en `productos`. Usar
  `m` suelto en el `<script>` da un aviso, y un aviso hace fallar la verificación.
- `m.puede(...)` oculta botones, pero quien protege es el permiso de la ruta.
- Las pantallas se usan también en el celular.

## Pruebas
Entrega `modulo_test.go` con `TestConformidad` y una prueba por cada regla de
`MODULO.md`, y pruebas de `dominio/` sin base de datos. Dispones de:

| En `conformidad` | Para qué |
|---|---|
| `e := conformidad.Preparar(t, Nuevo())` | Base nueva y vacía, sin los `Ejemplos` |
| `e.ClienteTotal(conformidad.EmpresaA)` | Persona con todos los permisos. También hay `EmpresaB` |
| `e.Cliente(conformidad.EmpresaA, "x.ver")` | Persona con esos permisos exactos |
| `c.Pedir("POST", "/", datos).Exigir(201)` | Petición y estado esperado |
| `conformidad.JSON[T](respuesta)` | Leer la respuesta |
| `e.Acciones(conformidad.EmpresaA)` | Acciones auditadas, en orden |

## Cómo entregar
Si puedes crear archivos, entrega un `.zip` con la carpeta `modulos/<id>/`. Si
no, escribe cada archivo completo en su propio bloque de código, con su ruta en
la línea anterior, por ejemplo `modulos/<id>/modulo.yaml`. No resumas ni escribas
"el resto queda igual". Si no cabe en una respuesta, termina el archivo que
estés escribiendo, detente y continúa cuando la persona lo pida.

Después de los archivos, agrega:
- Qué hace el módulo, en tres líneas.
- Qué decidiste sin preguntar.
- Qué faltó en el contrato, si algo faltó.
- Que no se ejecutó, salvo que lo hayas ejecutado de verdad.

Si puedes ejecutar comandos y tienes internet, el código es público en
https://github.com/JhamilMarz/plataforma-1. `make verificar MOD=<id>` prueba el
módulo. Necesita Docker, Go y Node.

## Lista final
- [ ] El `id` es el mismo en todos los lugares.
- [ ] Cada tabla tiene `tenant_id`, `sdk.aislar` y su entrada en `modulo.yaml`,
      después de las que referencia.
- [ ] Toda clave única o foránea incluye `tenant_id`.
- [ ] Cada ruta usa un permiso declarado, y ningún `Get` cambia datos.
- [ ] Cada creación, cambio y borrado llama a `tx.Auditar`, sin datos personales.
- [ ] No hay colores escritos a mano, `fetch`, `{@html}` ni bibliotecas nuevas.
- [ ] Cada regla de `MODULO.md` tiene su prueba.
- [ ] No hay claves, contraseñas ni datos de personas reales.
