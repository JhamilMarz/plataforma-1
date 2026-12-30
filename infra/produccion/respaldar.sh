#!/usr/bin/env bash
# Guarda las bases y .env en un archivo cifrado. El servidor solo tiene la
# clave pública, así que quien entre a él no puede leer los respaldos.
set -euo pipefail
cd "$(dirname "$0")"
leer() { sed -n "s/^$1=//p" .env; }
clave=$(leer RESPALDO_CLAVE_PUBLICA)
destino=$(leer RESPALDO_DESTINO)
[ -n "$clave" ] || { echo "Falta RESPALDO_CLAVE_PUBLICA en .env. Pasos en docs/despliegue.md"; exit 1; }
carpeta=${RESPALDO_CARPETA:-$HOME/respaldos}
umask 077
mkdir -p "$carpeta"
tmp=$(mktemp -d "$carpeta/.tmp.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
docker compose exec -T bd pg_dumpall -U postgres --clean --if-exists > "$tmp/bases.sql"
cp .env "$tmp/env"
archivo=plataforma-$(date -u +%Y%m%d-%H%M%S).tar.gz.age
tar -C "$tmp" -cz bases.sql env | age -r "$clave" -o "$tmp/$archivo"
mv "$tmp/$archivo" "$carpeta/$archivo"
if [ -n "$destino" ]; then rclone copy "$carpeta/$archivo" "$destino"; fi
find "$carpeta" -name 'plataforma-*.tar.gz.age' -mtime +14 -delete
echo "Respaldo listo: $carpeta/$archivo"
