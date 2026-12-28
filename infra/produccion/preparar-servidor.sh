#!/usr/bin/env bash
# Protege un Ubuntu 24.04 recién creado e instala Docker. Se corre una vez,
# como root. Repetirlo no hace daño.
set -euo pipefail
usuario=despliegue
[ "$(id -u)" = 0 ] || { echo "Ejecútalo como root."; exit 1; }
. /etc/os-release
[ "$ID" = ubuntu ] || { echo "Este script es para Ubuntu."; exit 1; }
# Sin una llave, cerrar las contraseñas te dejaría afuera.
[ -s /root/.ssh/authorized_keys ] || [ -s "/home/$usuario/.ssh/authorized_keys" ] ||
  { echo "Agrega primero tu llave SSH al servidor."; exit 1; }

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
apt-get install -yq docker.io docker-compose-v2 ufw unattended-upgrades age rclone git cron openssl

id "$usuario" >/dev/null 2>&1 || adduser --disabled-password --gecos "" "$usuario"
usermod -aG docker "$usuario"
if [ ! -s "/home/$usuario/.ssh/authorized_keys" ]; then
  install -d -m 700 -o "$usuario" -g "$usuario" "/home/$usuario/.ssh"
  install -m 600 -o "$usuario" -g "$usuario" /root/.ssh/authorized_keys "/home/$usuario/.ssh/authorized_keys"
fi

# SSH solo con llave y sin root. El 00 gana a los archivos del proveedor.
cat > /etc/ssh/sshd_config.d/00-plataforma.conf <<'F'
PasswordAuthentication no
KbdInteractiveAuthentication no
PermitRootLogin no
MaxAuthTries 3
X11Forwarding no
F
mkdir -p /run/sshd
sshd -t
systemctl reload-or-restart ssh

ufw default deny incoming
ufw default allow outgoing
ufw limit OpenSSH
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

# Respaldo diario a las 3:00 de Bolivia, antes de reiniciar la Demo.
cat > /etc/cron.d/plataforma <<F
0 7 * * * $usuario /home/$usuario/plataforma/infra/produccion/respaldar.sh >> /home/$usuario/respaldos.log 2>&1
F
echo "Listo. Antes de cerrar esta ventana, comprueba en otra que entras con: ssh $usuario@<servidor>"
