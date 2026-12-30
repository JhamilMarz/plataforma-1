# 3. Empresas y permisos

Fecha: 2026-12-26

## Decisiones
- **Empresas, equipos y roles viven en la plataforma,** no en Keycloak. Así hay
  una sola lista y un módulo no depende del proveedor de identidad.
- **Los permisos se leen de la base en cada petición.** Quitar un acceso tiene
  efecto inmediato, a cambio de una consulta más. _Desde el 2026-12-30 se
  recuerdan unos minutos: ver la decisión 9._
- **Cada empresa tiene un rol Administrador,** con todos los permisos de sus
  módulos activos. No se modifica, y siempre debe quedar alguien con él. Quién
  puede gestionar a quién está en la decisión 12.
- **Al activar un módulo se crean sus roles sugeridos** en la empresa. Desde ahí
  son de la empresa, que puede cambiarlos. Si el módulo cambia sus sugerencias,
  los roles ya creados no se tocan.
- **Desactivar un módulo conserva sus datos y roles.**
- **Las tablas de la plataforma no usan RLS,** porque el ingreso las consulta
  antes de conocer la empresa. Las claves foráneas incluyen `tenant_id`, y
  `empresas_test.go` prueba cada operación desde otra empresa.
- **Los módulos se registran con `make modulos`,** que genera código. Cargarlos
  en caliente gastaría más memoria y sería más difícil de asegurar.
