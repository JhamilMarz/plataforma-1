#!/usr/bin/env bash
# Construye la imagen y prueba infra/produccion/actualizar.sh con un registro
# local: instalación nueva, paso desde un clon con git y versión sin archivos.
set -euo pipefail
cd "$(dirname "$0")/.."
raiz=$PWD
tmp=$(mktemp -d)
registro=$(docker run -d -p 127.0.0.1::5000 registry:2)
trap 'docker rm -fv "$registro" >/dev/null; rm -rf "$tmp"' EXIT
export PLATAFORMA_REPOSITORIO="localhost:$(docker port "$registro" 5000 | sed 's/.*://')/plataforma"
imagen=$PLATAFORMA_REPOSITORIO
falla() { echo "FALLA: $1"; exit 1; }

docker build -q -f infra/plataforma.Dockerfile --build-arg "IMAGEN=$imagen:v1" -t "$imagen:v1" -t "$imagen:main" . >/dev/null
echo 'FROM scratch
CMD ["x"]' | docker build -q -t "$imagen:vieja" - >/dev/null
for v in v1 main vieja; do docker push -q "$imagen:$v" >/dev/null; done

# Servidor nuevo, igual que en la guía: con el script por la entrada estándar.
export HOME=$tmp/nuevo; mkdir "$HOME"
bash < "$raiz/infra/produccion/actualizar.sh" >/dev/null
[ -z "$(find "$HOME/plataforma" -name '*.go' -o -name '*.svelte' -o -name package.json -o -name .git)" ] || falla "llegó código fuente"
cd "$HOME/plataforma/infra/produccion"
[ ! -e .env ] || falla "la imagen trae un .env"
./crear-env.sh ejemplo.com >/dev/null
grep -qx "IMAGEN=$imagen:v1" .env || falla "la versión no quedó fijada"
sed -i -E 's/^(SMTP_[A-Z]+)=$/\1=x/' .env
docker compose config -q
# Todo archivo que compose monta debe haber llegado.
docker compose --profile '*' config --format json |
  python3 -c 'import json,os,sys
for s in json.load(sys.stdin)["services"].values():
    for v in s.get("volumes", []):
        if v["type"] == "bind" and not os.path.exists(v["source"]): sys.exit("FALLA: falta " + v["source"])'

# Clon anterior: se conserva .env y el código se aparta. Sin publicar de verdad.
export HOME=$tmp/clon; sub=plataforma/infra/produccion
mkdir -p "$HOME/$sub" "$HOME/plataforma/.git" "$HOME/plataforma/sdk"
sed 's/^IMAGEN=.*/IMAGEN=x:main/' "$tmp/nuevo/$sub/.env" > "$HOME/$sub/.env"
cp "$HOME/$sub/.env" "$tmp/antes"
mkdir "$tmp/bin"
real=$(command -v docker)
printf '#!/bin/sh\n[ "$1" != compose ] || exit 0\n[ "$1 $2" != "image prune" ] || exit 0\nexec %s "$@"\n' "$real" > "$tmp/bin/docker"
chmod +x "$tmp/bin/docker"
PATH="$tmp/bin:$PATH" bash < "$raiz/infra/produccion/actualizar.sh" >/dev/null
diff <(grep -v ^IMAGEN= "$tmp/antes") <(grep -v ^IMAGEN= "$HOME/$sub/.env") || falla "cambió .env"
grep -qx "IMAGEN=$imagen:v1" "$HOME/$sub/.env" || falla "no cambió la versión"
[ -d "$HOME/plataforma-anterior/sdk" ] && [ ! -e "$HOME/plataforma/sdk" ] || falla "el código sigue en su lugar"

# Una versión sin archivos del servidor no cambia nada.
cp "$HOME/$sub/.env" "$tmp/antes"
if "$HOME/$sub/actualizar.sh" vieja >/dev/null 2>&1; then falla "aceptó una versión sin archivos"; fi
cmp "$tmp/antes" "$HOME/$sub/.env" || falla "cambió .env al fallar"
[ -z "$(find "$HOME" -maxdepth 1 -name '.plataforma.*')" ] || falla "dejó archivos temporales"
echo "Paquete del servidor: correcto"
