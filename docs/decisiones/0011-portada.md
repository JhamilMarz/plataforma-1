# 11. Portada pública

Fecha: 2026-12-30

## Decisiones
- **La portada es HTML ya escrito, sin JavaScript.** Se arma al compilar, uno por
  idioma. Abre rápido en un celular barato y los buscadores la leen completa. El
  resto de las pantallas sigue en Svelte.
- **`/` depende de quién mira:** sin sesión es la portada, con sesión es la lista
  de empresas.
- **El idioma sale de lo que informa el navegador** (`Accept-Language`), sin pedir
  la ubicación. Si no tenemos ese idioma, se muestra inglés. Lo elegido con el
  selector se recuerda un año en la cookie `idioma`.
- **Cada idioma tiene su dirección:** `/es`, `/pt` y `/en`. Así un enlace
  compartido o un resultado de búsqueda abre siempre en el mismo.
- **El sol es de Lucide** (ISC). Su aviso está en `/licencias.txt`, enlazado al
  pie. El paisaje es un dibujo propio.

## Límites
- Solo la portada está en tres idiomas. El ingreso y los sistemas siguen en español.
- No hay precios, clientes ni testimonios hasta que existan.
- El sol de Lucide lo puede usar cualquiera: no sirve para registrar una marca.
- `compartir.png` y `icono-180.png` son capturas. Si cambian el paisaje, los
  colores o el icono, hay que volver a hacerlas.
