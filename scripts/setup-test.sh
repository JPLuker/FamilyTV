#!/usr/bin/env bash
# Checks setup.sh's answers and .env handling without starting Montessori.
set -euo pipefail
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir -p "$tmp/videos/Shows"
touch "$tmp/videos/Shows/a.mp4"
env="$tmp/env"
printf 'MONTESSORI_SECURE_COOKIES=true\n# keep me\nOTHER=1\n' > "$env"
./setup.sh --yes --no-start --local --port 18099 --media "$tmp/videos/" --env-file "$env" </dev/null > "$tmp/out"
grep -qx "MONTESSORI_MEDIA_ROOT=\"$tmp/videos\"" "$env"
grep -qx 'MONTESSORI_BIND_ADDRESS="127.0.0.1"' "$env"
grep -qx 'MONTESSORI_PORT="18099"' "$env"
grep -qx 'MONTESSORI_SECURE_COOKIES=true' "$env"
grep -qx '# keep me' "$env" && grep -qx 'OTHER=1' "$env"
grep -q '1 videos found' "$tmp/out"
grep -q 'http://127.0.0.1:18099' "$tmp/out"
# Running again keeps the answers and changes only what's asked.
./setup.sh --yes --no-start --port 18098 --env-file "$env" </dev/null > "$tmp/out"
test "$(grep -c '^MONTESSORI_MEDIA_ROOT=' "$env")" = 1
grep -qx "MONTESSORI_MEDIA_ROOT=\"$tmp/videos\"" "$env"
grep -qx 'MONTESSORI_PORT="18098"' "$env"
grep -qx 'MONTESSORI_BIND_ADDRESS="127.0.0.1"' "$env"
# Compose reads the file setup wrote.
test "$(docker compose --env-file "$env" -f compose.yaml config --format json | jq -r '.services.api.ports[0].published')" = 18098
# A missing folder stops with a plain message.
if ./setup.sh --yes --no-start --media "$tmp/nope" --env-file "$env" </dev/null 2> "$tmp/err"; then exit 1; fi
grep -q "doesn't exist" "$tmp/err"
echo "setup.sh checks passed"
