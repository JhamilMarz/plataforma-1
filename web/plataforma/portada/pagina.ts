// Arma la portada en cada idioma al compilar: sale HTML ya escrito, que abre
// sin esperar ningún programa y que leen los buscadores.
import { iconos, paisaje, sol } from './dibujos.ts'
import { idiomas, textos, type Idioma } from './textos.ts'

/** A dónde lleva el botón principal. */
const EMPEZAR = '/entrar'
/** El servidor lo cambia por la dirección pública (plataforma/portada.go). */
const SITIO = '__SITIO__'

const cada = <T>(lista: readonly T[], f: (x: T, i: number) => string) => lista.map(f).join('')
const parte = (p: { titulo: string; texto: string }) => `<h3>${p.titulo}</h3><p>${p.texto}</p>`
const claves = <T extends object>(o: T) => Object.keys(o) as (keyof T)[]

function selector(actual: Idioma, texto: (i: Idioma) => string) {
  return `<nav class="idiomas" aria-label="${textos[actual].elegirIdioma}">${cada(idiomas, (i) =>
    `<a href="/${i}" lang="${textos[i].codigo}" hreflang="${i}" title="${textos[i].nombre}"${i === actual ? ' aria-current="true"' : ''}>${texto(i)}</a>`)}</nav>`
}

export function pagina(idioma: Idioma): string {
  const t = textos[idioma]
  const titulo = `Sol Nacional | ${t.inicio.titulo}`
  const marca = `<a class="marca" href="/${idioma}">${sol}Sol Nacional</a>`
  return `<!doctype html>
<html lang="${t.codigo}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width">
<title>${titulo}</title>
<meta name="description" content="${t.descripcion}">
<link rel="canonical" href="${SITIO}/${idioma}">
${cada(idiomas, (i) => `<link rel="alternate" hreflang="${i}" href="${SITIO}/${i}">\n`)}<link rel="alternate" hreflang="x-default" href="${SITIO}/">
<meta property="og:type" content="website">
<meta property="og:site_name" content="Sol Nacional">
<meta property="og:title" content="${t.inicio.titulo}">
<meta property="og:description" content="${t.descripcion}">
<meta property="og:url" content="${SITIO}/${idioma}">
<meta property="og:image" content="${SITIO}/compartir.png">
<meta name="twitter:card" content="summary_large_image">
<link rel="icon" href="/icono.svg" type="image/svg+xml">
<link rel="icon" href="/icono-180.png" type="image/png" sizes="180x180">
<link rel="apple-touch-icon" href="/icono-180.png">
<link rel="stylesheet" href="./portada.css">
</head>
<body>
<a class="saltar" href="#contenido">${t.saltar}</a>
<header class="barra"><div class="ancho">
  ${marca}
  <nav class="secciones" aria-label="Sol Nacional">${cada(claves(t.menu), (k) => `<a href="#${k}">${t.menu[k]}</a>`)}</nav>
  ${selector(idioma, (i) => i.toUpperCase())}
  <a class="boton" href="/entrar">${t.entrar}</a>
</div></header>
<main id="contenido">
  <section class="inicio">
    <div class="ancho">
      <h1>${t.inicio.titulo}</h1>
      <p>${t.inicio.texto}</p>
      <div class="acciones"><a class="boton sol" href="${EMPEZAR}">${t.empezar}</a><a class="boton claro" href="#sistemas">${t.verSistemas}</a></div>
    </div>
    ${paisaje}
  </section>
  <section id="sistemas" class="ancho">
    <h2>${t.sistemas.titulo}</h2><p class="entrada">${t.sistemas.texto}</p>
    <div class="sistemas">${cada(claves(t.sistemas.lista), (k) => {
      const s = t.sistemas.lista[k]
      return `<article>${iconos[k]}${parte(s)}<ol>${cada(s.pasos, (p) => `<li>${p}</li>`)}</ol><p class="pronto">${t.sistemas.pronto}</p></article>`
    })}</div>
  </section>
  <section id="cuenta" class="tenue"><div class="ancho partida">
    <div><h2>${t.cuenta.titulo}</h2><p class="entrada">${t.cuenta.texto}</p></div>
    <ul>${cada(claves(t.cuenta.lista), (k) => `<li>${iconos[k]}<div>${parte(t.cuenta.lista[k])}</div></li>`)}</ul>
  </div></section>
  <section id="seguridad" class="oscura"><div class="ancho">
    <h2>${t.seguridad.titulo}</h2><p class="entrada">${t.seguridad.texto}</p>
    <div class="tres">${cada(t.seguridad.lista, (p) => `<div>${parte(p)}</div>`)}</div>
  </div></section>
  <section id="planes" class="ancho">
    <h2>${t.planes.titulo}</h2><p class="entrada">${t.planes.texto}</p>
    <div class="planes">${cada(t.planes.lista, (p) => `<div>${parte(p)}</div>`)}</div>
    <p class="nota">${t.planes.nota}</p>
  </section>
  <section class="tenue"><div class="ancho partida">
    <h2>${t.preguntas.titulo}</h2>
    <div class="preguntas">${cada(t.preguntas.lista, (p, i) => `<details${i ? '' : ' open'}><summary>${p.titulo}</summary><p>${p.texto}</p></details>`)}</div>
  </div></section>
</main>
<footer><div class="ancho">
  ${marca}
  ${selector(idioma, (i) => textos[i].nombre)}
  <a href="/licencias.txt">${t.licencias}</a>
</div></footer>
</body>
</html>
`
}
