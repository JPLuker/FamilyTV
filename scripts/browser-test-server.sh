#!/usr/bin/env bash
set -eu
cd "$(dirname "$0")/.."
state=$(mktemp -d)
trap 'rm -rf "$state"' EXIT
if [[ -n ${MONTESSORI_TEST_IMAGE:-} ]]; then
  # Run fixture generation as the workspace owner so cleanup works on the host.
  ffmpeg() {
    docker run --rm --network none --user "$(id -u):$(id -g)" \
      --volume "$state:$state" --entrypoint ffmpeg "$MONTESSORI_TEST_IMAGE" "$@"
  }
else
  (cd backend && go build -o "$state/server" ./cmd/server)
fi
mkdir -p "$state/media/Lessons/Season one"
ffmpeg -v error -f lavfi -i color=c=blue:s=64x64:d=4 -c:v libvpx -threads 1 "$state/media/forest.webm"
printf "WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nForest\n" > "$state/media/forest.vtt"
# Small original fixtures exercise season and playlist ordering through the real scanner.
for entry in 'Sesame Street S01E03 C' 'Sesame Street S01E01 A' 'Sesame Street S00E01 Special' 'Lesson A' 'Lesson Z'; do
  ffmpeg -v error -i "$state/media/forest.webm" -f lavfi -i sine=duration=4 -map 0:v -map 1:a -c:v copy -c:a libopus -metadata title="$entry" "$state/media/$entry.webm"
done
printf '%s' '{"title":"Lesson A","channel":"Crash Course","playlist_title":"Science","playlist_index":2}' > "$state/media/Lesson A.info.json"
printf '%s' '{"title":"Lesson Z","channel":"Crash Course","playlist_title":"Science","playlist_index":1}' > "$state/media/Lesson Z.info.json"
cp "$state/media/forest.vtt" "$state/media/Lesson Z.vtt"
# A stand-in for yt-dlp, so the YouTube screen runs without reaching YouTube.
mkdir -p "$state/fixtures" "$state/downloads"
chmod 777 "$state/downloads"
ffmpeg -v error -f lavfi -i color=c=green:s=64x64:d=3 -c:v libvpx -threads 1 "$state/fixtures/birds.webm"
fixtures="$state/fixtures"
[[ -n ${MONTESSORI_TEST_IMAGE:-} ]] && fixtures=/fixtures
cat > "$state/fixtures/yt-dlp" <<FAKE
#!/bin/sh
dir=""; link=""; next=""; after=""
for a in "\$@"; do
  [ -n "\$after" ] && link="\$a"
  [ "\$a" = "--" ] && after=1
  if [ "\$next" = P ] && [ -z "\$dir" ]; then case "\$a" in temp:*) ;; *) dir="\$a";; esac; fi
  next=""; [ "\$a" = "-P" ] && next=P
done
id="\${link##*v=}"
echo "MONTESSORI-TITLE \$id NA NA Backyard birds"
echo "MONTESSORI-PROGRESS 5 10 NA 1" >&2
cp "$fixtures/birds.webm" "\$dir/\$id.webm"
printf '{"id":"%s","title":"Backyard birds","channel":"Family Nature Club"}' "\$id" > "\$dir/\$id.info.json"
echo "\$id"
FAKE
chmod 755 "$state/fixtures/yt-dlp"
# Only the test server sees this unavailable upstream. Go build has already completed.
export HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY=127.0.0.1,localhost
export MONTESSORI_SCAN_ON_START=false
export MONTESSORI_MEDIA_DIR="$state/media" MONTESSORI_DOWNLOAD_DIR="$state/downloads" MONTESSORI_YTDLP="$state/fixtures/yt-dlp"
export MONTESSORI_STATE_PATH="$state/state.json" MONTESSORI_WEB_DIR="$PWD/web/dist" MONTESSORI_LISTEN=127.0.0.1:17881
if [[ -n ${MONTESSORI_TEST_IMAGE:-} ]]; then
  container=$(docker run -d --rm --publish 127.0.0.1:17881:8080 \
    --volume "$state/media:/media:ro" --env MONTESSORI_MEDIA_DIR=/media --env MONTESSORI_SCAN_ON_START \
    --volume "$state/fixtures:/fixtures:ro" --volume "$state/downloads:/downloads" --env MONTESSORI_YTDLP=/fixtures/yt-dlp \
    --env HTTPS_PROXY --env NO_PROXY "$MONTESSORI_TEST_IMAGE")
  trap 'docker stop "$container" >/dev/null 2>&1 || true; rm -rf "$state"' EXIT
  trap 'exit 0' TERM INT
  docker wait "$container" &
  wait "$!"
else
  "$state/server" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' TERM INT
  wait "$pid"
fi
