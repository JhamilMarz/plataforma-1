# Productos

## Para qué sirve
Llevar el catálogo de productos de una empresa. Es el módulo de prueba de la
plataforma y el ejemplo a seguir para los demás.

## Entidades
- Producto: sku, nombre, precio.

## Reglas
- El sku no se repite dentro de una empresa. Dos empresas sí pueden usar el mismo.
- El sku se guarda en mayúsculas y sin espacios alrededor. Máximo 40 caracteres.
- El precio no puede ser negativo, tiene hasta 2 decimales y viaja como texto
  ("12.50") para no perder exactitud.

## Fuera de alcance
Existencias, ventas, monedas y proveedores.

## Decisiones
- Eliminar un producto borra la fila. La auditoría conserva quién y cuándo.
