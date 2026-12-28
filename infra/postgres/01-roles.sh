#!/bin/sh
# Crea las bases y sus roles la primera vez que arranca PostgreSQL.
# - plataforma_migrador: dueño de las tablas, aplica las migraciones.
# - plataforma_app: el que usa la aplicación, sin privilegios y sujeto a RLS.
# - rauthy y keycloak: dueños de su propia base, sin acceso a la de la
#   plataforma. Solo uno está en uso; tener los dos permite cambiar.
set -eu
: "${BD_MIGRADOR_CLAVE:?}" "${BD_APP_CLAVE:?}" "${BD_IDENTIDAD_CLAVE:?}"

psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -v migrador="$BD_MIGRADOR_CLAVE" -v app="$BD_APP_CLAVE" -v identidad="$BD_IDENTIDAD_CLAVE" <<'SQL'
CREATE ROLE plataforma_migrador LOGIN CREATEROLE BYPASSRLS PASSWORD :'migrador';
CREATE ROLE plataforma_app LOGIN NOINHERIT PASSWORD :'app';
ALTER ROLE plataforma_app SET statement_timeout = '10s';
ALTER ROLE plataforma_app SET idle_in_transaction_session_timeout = '20s';
CREATE DATABASE plataforma OWNER plataforma_migrador;
REVOKE ALL ON DATABASE plataforma FROM PUBLIC;
GRANT CONNECT ON DATABASE plataforma TO plataforma_app;
CREATE ROLE rauthy LOGIN PASSWORD :'identidad';
CREATE DATABASE rauthy OWNER rauthy;
REVOKE ALL ON DATABASE rauthy FROM PUBLIC;
CREATE ROLE keycloak LOGIN PASSWORD :'identidad';
CREATE DATABASE keycloak OWNER keycloak;
REVOKE ALL ON DATABASE keycloak FROM PUBLIC;
SQL

# Las pruebas crean y borran una base por cada módulo.
if [ "${ENTORNO:-}" = pruebas ]; then
  psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -c 'ALTER ROLE plataforma_migrador CREATEDB'
fi
