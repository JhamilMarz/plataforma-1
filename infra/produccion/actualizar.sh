#!/usr/bin/env bash
# Trae una versión de la plataforma y la publica: ./actualizar.sh [commit]
# Sin commit, la última. No usa git: los archivos del servidor vienen dentro de
# la imagen, así que siempre son de la misma versión. En un servidor nuevo solo
# los deja en ~/plataforma, listos para ./crear-env.sh o ./restaurar.sh
set -euo pipefail

# En una función, para que nada cambie si este archivo se reemplaza al correr.
main() {
  local imagen=${PLATAFORMA_REPOSITORIO:-ghcr.io/jhamilmarz/plataforma}:${1:-main}
  local carpeta=$HOME/plataforma vieja=$HOME/plataforma-anterior
  local sub=infra/produccion tmp id nueva actual

  tmp=$(mktemp -d "$HOME/.plataforma.XXXXXX")
  trap "rm -rf '$tmp'" EXIT
  docker pull -q "$imagen" >/dev/null
  id=$(docker create "$imagen")
  if ! docker cp -q "$id:/servidor/." "$tmp/"; then
    docker rm "$id" >/dev/null
    echo "Esa versión es anterior a este sistema y no trae los archivos del servidor. No se cambió nada."
    exit 1
  fi
  docker rm "$id" >/dev/null
  nueva=$(sed -n 's/^IMAGEN=//p' "$tmp/$sub/.env.example")

  # Instalado con git: el código se aparta y la configuración se conserva.
  if [ -e "$carpeta/.git" ]; then
    [ ! -e "$vieja" ] || { echo "Ya existe $vieja. Muévela a otro lado y repite. No se cambió nada."; exit 1; }
    for f in .env compose.override.yaml; do
      [ ! -e "$carpeta/$sub/$f" ] || cp -p "$carpeta/$sub/$f" "$tmp/$sub/"
    done
    mv "$carpeta" "$vieja"
    echo "La copia con el código quedó en $vieja. Cuando todo funcione, puedes borrarla."
  fi
  mkdir -p "$carpeta"
  cp -R "$tmp/." "$carpeta/"
  cd "$carpeta/$sub"

  if [ ! -e .env ]; then
    echo "Listo: $carpeta/$sub. Sigue con ./crear-env.sh <dominio>, o con ./restaurar.sh si tienes un respaldo."
    exit
  fi
  actual=$(sed -n 's/^IMAGEN=//p' .env)
  sed -i "s|^IMAGEN=.*|IMAGEN=$nueva|" .env
  echo "Versión: ${nueva##*:}. Antes: ${actual##*:}"
  ./desplegar.sh </dev/null
  exit
}
main "$@"
