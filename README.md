# Plataforma

Base para varios negocios (consultorio, inventario, CRM...). Cada negocio es un
módulo que se desarrolla y se prueba solo, sin login. Al integrarse recibe
identidad, permisos y aislamiento por empresa.

**Estado:** etapa 5 de 6. Cada empresa se registra, invita a su equipo y elige sus
módulos, con los límites de su plan. Hay un panel del super admin. Para publicarla en un servidor, sigue
[estos pasos](docs/despliegue.md).

## Probarlo
Solo con Docker:
```sh
cp .env.example .env
docker compose --profile modulo up --build bd modulo   # un módulo, sin login
docker compose --profile plataforma up --build         # la plataforma, con login
```
El módulo abre en http://127.0.0.1:8080 y la plataforma en http://localhost:8080.
Corre uno a la vez, porque comparten el puerto.

Para entrar a la plataforma, invítate como super admin:
```sh
docker compose run --rm plataforma super-admin tu@ejemplo.test
```
Necesitas una aplicación de códigos en el teléfono, como Google Authenticator.
Desde el panel creas empresas y cambias planes. En **Planes** eliges qué sistemas
se ofrecen: con al menos uno, cualquiera puede registrar su empresa.

Los correos no salen a internet: llegan al buzón simulado, en
http://localhost:8025. Google es opcional y se activa con [estos pasos](docs/google.md).

Si ya tenías la base de una versión anterior, ejecuta antes `make reiniciar`.
Borra los datos de desarrollo.

## Desarrollar
Necesitas Docker, Go 1.27, Node 22.12 o superior, y `make`. En Windows, usa WSL.
```sh
make dev MOD=productos        # recarga las pantallas al guardar
make plataforma               # la plataforma, en http://localhost:5173
make super-admin CORREO=tu@ejemplo.test
make verificar MOD=productos  # prueba un módulo
make verificar                # prueba todo, igual que en CI
make ayuda                    # muestra los demás comandos
```
Al cambiar código Go, reinicia `make dev`.

## Entornos
| Entorno | Configuración | Datos |
|---|---|---|
| Desarrollo | `.env`, copiado de `.env.example` | Ficticios, en tu máquina |
| Pruebas | `.env.test` | Una base nueva por prueba, que se borra al terminar |
| Producción | `infra/produccion/.env`, solo en el servidor | Reales |

## Crear un módulo
Ejecuta `make nuevo MOD=dental`, describe el negocio en
`modulos/dental/MODULO.md` y pide a la IA:
```text
Lee AGENTS.md, sdk/CONTRATO.md y modulos/dental/MODULO.md.
Implementa el módulo dental a partir de la plantilla.
Cambia solo archivos dentro de modulos/dental.
Termina cuando "make verificar MOD=dental" pase sin fallos.
```

Al terminar, `make modulos` lo registra en la plataforma.

Las reglas del repositorio están en [AGENTS.md](AGENTS.md), y el contrato en
[sdk/CONTRATO.md](sdk/CONTRATO.md).
