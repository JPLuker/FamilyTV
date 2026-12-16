#!/usr/bin/env bash
# Installs a FamilyTV .deb, opens it as the current user without a browser,
# checks it answers and will start at log-in, then removes the package and
# checks FamilyTV stopped. Needs sudo.
set -euo pipefail
deb=$(readlink -f "$1")
sudo apt-get install -y --no-install-recommends "$deb"
test "$(familytv --version)" = "FamilyTV $(dpkg-deb -f "$deb" Version)"
test -f /usr/share/applications/familytv.desktop
FAMILYTV_NO_BROWSER=1 FAMILYTV_NO_DIALOG=1 familytv
port=$(sed -n 's/.*"port": \([0-9]*\).*/\1/p' "${XDG_CONFIG_HOME:-$HOME/.config}/FamilyTV/settings.json")
curl -fsS "http://127.0.0.1:$port/api/health" | grep -q '"service":"FamilyTV"'
grep -qx 'Exec="/usr/lib/familytv/FamilyTV" --background' "${XDG_CONFIG_HOME:-$HOME/.config}/autostart/familytv.desktop"
test ! -e "${XDG_DATA_HOME:-$HOME/.local/share}/applications/familytv.desktop"
sudo apt-get remove -y familytv
sleep 2
if curl -fsS "http://127.0.0.1:$port/api/health" >/dev/null 2>&1; then echo "FamilyTV still running after removal"; exit 1; fi
echo "deb smoke test passed"
