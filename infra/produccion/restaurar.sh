#!/usr/bin/env bash
# Reemplaza TODOS los datos por los de un respaldo:
#   ./restaurar.sh <respaldo.tar.gz.age> <clave-privada>
# En un servidor nuevo, usa también su .env. Pasos en docs/despliegue.md
set -euo pipefail
[ $# = 2 ] || { sed -n '2,4p' "$0"; exit 1; }
archivo=$(realpath "$1") clave=$(realpath "$2")
cd "$(dirname "$0")"
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
age -d -i "$clave" "$archivo" | tar -C "$tmp" -xz
if [ ! -e .env ]; then
  cp "$tmp/env" .env
  # La imagen debe ser de la misma versión que estos archivos.
  sed -i "s|^IMAGEN=.*|$(grep '^IMAGEN=' .env.example)|" .env
  echo "Se recuperó .env del respaldo."
fi
for n in BD_SUPERUSUARIO_CLAVE BD_MIGRADOR_CLAVE BD_APP_CLAVE BD_IDENTIDAD_CLAVE IDENTIDAD_ADMIN_CLAVE IDENTIDAD_CUENTAS_CLAVE CLAVE_CUENTAS CLAVE_SESIONES; do
  [ "$(grep "^$n=" .env)" = "$(grep "^$n=" "$tmp/env")" ] || { echo "$n de .env no coincide con la del respaldo."; exit 1; }
done
if [ "${CONFIRMAR:-}" != si ]; then
  read -rp "Se borrarán los datos actuales de este servidor. Escribe 'si' para seguir: " r
  [ "$r" = si ] || exit 1
fi
docker compose stop proxy plataforma "$(sed -n 's/^COMPOSE_PROFILES=//p' .env)"
docker compose up -d --wait bd
# El usuario con el que se restaura ya existe y no se puede borrar.
sed -E '/^(DROP ROLE IF EXISTS|CREATE ROLE) postgres;$/d' "$tmp/bases.sql" |
  docker compose exec -T bd psql -q -v ON_ERROR_STOP=1 -U postgres -d postgres >/dev/null
docker compose up -d --wait
echo "Restaurado."
