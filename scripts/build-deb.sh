#!/usr/bin/env bash
# Builds the Montessori computer app as a .deb for Debian, Ubuntu, elementary OS,
# Mint and Pop!_OS, into dist-deb/.
#   scripts/build-deb.sh              amd64 and arm64
#   scripts/build-deb.sh amd64        one
# The package puts the program in /usr/lib/montessori and adds Montessori to the
# app menu. Opening it from the menu starts Montessori in the background for that
# user and sets it to start when they log in, as the double-click app does.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(sed -n 's/.*"version": "\(.*\)".*/\1/p' web/package.json | head -n1)
arches=("$@")
((${#arches[@]})) || arches=(amd64 arm64)

if [[ ! -f web/dist/index.html || ${MONTESSORI_REBUILD_WEB:-} = 1 ]]; then
  (cd web && npm ci --no-audit --no-fund && npm run build)
fi
embed=backend/internal/webui/dist
find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +
cp -R web/dist/. "$embed/"
trap 'find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +' EXIT

out=dist-deb
rm -rf "$out" && mkdir -p "$out"
for arch in "${arches[@]}"; do
  root="$out/montessori_${version}_$arch"
  mkdir -p "$root/DEBIAN" "$root/usr/lib/montessori" "$root/usr/bin" "$root/usr/share/applications" \
    "$root/usr/share/icons/hicolor/192x192/apps" "$root/usr/share/icons/hicolor/512x512/apps" "$root/usr/share/doc/montessori"
  (cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=$version -X main.packaged=deb" -o "../$root/usr/lib/montessori/Montessori" ./cmd/desktop)
  ln -s ../lib/montessori/Montessori "$root/usr/bin/montessori"
  cp web/public/icon-192.png "$root/usr/share/icons/hicolor/192x192/apps/montessori.png"
  cp web/public/icon-512.png "$root/usr/share/icons/hicolor/512x512/apps/montessori.png"
  cat > "$root/usr/share/applications/montessori.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=Montessori
Comment=Open the Montessori dashboard
Exec=/usr/lib/montessori/Montessori
Icon=montessori
Terminal=false
Categories=AudioVideo;Video;
EOF
  cat > "$root/usr/share/doc/montessori/copyright" <<'EOF'
Montessori (formerly FamilyTV)
Source: https://github.com/JPLuker/Montessori

The app icon is Google's Material Design play-circle icon, under the
Apache License 2.0. See web/public/ICON-LICENSE.txt in the source.
EOF
  cp docs/desktop/READ-ME-FIRST.txt "$root/usr/share/doc/montessori/"
  size=$(du -sk "$root/usr" | cut -f1)
  cat > "$root/DEBIAN/control" <<EOF
Package: montessori
Version: $version
Architecture: $arch
Maintainer: Montessori <montessori@users.noreply.github.com>
Installed-Size: $size
Section: video
Priority: optional
Replaces: familytv
Conflicts: familytv
Recommends: ffmpeg
Suggests: yt-dlp
Homepage: https://github.com/JPLuker/Montessori
Description: Parent-approved videos for your TVs and phones
 Montessori runs on this computer and plays only the videos a parent approves
 on TVs, tablets and phones at home or in a classroom. Open it from the app
 menu to set it up. It keeps running in the background and starts when you
 log in.
EOF
  # Phones and TVs reach Montessori over the home or school network, so the
  # installer lets them through the computer's firewall: only from private
  # network addresses, only on the ports Montessori uses (the program only uses
  # these when installed from this package), and the rules go on removal.
  # /var/lib/montessori/firewall notes which firewall was opened, for the
  # dashboard and for removal.
  firewall_rules='nets="10.0.0.0/8 172.16.0.0/12 192.168.0.0/16"
ufw_ports="18080:18083 18443:18445"
firewalld_ports="18080-18083 18443-18445"
note=/var/lib/montessori/firewall'
  cat > "$root/DEBIAN/postinst" <<EOF
#!/bin/sh
set -e
$firewall_rules
EOF
  cat >> "$root/DEBIAN/postinst" <<'EOF'
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q /usr/share/applications || true; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -q -t /usr/share/icons/hicolor || true; fi
mkdir -p /var/lib/montessori
: > "$note.new"
# ufw keeps rules while it's off, so they work if it's turned on later.
if command -v ufw >/dev/null 2>&1; then
  added=yes
  for net in $nets; do
    for ports in $ufw_ports; do
      ufw allow from "$net" to any port "$ports" proto tcp comment Montessori >/dev/null 2>&1 || added=no
    done
  done
  # The note tells the dashboard the ports are open, so only write it if they are.
  if [ "$added" = yes ]; then echo ufw >> "$note.new"; fi
fi
if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
  added=yes
  for net in $nets; do
    for ports in $firewalld_ports; do
      firewall-cmd --permanent --add-rich-rule="rule family=ipv4 source address=$net port port=$ports protocol=tcp accept" >/dev/null 2>&1 || added=no
    done
  done
  firewall-cmd --reload >/dev/null 2>&1 || added=no
  if [ "$added" = yes ]; then echo firewalld >> "$note.new"; fi
fi
mv "$note.new" "$note"
exit 0
EOF
  # On removal, stop Montessori for every user and take away the log-in entries
  # that point at this package's program. Families' data stays in their homes.
  cat > "$root/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = remove ]; then
  pkill -f '^/usr/lib/montessori/Montessori --background' 2>/dev/null || true
fi
exit 0
EOF
  cat > "$root/DEBIAN/postrm" <<EOF
#!/bin/sh
set -e
$firewall_rules
EOF
  cat >> "$root/DEBIAN/postrm" <<'EOF'
if [ "$1" = remove ] || [ "$1" = purge ]; then
  if [ -f "$note" ]; then
    if grep -qx ufw "$note" && command -v ufw >/dev/null 2>&1; then
      for net in $nets; do
        for ports in $ufw_ports; do
          ufw delete allow from "$net" to any port "$ports" proto tcp >/dev/null 2>&1 || true
        done
      done
    fi
    if grep -qx firewalld "$note" && command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
      for net in $nets; do
        for ports in $firewalld_ports; do
          firewall-cmd --permanent --remove-rich-rule="rule family=ipv4 source address=$net port port=$ports protocol=tcp accept" >/dev/null 2>&1 || true
        done
      done
      firewall-cmd --reload >/dev/null 2>&1 || true
    fi
    rm -f "$note"
    rmdir /var/lib/montessori 2>/dev/null || true
  fi
  for entry in /home/*/.config/autostart/montessori.desktop /root/.config/autostart/montessori.desktop; do
    [ -f "$entry" ] || continue
    if grep -q '^Exec="/usr/lib/montessori/Montessori" --background$' "$entry"; then rm -f "$entry"; fi
  done
  if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q /usr/share/applications || true; fi
fi
exit 0
EOF
  chmod 0755 "$root/DEBIAN/postinst" "$root/DEBIAN/prerm" "$root/DEBIAN/postrm"
  dpkg-deb --root-owner-group --build "$root" "$root.deb" >/dev/null
  rm -rf "$root"
  echo "Built $root.deb"
done
