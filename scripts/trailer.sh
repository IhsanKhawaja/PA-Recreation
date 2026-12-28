#!/bin/bash
# Films the Orbitfall trailer: every shot drawn frame by frame at 120 frames a
# second, cut together with docs/trailer/trailer.m4a.
#
#   scripts/trailer.sh [OUT]            all of it (OUT: ~/Movies/Orbitfall trailer)
#   scripts/trailer.sh OUT 40-colossus  that shot again, then the cut
#
# Needs Go and ffmpeg. Shots that are there already are kept. Windows open and
# close by themselves; the screen must stay on and unlocked.
set -e -o pipefail
cd "$(dirname "$0")/.."; HERE=$PWD
OUT="${1:-$HOME/Movies/Orbitfall trailer}"; [ $# -gt 0 ] && shift
SIZE="${SIZE:-1920x1080}"; SCALE="${SCALE:-2}"
command -v ffmpeg >/dev/null || { echo "ffmpeg is missing (brew install ffmpeg)"; exit 1; }
if [ "$(uname)" = Darwin ] && [ -z "$AWAKE" ]; then AWAKE=1 exec caffeinate -dims "$HERE/scripts/trailer.sh" "$OUT" "$@"; fi
mkdir -p "$OUT/shots"; OUT=$(cd "$OUT" && pwd)
go build -o "$OUT/orbitfall-film" ./cmd/game
frames() { ffprobe -v error -select_streams v -show_entries stream=nb_frames -of csv=p=0 "$1" 2>/dev/null | tr -dc 0-9; }
"$OUT/orbitfall-film" -film list | grep -E "${ONLY:-.}" > "$OUT/shots.txt"
: > "$OUT/cut.txt"; : > "$OUT/report.txt"; S0=$(date +%s)
while read -r name want <&3; do
  f="$OUT/shots/$name.mp4"
  case " $* " in *" $name "*) mv -f "$f" "$OUT/shots/$name.before.mp4" 2>/dev/null || true ;; esac
  if [ "$(frames "$f")" != "$want" ]; then
    s=$(date +%s)
    "$OUT/orbitfall-film" -film "$name" -film-out "$OUT/shots" -film-size "$SIZE" -film-scale "$SCALE" </dev/null 2>&1 | sed '/^INFO/d;/^    >/d' | tee -a "$OUT/report.txt"
    got=$(frames "$f"); echo "$name: $got of $want frames in $(( $(date +%s) - s )) s" | tee -a "$OUT/report.txt"
    [ "$got" = "$want" ] || { echo "$name went wrong"; exit 1; }
  fi
  echo "file 'shots/$name.mp4'" >> "$OUT/cut.txt"
done 3< "$OUT/shots.txt"
echo "filmed in $(( $(date +%s) - S0 )) s" | tee -a "$OUT/report.txt"
cd "$OUT"; A="$HERE/docs/trailer/trailer.m4a"
BT="-color_primaries bt709 -color_trc bt709 -colorspace bt709 -movflags +faststart"
cutin() { ffmpeg -hide_banner -loglevel error -y -f concat -safe 0 -i cut.txt "$@"; }
# the master, for this computer
cutin -i "$A" -map 0:v -map 1:a -c:v libx264 -preset medium -crf 17 -pix_fmt yuv420p $BT -c:a copy "Orbitfall trailer 1080p120.mp4"
# two passes to a size: NAME MEGABYTES WIDTH
SECS=$(ffprobe -v error -show_entries format=duration -of csv=p=0 "Orbitfall trailer 1080p120.mp4")
sized() {
  rate=$(awk -v m="$2" -v s="$SECS" 'BEGIN { printf "%d", m*8000/s - 190 }')
  enc="-c:v libx265 -preset medium -tag:v hvc1 -b:v ${rate}k -pix_fmt yuv420p"
  cutin -map 0:v -vf "scale=$3:-2:flags=lanczos" $enc -x265-params "pass=1:stats=pass.log:log-level=error" -an -f null /dev/null
  cutin -i "$A" -map 0:v -map 1:a -vf "scale=$3:-2:flags=lanczos" $enc -x265-params "pass=2:stats=pass.log:log-level=error" $BT -c:a aac -b:a 160k "$1"
}
sized "orbitfall-trailer-1080p120.mp4" "${BIG:-88}" 1920
sized "orbitfall-trailer-720p120.mp4" "${SMALL:-27}" 1280
for f in "Orbitfall trailer 1080p120.mp4" orbitfall-trailer-1080p120.mp4 orbitfall-trailer-720p120.mp4; do
  echo "$f: $(frames "$f") frames, $(ffprobe -v error -select_streams v -show_entries stream=width,height,avg_frame_rate -of csv=p=0 "$f"), $(( $(wc -c < "$f") / 1000000 )) MB" | tee -a report.txt
done
echo "all done in $(( $(date +%s) - S0 )) s, in $OUT" | tee -a report.txt
