#!/usr/bin/env bash
# Protege un Ubuntu 24.04 e instala Docker. Se corre una vez, como root o con
# sudo. Repetirlo no hace daño. Respeta el puerto de SSH, las reglas del firewall
# y el Docker que ya tenga el servidor.
#   bash preparar-servidor.sh [usuario]   # sin usuario, crea «despliegue»
set -euo pipefail
usuario=${1:-despliegue}
[ "$(id -u)" = 0 ] || { echo "Ejecútalo como root o con sudo."; exit 1; }
[[ "$usuario" =~ ^[a-z][a-z0-9_-]*$ && "$usuario" != root ]] || { echo "El usuario no puede ser «$usuario»."; exit 1; }
. /etc/os-release
[ "$ID" = ubuntu ] || { echo "Este script es para Ubuntu."; exit 1; }

# Lo que podría dejarte afuera se revisa antes de cambiar nada.
casa() { getent passwd "$1" | cut -d: -f6 || true; }
llaves=$(casa "${SUDO_USER:-root}")/.ssh/authorized_keys # las de quien ejecuta esto
propias=$(casa "$usuario")/.ssh/authorized_keys
[ -s "$propias" ] || [ -s "$llaves" ] || { echo "Agrega primero tu llave SSH al servidor. No se cambió nada."; exit 1; }
mkdir -p /run/sshd
ssh=$(sshd -T)
if grep -qE '^(allow|deny)(users|groups) ' <<<"$ssh" && [ "${SSH_REVISADO:-}" != si ]; then
  echo "Tu configuración de SSH limita quién entra:"
  grep -E '^(allow|deny)(users|groups) ' <<<"$ssh"
  echo "Comprueba que «$usuario» pueda entrar y repite con SSH_REVISADO=si. No se cambió nada."
  exit 1
fi
puertos=$(sed -n 's/^port //p' <<<"$ssh")

# Primero la memoria de intercambio: en 512 MB, instalar la necesita.
if [ -z "$(swapon --show --noheadings)" ]; then
  fallocate -l 1G /swap
  chmod 600 /swap
  mkswap /swap >/dev/null
  swapon /swap
  grep -q '^/swap ' /etc/fstab || echo '/swap none swap sw 0 0' >> /etc/fstab
fi
echo 'vm.swappiness=10' > /etc/sysctl.d/90-plataforma.conf
sysctl -q --system

export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get upgrade -yq
docker compose version >/dev/null 2>&1 || apt-get install -yq docker.io docker-compose-v2
apt-get install -yq ufw unattended-upgrades age rclone curl cron openssl

id "$usuario" >/dev/null 2>&1 || adduser --disabled-password --gecos "" "$usuario"
usermod -aG docker "$usuario"
casa=$(casa "$usuario")
if [ ! -s "$casa/.ssh/authorized_keys" ]; then
  install -d -m 700 -o "$usuario" -g "$usuario" "$casa/.ssh"
  install -m 600 -o "$usuario" -g "$usuario" "$llaves" "$casa/.ssh/authorized_keys"
fi

# SSH solo con llave y sin root. El 00 gana a los archivos del proveedor.
cat > /etc/ssh/sshd_config.d/00-plataforma.conf <<'F'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
MaxAuthTries 3
X11Forwarding no
F
sshd -t
systemctl reload-or-restart ssh

ufw default deny incoming
ufw default allow outgoing
for p in $puertos; do ufw limit "$p/tcp"; done
ufw allow 80/tcp
ufw allow 443
ufw --force enable

# Parches de seguridad solos. Reinicia a las 4:30 de Bolivia si hace falta.
cat > /etc/apt/apt.conf.d/52plataforma <<'F'
APT::Periodic::Update-Package-Lists "1";
APT::Periodic::Unattended-Upgrade "1";
Unattended-Upgrade::Automatic-Reboot "true";
Unattended-Upgrade::Automatic-Reboot-Time "08:30";
F
timedatectl set-timezone UTC

# Respaldo diario a las 3:00 de Bolivia.
cat > /etc/cron.d/plataforma <<F
0 7 * * * $usuario $casa/plataforma/infra/produccion/respaldar.sh >> $casa/respaldos.log 2>&1
F
if ss -ltnpH '( sport = :80 or sport = :443 )' | grep -v docker-proxy | grep -q .; then
  echo "AVISO: otro programa ya usa el puerto 80 o 443. Apágalo antes de publicar:"
  ss -ltnpH '( sport = :80 or sport = :443 )'
fi
echo "Listo. Antes de cerrar esta ventana, comprueba en otra que entras con: ssh -p ${puertos%%$'\n'*} $usuario@<servidor>"
