#!/usr/bin/env bash
# Builds the FamilyTV computer app as a .deb for Debian, Ubuntu, elementary OS,
# Mint and Pop!_OS, into dist-deb/.
#   scripts/build-deb.sh              amd64 and arm64
#   scripts/build-deb.sh amd64        one
# The package puts the program in /usr/lib/familytv and adds FamilyTV to the
# app menu. Opening it from the menu starts FamilyTV in the background for that
# user and sets it to start when they log in, as the double-click app does.
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(sed -n 's/.*"version": "\(.*\)".*/\1/p' web/package.json | head -n1)
arches=("$@")
((${#arches[@]})) || arches=(amd64 arm64)

if [[ ! -f web/dist/index.html || ${FAMILYTV_REBUILD_WEB:-} = 1 ]]; then
  (cd web && npm ci --no-audit --no-fund && npm run build)
fi
embed=backend/internal/webui/dist
find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +
cp -R web/dist/. "$embed/"
trap 'find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +' EXIT

out=dist-deb
rm -rf "$out" && mkdir -p "$out"
for arch in "${arches[@]}"; do
  root="$out/familytv_${version}_$arch"
  mkdir -p "$root/DEBIAN" "$root/usr/lib/familytv" "$root/usr/bin" "$root/usr/share/applications" \
    "$root/usr/share/icons/hicolor/192x192/apps" "$root/usr/share/icons/hicolor/512x512/apps" "$root/usr/share/doc/familytv"
  (cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=$version -X main.packaged=deb" -o "../$root/usr/lib/familytv/FamilyTV" ./cmd/desktop)
  ln -s ../lib/familytv/FamilyTV "$root/usr/bin/familytv"
  cp web/public/icon-192.png "$root/usr/share/icons/hicolor/192x192/apps/familytv.png"
  cp web/public/icon-512.png "$root/usr/share/icons/hicolor/512x512/apps/familytv.png"
  cat > "$root/usr/share/applications/familytv.desktop" <<'EOF'
[Desktop Entry]
Type=Application
Name=FamilyTV
Comment=Open the FamilyTV dashboard
Exec=/usr/lib/familytv/FamilyTV
Icon=familytv
Terminal=false
Categories=AudioVideo;Video;
EOF
  cat > "$root/usr/share/doc/familytv/copyright" <<'EOF'
FamilyTV
Source: https://github.com/JPLuker/FamilyTV

The app icon is Google's Material Design play-circle icon, under the
Apache License 2.0. See web/public/ICON-LICENSE.txt in the source.
EOF
  cp docs/desktop/READ-ME-FIRST.txt "$root/usr/share/doc/familytv/"
  size=$(du -sk "$root/usr" | cut -f1)
  cat > "$root/DEBIAN/control" <<EOF
Package: familytv
Version: $version
Architecture: $arch
Maintainer: FamilyTV <familytv@users.noreply.github.com>
Installed-Size: $size
Section: video
Priority: optional
Recommends: ffmpeg
Suggests: yt-dlp
Homepage: https://github.com/JPLuker/FamilyTV
Description: Parent-approved videos for your TVs and phones
 FamilyTV runs on this computer and plays only the videos a parent approves
 on TVs, tablets and phones at home or in a classroom. Open it from the app
 menu to set it up. It keeps running in the background and starts when you
 log in.
EOF
  cat > "$root/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if command -v update-desktop-database >/dev/null 2>&1; then update-desktop-database -q /usr/share/applications || true; fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then gtk-update-icon-cache -q -t /usr/share/icons/hicolor || true; fi
exit 0
EOF
  # On removal, stop FamilyTV for every user and take away the log-in entries
  # that point at this package's program. Families' data stays in their homes.
  cat > "$root/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = remove ]; then
  pkill -f '^/usr/lib/familytv/FamilyTV --background' 2>/dev/null || true
fi
exit 0
EOF
  cat > "$root/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = remove ] || [ "$1" = purge ]; then
  for entry in /home/*/.config/autostart/familytv.desktop /root/.config/autostart/familytv.desktop; do
    [ -f "$entry" ] || continue
    if grep -q '^Exec="/usr/lib/familytv/FamilyTV" --background$' "$entry"; then rm -f "$entry"; fi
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
