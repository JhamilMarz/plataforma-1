# 1. Contrato de módulos

Fecha: 2026-12-26

## Decisiones
- **Un solo binario.** Los módulos se compilan juntos y dependen solo de `sdk/`.
  Agregar uno exige volver a desplegar, a cambio de gastar poca memoria.
- **Los controles de acceso están en `sdk/anfitrion`.** La plataforma y el modo
  aislado usan el mismo código; solo cambia quién resuelve la identidad. Así, lo
  que se prueba en modo aislado es lo que correrá en producción.
- **Aislamiento en PostgreSQL.** La aplicación se conecta con `plataforma_app`,
  que no tiene permisos propios. Cada transacción toma el rol del módulo
  (`mod_<id>`) y fija la empresa. Ambos se borran al terminar la transacción.
- **El migrador se salta RLS.** Sin eso, una migración que corrige datos no
  vería ninguna fila y fallaría en silencio. La aplicación nunca usa ese rol, y
  se niega a arrancar si detecta uno así.
- **Las vistas exigen `security_invoker`.** Una vista común corre con los
  permisos de su dueño y mostraría datos de todas las empresas.
- **La respuesta se envía después de confirmar la transacción**, para no decir
  «guardado» si la confirmación falla.
- **El dinero viaja como texto.** Un `float` pierde exactitud.

## Límites
RLS protege contra descuidos, no contra un módulo malicioso, porque todos corren
en el mismo proceso. Solo se instalan módulos propios o revisados.
