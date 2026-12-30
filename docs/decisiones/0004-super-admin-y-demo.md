# 4. Super admin y Demo

Fecha: 2026-12-26

_Desde el 2026-12-30 no hay Demo abierta: cada empresa se registra. Ver la
decisión 12._

## Decisiones
- **El super admin no ve los datos de las empresas.** El panel muestra empresas,
  personas y actividad. Para ver datos abre un acceso de soporte con un motivo:
  dura una hora, es de solo lectura y la empresa lo ve en Equipo.
- **Solo lectura significa solo `GET`.** Por eso una ruta `Get` de un módulo
  nunca cambia datos.
- **Un super admin se invita desde la terminal del servidor,** no desde el panel.
  Quien robe una sesión no puede crear otros.
- **Apagar conserva los datos.** El panel no borra empresas ni personas.
- **La Demo es una empresa más.** Nace apagada y el super admin elige sus
  módulos. Las visitas comparten una cuenta que no administra, así que no puede
  invitar ni enviar correos.
- **La Demo se reinicia a las 4:00 de Bolivia,** con los `Ejemplos` de cada
  módulo. El borrado usa el rol del módulo, así que RLS impide tocar otra
  empresa.

## Límites
- Entre reinicios, una visita ve lo que escribió otra.
- La actividad del panel no incluye lo que pasa dentro de un módulo, que está en
  `sdk.auditoria`.
