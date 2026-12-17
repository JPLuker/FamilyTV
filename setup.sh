#!/usr/bin/env bash
# Montessori setup: answers a few questions, writes .env, starts Montessori and
# prints the address to open on your phone. Safe to run again; it keeps your
# answers and only changes what you change.
#
#   ./setup.sh                 ask questions
#   ./setup.sh --yes           accept the suggested answers
#   ./setup.sh --media DIR --port N --lan|--local --yes --no-start --env-file FILE
set -euo pipefail
cd "$(dirname "$0")"

env_file=.env
media="" port="" reach="" assume_yes=false start=true
while (($#)); do
  case $1 in
    --media) media=$2; shift ;;
    --port) port=$2; shift ;;
    --lan) reach=lan ;;
    --local) reach=local ;;
    --yes|-y) assume_yes=true ;;
    --no-start) start=false ;;
    --env-file) env_file=$2; shift ;;
    -h|--help) sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 2 ;;
  esac
  shift
done

say() { printf '%s\n' "$*"; }
step() { printf '\n== %s\n' "$*"; }
fail() { printf 'Setup stopped: %s\n' "$*" >&2; exit 1; }

# Read a value already in .env, without running the file.
current() { [[ -f $env_file ]] && sed -n "s/^$1=//p" "$env_file" | tail -n1 | sed 's/^"\(.*\)"$/\1/' || true; }
ask() { # ask "question" default -> answer
  local answer
  if $assume_yes || [[ ! -t 0 ]]; then printf '%s\n' "$2"; return; fi
  read -r -p "$1 [$2]: " answer
  printf '%s\n' "${answer:-$2}"
}
set_env() { # set_env KEY VALUE, keeping every other line
  local tmp
  tmp=$(mktemp)
  [[ -f $env_file ]] && grep -v "^$1=" "$env_file" > "$tmp" || true
  printf '%s="%s"\n' "$1" "$2" >> "$tmp"
  mv "$tmp" "$env_file"
}
port_free() { ! (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
lan_address() {
  local a=""
  command -v ip >/dev/null && a=$(ip -4 route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p' | head -n1 || true)
  [[ -z $a ]] && command -v hostname >/dev/null && a=$(hostname -I 2>/dev/null | awk '{print $1}' || true)
  printf '%s\n' "$a"
}

step "Checking Docker"
command -v docker >/dev/null || fail "Docker isn't installed. Install Docker Engine with the Compose plugin, then run ./setup.sh again."
docker compose version >/dev/null 2>&1 || fail "Docker Compose isn't available. Install the Docker Compose plugin, then run ./setup.sh again."
docker info >/dev/null 2>&1 || fail "Docker isn't running, or this user can't use it. Try: sudo ./setup.sh"
say "Docker is ready."
snap=false
if command -v snap >/dev/null && snap list docker >/dev/null 2>&1; then
  snap=true
  say "Docker is installed as a Snap, so Montessori adds the Snap settings from compose.snap.yaml."
fi

step "Your videos"
if [[ -z $media ]]; then
  media=$(current MONTESSORI_MEDIA_ROOT)
fi
if [[ -z $media ]]; then
  # Offer the folders a Plex, Jellyfin or Emby container already uses.
  mapfile -t found < <(
    docker ps --format '{{.Names}} {{.Image}}' 2>/dev/null | grep -Ei 'plex|jellyfin|emby' | cut -d' ' -f1 |
      while read -r name; do
        docker inspect "$name" --format '{{range .Mounts}}{{.Source}}|{{.Destination}}{{"\n"}}{{end}}' 2>/dev/null
      done | grep -Eiv '\|/(config|transcode|cache|data/transcodes|dev|etc|tmp|var/run)' | cut -d'|' -f1 | grep . | sort -u
  )
  if ((${#found[@]})); then
    say "These folders are shared with your media server:"
    for i in "${!found[@]}"; do say "  $((i + 1)). ${found[$i]}"; done
    pick=$(ask "Choose a number, or type a folder path" 1)
    if [[ $pick =~ ^[0-9]+$ ]] && ((pick >= 1 && pick <= ${#found[@]})); then media=${found[$((pick - 1))]}; else media=$pick; fi
  else
    media=$(ask "Folder with your videos (MP4, MKV or WebM)" "$PWD/media")
  fi
fi
media=${media%/}
[[ $media = /* ]] || media="$PWD/${media#./}"
if [[ ! -d $media ]]; then
  [[ $media = "$PWD/media" ]] && mkdir -p "$media" || fail "The folder $media doesn't exist. Check the path and run ./setup.sh again."
fi
count=$(find "$media" -maxdepth 4 -type f \( -iname '*.mp4' -o -iname '*.m4v' -o -iname '*.mkv' -o -iname '*.webm' \) 2>/dev/null | head -n 1000 | wc -l || true)
say "Using $media ($count videos found near the top). Montessori only reads this folder."

step "Who can reach Montessori"
lan=$(lan_address)
if [[ -z $reach ]]; then
  case $(current MONTESSORI_BIND_ADDRESS) in
    127.0.0.1) reach=local ;;
    "") reach=$([[ -n $lan ]] && echo lan || echo local) ;;
    *) reach=lan ;;
  esac
  if [[ -n $lan ]]; then
    answer=$(ask "Let phones and TVs on your Wi-Fi open Montessori? (y/n)" "$([[ $reach = lan ]] && echo y || echo n)")
    [[ $answer =~ ^[Yy] ]] && reach=lan || reach=local
  fi
fi
if [[ $reach = lan && -z $lan ]]; then
  say "Couldn't find this server's network address, so Montessori stays on this computer for now."
  reach=local
fi
bind=127.0.0.1
[[ $reach = lan ]] && bind=$lan

if [[ -z $port ]]; then
  port=$(current MONTESSORI_PORT)
  running=$(docker compose ps -q api 2>/dev/null || true)
  if [[ -z $port ]] || { [[ -z $running ]] && ! port_free "$port"; }; then
    for candidate in 8080 8095 18080 18081 18082 18083; do
      if port_free "$candidate"; then port=$candidate; break; fi
    done
  fi
  [[ -n $port ]] || fail "No free port found. Run ./setup.sh --port NUMBER with a free port."
fi
[[ $port =~ ^[0-9]+$ ]] && ((port > 0 && port < 65536)) || fail "The port must be a number from 1 to 65535."

set_env MONTESSORI_MEDIA_ROOT "$media"
set_env MONTESSORI_BIND_ADDRESS "$bind"
set_env MONTESSORI_PORT "$port"
[[ -n $(current MONTESSORI_SECURE_COOKIES) ]] || set_env MONTESSORI_SECURE_COOKIES false
if $snap; then set_env COMPOSE_FILE "compose.yaml:compose.snap.yaml"; fi
say "Saved your answers in $env_file."

address="http://$bind:$port"
if ! $start; then
  say "Not starting Montessori (--no-start). When you're ready: docker compose up -d --build"
  say "Address: $address"
  exit 0
fi

step "Starting Montessori (the first start builds it and takes a few minutes)"
docker compose --env-file "$env_file" up -d --build
for _ in $(seq 1 90); do
  if curl -fsS "http://127.0.0.1:$port/api/health" >/dev/null 2>&1 || curl -fsS "$address/api/health" >/dev/null 2>&1; then
    ready=true
    break
  fi
  sleep 2
done
[[ ${ready:-false} = true ]] || fail "Montessori didn't answer. See what went wrong with: docker compose logs --tail=50 api db"

step "Montessori is running"
if [[ $reach = lan ]]; then
  say "On your phone, connected to the same Wi-Fi, open:"
  say ""
  say "    $address"
  say ""
  if command -v qrencode >/dev/null; then qrencode -t ansiutf8 "$address"; fi
  say "Create your parent account there, and Montessori walks you through the rest."
  say "TVs need an HTTPS address. The setup guide's \"Connect your phone and TV\" section covers that."
else
  say "Open $address in a browser on this computer to create your parent account."
  say "From another computer, use an SSH tunnel: ssh -L $port:127.0.0.1:$port user@this-server"
fi
