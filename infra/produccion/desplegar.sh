#!/usr/bin/env bash
# Aplica la configuración de .env, sin cambiar de versión. Respalda antes si ya
# hay datos. Para cambiar de versión: ./actualizar.sh
set -euo pipefail
cd "$(dirname "$0")"
if [ -n "$(docker compose ps -q bd)" ]; then ./respaldar.sh; fi
docker compose pull --quiet
docker compose up -d --wait --remove-orphans
docker compose restart proxy # lee los cambios de Caddyfile
docker image prune -f >/dev/null
docker image prune -af --filter label=plataforma=imagen >/dev/null # versiones anteriores
docker compose ps --format 'table {{.Service}}\t{{.Status}}'
