# Plataforma

Base para varios negocios (consultorio, inventario, CRM...). Cada negocio es un
módulo que se desarrolla y se prueba solo, sin login. Al integrarse recibe
identidad, permisos y aislamiento por empresa.

**Estado:** etapa 1 de 6. Existe el contrato de módulos y el módulo de prueba
Productos, con identidad simulada. El login real llega en la etapa 2, así que
esto todavía no se debe publicar en internet.

## Probarlo
Solo con Docker:
```sh
cp .env.example .env
docker compose --profile modulo up --build
```
Abre http://127.0.0.1:8080. La barra superior cambia de empresa y de rol.

## Desarrollar
Necesitas Docker, Go 1.27, Node 22.12 o superior, y `make`. En Windows, usa WSL.
```sh
make dev MOD=productos        # recarga las pantallas al guardar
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
| Producción | Llega en la etapa 5, solo en el servidor | Reales |

## Crear un módulo
Ejecuta `make nuevo MOD=dental`, describe el negocio en
`modulos/dental/MODULO.md` y pide a la IA:
```text
Lee AGENTS.md, sdk/CONTRATO.md y modulos/dental/MODULO.md.
Implementa el módulo dental a partir de la plantilla.
Cambia solo archivos dentro de modulos/dental.
Termina cuando "make verificar MOD=dental" pase sin fallos.
```

Las reglas del repositorio están en [AGENTS.md](AGENTS.md), y el contrato en
[sdk/CONTRATO.md](sdk/CONTRATO.md).
