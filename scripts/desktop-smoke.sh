#!/usr/bin/env bash
# Starts a built FamilyTV computer app with a fresh settings folder, makes the
# parent account, points it at a folder with one test video and checks the
# scan imports it. Runs on Linux, macOS and Windows (Git Bash).
#   scripts/desktop-smoke.sh path/to/FamilyTV[.exe]
set -euo pipefail
app=$1
work=$(mktemp -d)
export HOME="$work/home" XDG_CONFIG_HOME="$work/config" APPDATA="$work/appdata" FAMILYTV_NO_BROWSER=1
mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$APPDATA" "$work/videos/Cartoons"
ffmpeg -loglevel error -f lavfi -i color=c=blue:s=64x64:d=2 -c:v mpeg4 "$work/videos/Cartoons/Blue.mp4"
native() { if command -v cygpath >/dev/null; then cygpath -w "$1"; else printf '%s' "$1"; fi; }

"$app" > "$work/app.log" 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null || true; cat "$work/app.log"' EXIT
base=http://127.0.0.1:8080
for _ in $(seq 1 60); do curl -fsS "$base/api/health" >/dev/null 2>&1 && break; sleep 1; done
curl -fsS "$base/api/health" | grep -q FamilyTV
curl -fsS "$base/" | grep -q 'id="root"'
grep -q "FamilyTV is running" "$work/app.log"

jar="$work/cookies"
curl -fsS -X POST "$base/api/setup" -H 'Content-Type: application/json' -d '{"password":"correct horse battery staple"}' >/dev/null
curl -fsS -c "$jar" -X POST "$base/api/login" -H 'Content-Type: application/json' -d '{"password":"correct horse battery staple","pin":""}' >/dev/null
curl -fsS -b "$jar" "$base/api/media/places" | tee "$work/places.json"
grep -q '"video_tools":true' "$work/places.json"
videos=$(native "$work/videos")
body=$(python3 -c 'import json,sys;print(json.dumps({"path":sys.argv[1]}))' "$videos" 2>/dev/null || python -c 'import json,sys;print(json.dumps({"path":sys.argv[1]}))' "$videos")
curl -fsS -b "$jar" -X PUT "$base/api/media/places" -H 'Content-Type: application/json' -d "$body"
echo
curl -fsS -b "$jar" "$base/api/media/library-folder" | grep -q Cartoons
curl -fsS -b "$jar" -X PUT "$base/api/media/library-folder" -H 'Content-Type: application/json' -d '{"path":"Cartoons"}' >/dev/null
for _ in $(seq 1 60); do
  status=$(curl -fsS -b "$jar" "$base/api/media/library-scan")
  if grep -q '"running":false' <<<"$status" && grep -q '"finished":[1-9]' <<<"$status"; then break; fi
  sleep 1
done
echo "$status"
grep -q '"imported":1' <<<"$status"
curl -fsS -b "$jar" "$base/api/media" | grep -q '"Blue"' || curl -fsS -b "$jar" "$base/api/media" | grep -qi 'blue'
# The settings folder keeps the choice for the next start.
find "$work" -name settings.json -exec cat {} \; | grep -q media_dir
echo "Desktop smoke test passed."
