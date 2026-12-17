#!/usr/bin/env bash
# Installs a FamilyTV .deb, opens it as the current user without a browser,
# checks it answers and will start at log-in, then removes the package and
# checks FamilyTV stopped. Where ufw is installed, it also checks the
# installer's firewall rules are added and then taken away. Needs sudo.
set -euo pipefail
deb=$(readlink -f "$1")
sudo apt-get install -y --no-install-recommends "$deb"
test "$(familytv --version)" = "Montessori $(dpkg-deb -f "$deb" Version)"
test -f /usr/share/applications/familytv.desktop
FAMILYTV_NO_BROWSER=1 FAMILYTV_NO_DIALOG=1 familytv
port=$(sed -n 's/.*"port": \([0-9]*\).*/\1/p' "${XDG_CONFIG_HOME:-$HOME/.config}/FamilyTV/settings.json")
curl -fsS "http://127.0.0.1:$port/api/health" | grep -q '"service":"FamilyTV"'
grep -qx 'Exec="/usr/lib/familytv/FamilyTV" --background' "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/familytv.desktop"
test ! -e "${XDG_DATA_HOME:-$HOME/.local/share}/applications/familytv.desktop"
# A packaged FamilyTV uses one of the ports the installer opens in the firewall.
case "$port" in 1808[0-3]) ;; *) echo "FamilyTV chose port $port, outside 18080-18083"; exit 1;; esac
if command -v ufw >/dev/null 2>&1; then
  test "$(sudo ufw show added | grep -c 'comment .FamilyTV.')" = 6
  grep -qx ufw /var/lib/familytv/firewall
fi
sudo apt-get remove -y familytv
sleep 2
if curl -fsS "http://127.0.0.1:$port/api/health" >/dev/null 2>&1; then echo "FamilyTV still running after removal"; exit 1; fi
if command -v ufw >/dev/null 2>&1 && sudo ufw show added | grep -q FamilyTV; then echo "FamilyTV's firewall rules are still there after removal"; exit 1; fi
test ! -e /var/lib/familytv/firewall
echo "deb smoke test passed"
