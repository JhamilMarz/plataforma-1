// Dibujos propios de la portada, salvo el sol del logotipo, que es de Lucide
// (public/licencias.txt). Los colores salen de portada.css.

const linea = (medida: number, trazo: string) =>
  `<svg class="icono" width="${medida}" height="${medida}" viewBox="0 0 24 24" aria-hidden="true">${trazo}</svg>`

export const sol = linea(26, '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41"/>')

export const iconos = {
  dentista: linea(32, '<path d="M12 6.2C10.4 4.6 8.7 4 7.2 4 5 4 3.6 5.9 3.6 8.300c0 2.2.9 3.5 1.5 5.4.6 2 .7 6.3 2.5 6.3 2 0 1.5-5.5 4.4-5.500s2.4 5.5 4.4 5.500c1.8 0 1.9-4.3 2.5-6.3.6-1.9 1.5-3.2 1.5-5.400C20.4 5.9 19 4 16.8 4c-1.5 0-3.2.6-4.8 2.200z"/>'),
  inventario: linea(32, '<path d="M3.5 8 12 3.5 20.5 8v8.500L12 21l-8.5-4.500zM3.5 8l8.5 4.500L20.5 8M12 12.500V21M7.7 5.800l8.5 4.5"/>'),
  crm: linea(32, '<path d="M4 5h16v11h-9l-4.5 4v-4H4zM8 12.500l2.7-3 2.3 2 3.2-3.5"/>'),
  empresas: linea(28, '<path d="M4 20V5h10v15M14 10h6v10M3 20h18M8 9h2M8 13h2"/>'),
  roles: linea(28, '<path d="M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM3 20c0-4 2.5-6 6-6 1.3 0 2.5.3 3.4.8M14 17.500l2.3 2.3 4.7-4.8"/>'),
  aparatos: linea(28, '<path d="M4 16V5h14v3M2.5 19H12M14.5 11h6v9h-6zM17 17.500h1"/>'),
}

// El sol del icono, enorme, saliendo detrás de los cerros. Los ocho rayos son
// los mismos del icono.
const rayos = Array.from({ length: 8 }, (_, i) => `<path d="M0-184v-46" transform="rotate(${i * 45})"/>`).join('')
const casa = (x: number, y: number, ancho: number, alto: number, techo: number, ventanas: [number, number][]) =>
  `<path class="casa" d="M${x} ${y}v${-alto}l${ancho / 2} ${-techo} ${ancho / 2} ${techo}v${alto}z"/>` +
  ventanas.map(([vx, vy]) => `<path class="luz" d="M${x + vx} ${y - vy}h9v11h-9z"/>`).join('')

// Se dibuja más ancho que cualquier pantalla y se recorta a los lados.
export const paisaje = `<svg class="paisaje" viewBox="-600 0 2640 560" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
<g transform="translate(1070 300)"><g class="astro"><circle r="112"/>${rayos}</g></g>
<path class="cerro-1" d="M-600 400l140-70 120 50 190-96 150 136 130-62 96 34 170-108 118 66 92-40 150 78 128-96 90 44 116-92 104 86 96-52 150 106 140-60 110 44 170-98 180 130v160H-600z"/>
<path class="nieve" d="M396 284l65 36-21-2-16 16-18-16-20 18-20-16-30 2zM1090 244l52 43-22-3-16 18-18-18-18 16-12-14-18-1z"/>
<path class="cerro-2" d="M-600 450l180-60 160 70 140-56 120 66 190-74 150 58 210-92 190 96 170-70 160 62 190-92 180 74 150 50 160-66 170 70 120-30v104H-600z"/>
<path class="cerro-3" d="M-600 530c200 10 400 2 600-22 180-40 330-34 520-10s340 26 520-6 280-30 400-14c200 20 400 40 600 30v52H-600z"/>
<g>${casa(812, 516, 44, 30, 16, [[8, 26], [26, 26]])}${casa(866, 514, 34, 48, 0, [[6, 42], [19, 42], [6, 24], [19, 24]])}${casa(910, 511, 54, 26, 20, [[10, 22], [34, 22]])}${casa(1192, 494, 48, 28, 18, [[9, 24], [30, 24]])}${casa(1252, 492, 32, 54, 0, [[5, 47], [18, 47], [5, 28], [18, 28]])}${casa(1296, 490, 42, 26, 16, [[16, 22]])}</g>
</svg>`
