#!/usr/bin/env bash
# Checks a built Montessori computer app the way a family uses it, with a fresh
# home folder: double-click (install, start with the computer, run in the
# background), download FFmpeg once the parent confirms, make the parent account, scan a test video,
# answer over HTTPS for TVs, stop, open again, and remove.
# Runs on Linux, macOS and Windows (Git Bash).
#   scripts/desktop-smoke.sh path/to/Montessori[.exe]
set -euo pipefail
app=$1
work=$(mktemp -d)
native() { if command -v cygpath >/dev/null; then cygpath -w "$1"; else printf '%s' "$1"; fi; }
export HOME="$work/home" XDG_CONFIG_HOME="$work/config" APPDATA="$work/appdata" LOCALAPPDATA="$work/localappdata"
export MONTESSORI_NO_BROWSER=1 MONTESSORI_NO_DIALOG=1
mkdir -p "$HOME" "$XDG_CONFIG_HOME" "$APPDATA" "$LOCALAPPDATA" "$work/videos/Cartoons"
case "$(uname -s)" in
  Linux) data="$XDG_CONFIG_HOME/Montessori" program="$data/app/Montessori" entry="$XDG_CONFIG_HOME/autostart/montessori.desktop" ext=""
    menu="$HOME/.local/share/applications/montessori.desktop" ;;
  Darwin) data="$HOME/Library/Application Support/Montessori" program="$data/app/Montessori" entry="$HOME/Library/LaunchAgents/com.montessori.computer.plist" ext=""
    menu="$HOME/Applications/Montessori.app/Contents/MacOS/Montessori" ;;
  *) data="$APPDATA/Montessori" program="$LOCALAPPDATA/Programs/Montessori/Montessori.exe" entry="" ext=".exe"
    menu="$APPDATA/Microsoft/Windows/Start Menu/Programs/Montessori.lnk" ;;
esac
autostart_on() {
  if [[ -n $entry ]]; then [[ -f $entry ]] && grep -q -- --background "$entry"
  else reg query 'HKCU\Software\Microsoft\Windows\CurrentVersion\Run' //v Montessori 2>/dev/null | grep -q -- --background; fi
}
base=http://127.0.0.1:8080
up() { curl -fsS --max-time 2 "$base/api/health" 2>/dev/null | grep -q Montessori; }
wait_down() { for _ in $(seq 1 40); do up || return 0; sleep 0.5; done; echo "Montessori didn't stop"; return 1; }
finish() {
  status=$?
  if [[ -f "$data/control-token" ]]; then curl -fsS -X POST -H "X-Montessori-Control: $(cat "$data/control-token")" "$base/api/computer/quit" >/dev/null 2>&1 || true; fi
  [[ -z $entry ]] && reg delete 'HKCU\Software\Microsoft\Windows\CurrentVersion\Run' //v Montessori //f >/dev/null 2>&1 || true
  if [[ $status != 0 ]]; then cat "$work/launch.log" "$data/montessori.log" 2>/dev/null || true; fi
}
trap finish EXIT

# 1. Double-click: it installs itself, starts in the background and returns.
"$app" > "$work/launch.log" 2>&1
cat "$work/launch.log"
grep -q "running in the background" "$work/launch.log"
[[ -x $program ]] || { echo "Montessori wasn't installed at $program"; exit 1; }
autostart_on || { echo "Montessori won't start with the computer"; exit 1; }
# It can be found again in the Start menu, Launchpad or the app menu.
[[ -f $menu ]] || { echo "Montessori isn't in the app menu: $menu"; exit 1; }
up
curl -fsS "$base/" | grep -q 'id="root"'
# TVs use HTTPS with Montessori's own certificate.
curl -fsSk https://127.0.0.1:8443/api/health | grep -q Montessori
grep -q '"tls_port": 8443' "$data/settings.json"
grep -q "is running at" "$data/montessori.log"

# 2. Parent account. FFmpeg waits for the parent, who sees its license first.
jar="$work/cookies"
curl -fsS -X POST "$base/api/setup" -H 'Content-Type: application/json' -d '{"password":"correct horse battery staple"}' >/dev/null
curl -fsS -c "$jar" -X POST "$base/api/login" -H 'Content-Type: application/json' -d '{"password":"correct horse battery staple","pin":""}' >/dev/null
sleep 2
curl -fsS -b "$jar" "$base/api/media/places" > "$work/places.json"
if ! grep -q '"video_tools_status":"ready"' "$work/places.json"; then
  grep -q '"video_tools_status":"missing"' "$work/places.json" || { echo "FFmpeg started without the parent"; cat "$work/places.json"; exit 1; }
  grep -q 'GNU General Public License, version 3' "$work/places.json"
  curl -fsS -b "$jar" -X POST "$base/api/computer/video-tools" >/dev/null
fi
for _ in $(seq 1 180); do
  curl -fsS -b "$jar" "$base/api/media/places" > "$work/places.json"
  grep -q '"video_tools_status":"downloading"' "$work/places.json" || break
  sleep 1
done
cat "$work/places.json"; echo
grep -q '"video_tools_status":"ready"' "$work/places.json"
ffmpeg="$(dirname "$program")/ffmpeg/ffmpeg$ext"
[[ -x $ffmpeg ]] || ffmpeg=$(command -v ffmpeg)  # already on this computer, so nothing was downloaded
"$ffmpeg" -loglevel error -f lavfi -i color=c=blue:s=64x64:d=2 -c:v mpeg4 "$work/videos/Cartoons/Blue.mp4"

# 3. Choose the videos folder and scan.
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
curl -fsS -b "$jar" "$base/api/media" | grep -qi 'blue'
grep -q media_dir "$data/settings.json"

# 4. Stop from the dashboard, then open it again.
curl -fsS -b "$jar" "$base/api/admin" | grep -q '"autostart":true'
curl -fsS -b "$jar" -X POST "$base/api/computer/stop" >/dev/null
wait_down
# On a Mac, open it again the way Launchpad does, through the app it added.
if [[ $(uname -s) = Darwin ]]; then "$menu" > "$work/launch.log" 2>&1; else "$app" > "$work/launch.log" 2>&1; fi
up

# 5. Remove: it stops, won't start with the computer, and the program goes.
#    The family's data stays unless they ask for it to go too.
curl -fsS -b "$jar" -X POST "$base/api/computer/remove" -H 'Content-Type: application/json' -d '{"delete_data":false}' >/dev/null
wait_down
if autostart_on; then echo "Montessori still starts with the computer"; exit 1; fi
[[ ! -e $menu ]] || { echo "Montessori is still in the app menu"; exit 1; }
for _ in $(seq 1 20); do [[ -e $program ]] || break; sleep 1; done
[[ ! -e $program ]] || { echo "the program wasn't removed"; exit 1; }
[[ -f "$data/montessori.json" ]] || { echo "the family's data was deleted"; exit 1; }
echo "Desktop smoke test passed."
