#!/usr/bin/env bash
# Prueba que infra/produccion/Caddyfile informa la IP real del visitante, con y
# sin Cloudflare, y que nadie puede inventarla.
set -euo pipefail
cd "$(dirname "$0")/produccion"
n=prueba-proxy-$$
limpiar() { docker rm -fv $n-proxy $n-fondo >/dev/null 2>&1 || true; docker network rm $n-nube $n-directo >/dev/null 2>&1 || true; }
trap limpiar EXIT
# La primera red usa direcciones de Cloudflare; la otra, no.
docker network create --subnet 131.0.75.240/28 $n-nube >/dev/null
docker network create $n-directo >/dev/null
# Hace de plataforma y de cuentas: responde las cabeceras que recibió.
docker run -d --name $n-fondo --network $n-directo --network-alias plataforma --network-alias identidad caddy:2-alpine \
  sh -c 'printf ":8080 {\nrespond \"{header.X-Forwarded-For}|{header.X-Real-IP}|{header.X-Forwarded-Host}\"\n}\n" > /c && caddy run --adapter caddyfile --config /c' >/dev/null
docker create --name $n-proxy --network $n-directo --network-alias sitio.localhost --network-alias cuentas.sitio.localhost \
  -e DOMINIO=sitio.localhost -v "$PWD/Caddyfile:/etc/caddy/Caddyfile:ro" caddy:2-alpine >/dev/null
docker network connect --alias sitio.localhost --alias cuentas.sitio.localhost $n-nube $n-proxy
docker start $n-proxy >/dev/null

# pedir <red> <dirección>: muestra la IP de quien pide y lo que recibió el fondo.
pedir() {
  docker run --rm --network "$n-$1" caddy:2-alpine sh -c '
    hostname -i
    for i in 1 2 3 4 5 6 7 8 9 10; do
      wget -qO- --no-check-certificate --header "CF-Connecting-IP: 203.0.113.9" --header "X-Real-IP: 198.51.100.1" \
        --header "X-Forwarded-For: 198.51.100.2" --header "X-Forwarded-Host: falso.test" "$1" 2>/dev/null && exit
      sleep 1
    done' - "$2"
}
for url in https://sitio.localhost/ https://cuentas.sitio.localhost/auth/v1/x; do
  host=${url#https://} host=${host%%/*}
  { read -r _; read -r visto || true; } < <(pedir nube "$url")
  [ "$visto" = "203.0.113.9|203.0.113.9|$host" ] || { echo "FALLA por Cloudflare en $host: $visto"; exit 1; }
  { read -r propia; read -r visto || true; } < <(pedir directo "$url")
  [ "$visto" = "$propia|$propia|$host" ] || { echo "FALLA sin Cloudflare en $host: $visto, y era $propia"; exit 1; }
done
echo "IP de los visitantes: correcta"
