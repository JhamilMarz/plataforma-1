# 5. Interfaz

Fecha: 2026-12-26

## Decisiones
- **Un solo juego de piezas en `web/ui`, sin librería visual.** Una pantalla no
  define tablas, menús ni colores propios. Así se descarga poco y un módulo
  nuevo se ve igual que los demás.
- **Computadora:** menú lateral oscuro con submenús, barra superior con la
  búsqueda, y tablas de borde a borde. La referencia es Zoho Inventory.
- **Celular:** menú deslizable, botón flotante para crear y tablas en lista de
  dos líneas. Se descartó apilar cada columna con su etiqueta, como PrimeNG,
  porque caben unos dos registros por pantalla en lugar de diez.
- **Tablet:** el menú queda en iconos. Un módulo se muestra con su inicial.
- **Cortes:** 600 y 1024 píxeles, iguales en todas las piezas.
- **Tema claro y oscuro:** sigue al dispositivo hasta que la persona elige.
  Las pantallas de Keycloak siempre siguen al dispositivo.

## Límites
- La contraseña se escribe en Keycloak y no en `/entrar`, por la decisión 2. Las
  dos pantallas comparten distribución y colores.
- No hay filtros por estado, selección múltiple ni fotos hasta que un módulo
  los tenga en sus datos.
