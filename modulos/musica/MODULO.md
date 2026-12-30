# Música

## Para qué sirve
Escuchar la música de una empresa como en Spotify: quien administra sube sus mp3
y cada persona los escucha, marca los que le gustan y arma sus listas.

## Entidades
- Canción: título, artista, álbum, artista del álbum, pista, año, género,
  duración, calidad y portada. La ven todos los de la empresa.
- Favorita, reproducción y lista: son de cada persona. Nadie más las ve.

## Reglas
- Solo se aceptan mp3, de cualquier calidad y hasta 100 MB. Se comprueba el
  contenido, no la extensión.
- El archivo se guarda y se entrega sin tocarlo: suena con su calidad original.
- Los datos y la portada salen de las etiquetas del mp3 (ID3v1 y ID3v2). Sin
  título se usa el nombre del archivo, «Artista - Título.mp3».
- El mismo archivo no se sube dos veces a una empresa.
- Una empresa tiene hasta 5000 canciones, y una persona hasta 200 listas.
- Una canción no se repite dentro de una lista.
- Eliminar una canción borra su archivo y la quita de las listas de todos.
- Una reproducción cuenta al escuchar 30 segundos, o la mitad si es más corta.
- Álbumes y artistas no se guardan: se agrupan por nombre, sin distinguir tildes
  ni mayúsculas.

## Reproductor (`ui/`)
- `cola.ts`: qué suena después. Lo agregado a mano va antes que el álbum o la
  lista. Con aleatorio cada canción suena una vez antes de repetirse.
- `reproductor.svelte.ts`: el audio. Sigue al cambiar de pantalla o de empresa en
  la misma pestaña, y responde a los botones del celular y los audífonos.
- `biblioteca.svelte.ts`: el catálogo se pide completo una vez. Buscar, ordenar y
  agrupar se hacen en el navegador, sin consultar al servidor.
- `portada.ts`: la portada se achica a 480 píxeles en el navegador.
- Teclas: espacio pausa, Mayúsculas y flechas cambian de canción, M silencia.

## Fuera de alcance
Otros formatos, letras, listas compartidas, escuchar sin conexión, radio y
regiones. El volumen y la cola no se conservan al recargar la página.

## Decisiones
- Un catálogo único para muchas personas es una sola empresa, por ejemplo
  «Música», a la que se invita a todos los oyentes.
- El id de una canción es el de su archivo: escuchar no consulta la base de datos.
- Los me gusta y las reproducciones no van a la auditoría: son muchos y no
  cambian nada de la empresa.
- Las tres pistas de `muestras/` se crearon para este proyecto. El repositorio es
  público: nunca se agregan canciones de otros.
