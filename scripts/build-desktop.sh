#!/usr/bin/env bash
# Builds the Montessori computer app for Windows, Mac and Linux into dist-desktop/.
# Each zip holds one program with the parent and viewer pages built in.
#   scripts/build-desktop.sh            build every system
#   scripts/build-desktop.sh linux/amd64   build one
set -euo pipefail
cd "$(dirname "$0")/.."
version=$(sed -n 's/.*"version": "\(.*\)".*/\1/p' web/package.json | head -n1)
targets=("$@")
((${#targets[@]})) || targets=(windows/amd64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64)

if [[ ! -f web/dist/index.html || ${MONTESSORI_REBUILD_WEB:-} = 1 ]]; then
  (cd web && npm ci --no-audit --no-fund && npm run build)
fi
embed=backend/internal/webui/dist
find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +
cp -R web/dist/. "$embed/"

out=dist-desktop
rm -rf "$out" && mkdir -p "$out"
for target in "${targets[@]}"; do
  os=${target%/*} arch=${target#*/}
  name=Montessori; [[ $os = windows ]] && name=Montessori.exe
  label=$os; [[ $os = darwin ]] && label=mac
  dir="$out/Montessori-$version-$label-$arch"
  mkdir -p "$dir"
  flags="-s -w -X main.version=$version"
  # No console window on Windows: Montessori runs in the background there.
  [[ $os = windows ]] && flags="$flags -H=windowsgui"
  (cd backend && CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "$flags" -o "../$dir/$name" ./cmd/desktop)
  cp docs/desktop/READ-ME-FIRST.txt "$dir/"
  (cd "$out" && rm -f "${dir##*/}.zip" && zip -qr "${dir##*/}.zip" "${dir##*/}")
  echo "Built $dir"
done
find "$embed" -mindepth 1 ! -name README.txt -exec rm -rf {} +
