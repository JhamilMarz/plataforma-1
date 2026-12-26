# 6. Paquete de componentes propio

Fecha: 2026-12-26

## Decisiones
- **Componentes propios, sin librería.** El paquete cubre formularios, tablas,
  agenda, dibujo y gráficas con un solo estilo. No depende de que un proyecto
  externo siga vivo dentro de cinco años, y cada pantalla descarga solo las
  piezas que usa.
- **El catálogo es la documentación.** Cada ejemplo es código que se compila en
  `make verificar`, así que no puede quedar desactualizado sin que se note.
- **Paginación por cursor con «anterior» y «siguiente», sin saltar a una página.**
  El costo no crece con la tabla. El total se cuenta solo cuando la persona lo
  pide, porque contar sí recorre todas las filas.
- **Gráficas en SVG, dibujadas aquí.** Barras, líneas, dona y ranking cubren un
  dashboard. Los colores se comprobaron para daltonismo en claro y oscuro, y
  cada gráfica se puede ver también como tabla.

## Descartado
- **Editor de reportes como Power BI** (arrastrar campos, armar consultas): es
  un producto entero. Si hace falta, se conecta uno existente, como Metabase, a
  la base de datos con permisos de solo lectura.
- **Texto con formato, árbol y arrastrar para ordenar:** se agregan cuando un
  módulo los necesite.
