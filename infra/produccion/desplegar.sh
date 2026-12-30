#!/usr/bin/env bash
# Instala o actualiza la plataforma. Respalda antes si ya hay datos.
set -euo pipefail
cd "$(dirname "$0")"
if [ -n "$(docker compose ps -q bd)" ]; then ./respaldar.sh; fi
docker compose pull --quiet
docker compose up -d --wait --remove-orphans
docker compose restart proxy # lee los cambios de Caddyfile
docker image prune -f >/dev/null
docker compose ps --format 'table {{.Service}}\t{{.Status}}'
