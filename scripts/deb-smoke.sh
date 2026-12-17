#!/usr/bin/env bash
# Installs a Montessori .deb, opens it as the current user without a browser,
# checks it answers and will start at log-in, then removes the package and
# checks Montessori stopped. Where ufw is installed, it also checks the
# installer's firewall rules are added and then taken away. Needs sudo.
set -euo pipefail
deb=$(readlink -f "$1")
sudo apt-get install -y --no-install-recommends "$deb"
test "$(montessori --version)" = "Montessori $(dpkg-deb -f "$deb" Version)"
test -f /usr/share/applications/montessori.desktop
MONTESSORI_NO_BROWSER=1 MONTESSORI_NO_DIALOG=1 montessori
port=$(sed -n 's/.*"port": \([0-9]*\).*/\1/p' "${XDG_CONFIG_HOME:-$HOME/.config}/Montessori/settings.json")
curl -fsS "http://127.0.0.1:$port/api/health" | grep -q '"service":"Montessori"'
grep -qx 'Exec="/usr/lib/montessori/Montessori" --background' "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/montessori.desktop"
test ! -e "${XDG_DATA_HOME:-$HOME/.local/share}/applications/montessori.desktop"
# A packaged Montessori uses one of the ports the installer opens in the firewall.
case "$port" in 1808[0-3]) ;; *) echo "Montessori chose port $port, outside 18080-18083"; exit 1;; esac
if command -v ufw >/dev/null 2>&1; then
  test "$(sudo ufw show added | grep -c 'comment .Montessori.')" = 6
  grep -qx ufw /var/lib/montessori/firewall
fi
sudo apt-get remove -y montessori
sleep 2
if curl -fsS "http://127.0.0.1:$port/api/health" >/dev/null 2>&1; then echo "Montessori still running after removal"; exit 1; fi
if command -v ufw >/dev/null 2>&1 && sudo ufw show added | grep -q Montessori; then echo "Montessori's firewall rules are still there after removal"; exit 1; fi
test ! -e /var/lib/montessori/firewall
echo "deb smoke test passed"
