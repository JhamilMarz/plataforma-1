# Plataforma

Base para varios negocios. Cada negocio es un módulo: una carpeta en `modulos/`
que se desarrolla sola y recibe identidad, permisos y aislamiento por empresa
al integrarse. El código, los comentarios y los textos van en español.

## Mapa
| Carpeta | Qué contiene |
|---|---|
| `sdk/` | Contrato: lo único que un módulo puede importar. Guía en `sdk/CONTRATO.md` |
| `sdk/anfitrion/` | Controles de acceso, migraciones, traslado de empresas y dónde se guardan los archivos (`docs/archivos.md`) |
| `sdk/devkit/` | Identidad simulada para el modo aislado |
| `sdk/conformidad/` | Pruebas que todo módulo debe pasar |
| `modulos/_plantilla/` | Punto de partida de un módulo |
| `modulos/productos/` | Módulo de prueba y ejemplo completo |
| `modulos/musica/` | Reproductor de música. Ejemplo de archivos y de barra al pie |
| `modulos/inventario/`, `crm/`, `dental/` | Sistemas de negocio: tienda, ventas y atención, clínica. Cada uno explica sus reglas en su `MODULO.md` |
| `plataforma/` | Login, registro de empresas, equipos, planes y panel del super admin. Los módulos no la importan |
| `plataforma/planes.go`, `sdk/consumo.go` | Límites de cada plan, y cómo se cuenta lo que usa una empresa |
| `plataforma/proveedor.go` | Quién guarda las cuentas: Rauthy o Keycloak, según `IDENTIDAD` |
| `plataforma/rauthy/`, `infra/rauthy/` | Lo propio de Rauthy, el que se usa |
| `plataforma/keycloak/` | Lo propio de Keycloak, que `preparar` aplica |
| `cmd/plataforma/` | El programa que se despliega |
| `web/plataforma/` | Pantallas de la plataforma |
| `web/plataforma/portada/` | Portada pública. Los textos en los tres idiomas están en `textos.ts` |
| `infra/keycloak/temas/` | Colores y textos de las pantallas de Keycloak |
| `web/ui/` | Componentes que usan las pantallas (`@plataforma/ui`). Guía en `web/ui/README.md` |
| `web/catalogo/` | Un ejemplo funcionando de cada componente |
| `web/marco/` | Menú lateral, barra superior y navegación |
| `infra/produccion/` | Despliegue en un servidor. Guía en `docs/despliegue.md` |
| `web/estilos/tokens.css` | Colores, espacios y tipografía de todo el sistema |
| `docs/decisiones/` | Por qué se eligió cada cosa |

## Comandos
| Comando | Para qué |
|---|---|
| `make dev MOD=productos` | Abrir un módulo solo en http://127.0.0.1:5173 |
| `make plataforma` | Abrir la plataforma con login en http://localhost:5173. Correos en http://localhost:8025 |
| `make catalogo` | Ver todos los componentes en http://127.0.0.1:5173 |
| `make super-admin CORREO=x` | Invitar a un super admin |
| `make empresa SLUG=x NOMBRE=x CORREO=x` | Crear una empresa con todos los módulos |
| `make modulos` | Registrar en la plataforma un módulo nuevo |
| `make verificar MOD=productos` | Probar un módulo mientras lo cambias |
| `make verificar` | Probar todo, igual que en CI. Úsalo antes de un pull request |
| `make despliegue` | Revisar los archivos de producción |
| `make paquete` | Probar que el servidor se instala desde la imagen, sin código |
| `make nuevo MOD=dental` | Crear un módulo desde la plantilla |
| `make tipos MOD=productos` | Regenerar `ui/tipos.gen.ts` al cambiar `dominio/` |

Si cambias `plataforma/`: `make plataforma-pruebas`, que usa un Rauthy y un
Keycloak reales. Solo con Keycloak: `PROBAR_IDENTIDAD=keycloak go test ./plataforma`.
Para una prueba suelta: `go test ./modulos/productos -run TestCicloDeVida`.
Necesita la base de pruebas, que se levanta con `make bd-pruebas`.

## Crear o cambiar un módulo
1. Lee `sdk/CONTRATO.md` y el `MODULO.md` del módulo. No hace falta leer el
   código de la plataforma ni de otros módulos.
2. Cambia solo archivos dentro de `modulos/<id>/`.
3. Si cambia una regla del negocio, actualiza `MODULO.md` y agrega su prueba.
4. Termina cuando `make verificar MOD=<id>` pase sin fallos. Si el módulo es
   nuevo, `make modulos` lo registra en la plataforma.

Si el contrato no alcanza, no lo rodees: explica qué falta y para qué. Se agrega
al SDK solo cuando un módulo real lo necesita.

## Reglas que no se rompen
- Un módulo no maneja login, cookies, tokens, roles ni variables de entorno.
- Un módulo no importa otro módulo ni lee sus tablas.
- Toda tabla lleva `tenant_id` y se aísla con `sdk.aislar`. Toda ruta exige un
  permiso de `modulo.yaml`.
- Una migración ya integrada no se edita: se agrega otra.
- No se debilita ni se omite una prueba para que pase.
- Los registros y la auditoría no llevan datos personales.
- El repositorio es público: ningún secreto ni dato real entra en él. `.env.example` y `.env.test` solo tienen
  valores ficticios.
- Los colores se cambian en `web/estilos/tokens.css`, nunca en una pantalla. Las
  de Keycloak los copian en `infra/keycloak/temas/`.
- Rauthy y Keycloak no se configuran a mano: se cambia `infra/rauthy`,
  `plataforma/rauthy` o `plataforma/keycloak`. Un cambio de ingreso debe pasar
  las pruebas con los dos.
- Un pull request se integra solo con el CI en verde.
