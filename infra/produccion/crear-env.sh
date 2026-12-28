#!/usr/bin/env bash
# Crea .env con claves al azar: ./crear-env.sh ejemplo.com
set -euo pipefail
cd "$(dirname "$0")"
[[ "${1:-}" =~ ^[a-z0-9.-]+\.[a-z]{2,}$ ]] || { echo "Uso: ./crear-env.sh <dominio>, sin https://"; exit 1; }
[ ! -e .env ] || { echo "Ya existe .env. No se cambia: sus claves abren los datos actuales."; exit 1; }
umask 077
{
  sed "s/^DOMINIO=.*/DOMINIO=$1/" .env.example
  echo
  echo "# Claves propias de este servidor."
  for n in BD_SUPERUSUARIO BD_MIGRADOR BD_APP BD_IDENTIDAD IDENTIDAD_ADMIN IDENTIDAD_WEB IDENTIDAD_CUENTAS; do
    echo "${n}_CLAVE=$(openssl rand -hex 32)" # Rauthy exige 64 caracteres
  done
  echo "RAUTHY_CLAVE_INTERNA=$(openssl rand -hex 32)"
  echo "RAUTHY_CIFRADO=$(openssl rand -base64 32)"
  echo "CLAVE_SESIONES=$(openssl rand -base64 32)"
} > .env
echo "Se creó infra/produccion/.env. Completa ahí el correo y RESPALDO_CLAVE_PUBLICA."
