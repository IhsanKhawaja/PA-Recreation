#!/bin/bash
# Films the match in docs/practice-match again: replays its pointer, clicks and
# keys, draws every frame at 60 a second on High, and adds the game's sound.
#
#   scripts/film-match.sh [OUT]     OUT: ~/Movies/Orbitfall practice match
#
# Needs Go and ffmpeg, installs nothing and sends nothing anywhere. Windows
# open and close by themselves; the screen must stay on and unlocked. Videos
# that are there already are kept, so a run that was stopped carries on.
#
# It stops before filming if the match does not come out the same here.
set -e -o pipefail
cd "$(dirname "$0")/.."; HERE=$PWD
OUT="${1:-$HOME/Movies/Orbitfall practice match}"
LOOK="${LOOK:-high}"; SCALE="${SCALE:-2}"   # 2 = the smoothest edges
PARTS="${PARTS:-6}"; MB="${MB:-28}"         # the phone copy: how many parts, of how many MB
FROM="${FROM:-1}"; TO="${TO:-}"             # frames, to try it on a few
CHUNK=3600
for t in go ffmpeg ffprobe; do command -v $t >/dev/null || { echo "$t is missing"; exit 1; }; done
if [ "$(uname)" = Darwin ] && [ -z "$AWAKE" ]; then AWAKE=1 exec caffeinate -dims "$HERE/scripts/film-match.sh" "$OUT"; fi
mkdir -p "$OUT/work"; OUT=$(cd "$OUT" && pwd); W="$OUT/work"; D="$HERE/docs/practice-match"
say() { echo "$*" | tee -a "$OUT/report.txt"; }
: > "$OUT/report.txt"; S0=$(date +%s)
frames() { ffprobe -v error -select_streams v -show_entries stream=nb_frames -of csv=p=0 "$1" 2>/dev/null | tr -dc 0-9; }
go build ${TAGS:+-tags $TAGS} -o "$W/orbitfall-match" ./cmd/game
gzip -dc "$D/input.log.gz" > "$W/input.log"
N=$(wc -l < "$W/input.log" | tr -dc 0-9); TO="${TO:-$N}"
game() { ${RUN:-} "$W/orbitfall-match" -look "$LOOK" -look-scale "$SCALE" -play-log "$W/input.log" -play-orders "$D/orders.jsonl" "$@" </dev/null; }

say "commit $(git rev-parse --short HEAD), $(uname -sm), look $LOOK at scale $SCALE"
if [ ! -f "$W/checked" ]; then
  echo "replaying the match without drawing it"
  game -play-check "$W/check.txt" -play-sounds "$W/heard.txt" > "$W/check.log" 2>&1 || { tail -5 "$W/check.log"; exit 1; }
  col() { cut -d' ' -f"$1" "$2"; }
  if ! cmp -s <(col 1-4 "$D/check.txt") <(col 1-4 "$W/check.txt"); then
    say "STOP: the match does not come out the same on this computer, so nothing was filmed."
    say "first difference (frame, tick, units, state; < as played, > here):"
    diff <(col 1-4 "$D/check.txt") <(col 1-4 "$W/check.txt") | sed -n 1,4p | tee -a "$OUT/report.txt"
    exit 2
  fi
  other=$(paste -d' ' <(col 5 "$D/check.txt") <(col 5 "$W/check.txt") | awk '$1 != $2' | wc -l | tr -dc 0-9)
  say "the match comes out the same here: all $(wc -l < "$W/check.txt" | tr -dc 0-9) checks (camera or selection a hair off in $other of them: rounding, seen only in the picture)"
  touch "$W/checked"
fi

for ((c = (FROM-1)/CHUNK; c*CHUNK < TO; c++)); do
  a=$((c*CHUNK+1)); b=$((a+CHUNK-1)); [ $a -lt $FROM ] && a=$FROM; [ $b -gt $TO ] && b=$TO
  f=$(printf "$W/c-%03d.mp4" $c)
  [ "$(frames "$f")" = $((b-a+1)) ] || { FIRST=$a; break; }
done
if [ -n "$FIRST" ]; then # the first video that is missing, and all after it
  s=$(date +%s); echo "filming frames $FIRST to $TO"
  game -play-film "$W/c-%03d.mp4" -play-from "$FIRST" -play-to "$TO" -play-chunk $CHUNK -play-enc "-c:v libx264 -preset veryfast -crf 12" 2>&1 | grep --line-buffered '^film\|^play' | tee -a "$W/film.log"
  say "filmed $((TO-FIRST+1)) frames in $(( $(date +%s) - s )) s; frames the same as the one before: $(grep 'film done' "$W/film.log" | tail -1 | sed 's/.*drawn, \([0-9]*\) the same.*/\1/')"
fi
cd "$W"; : > cut.txt; got=0
for ((c = (FROM-1)/CHUNK; c*CHUNK < TO; c++)); do
  f=$(printf 'c-%03d.mp4' $c); echo "file '$f'" >> cut.txt; got=$((got+$(frames "$f")))
done
[ "$got" = $((TO-FROM+1)) ] || { say "STOP: $got frames filmed, not $((TO-FROM+1))"; exit 1; }
"$W/orbitfall-match" -play-mix "heard.txt,$N,sound.wav"
SKIP=$(awk -v f="$FROM" 'BEGIN { printf "%.4f", (f-1)/60 }'); LEN=$(awk -v n="$got" 'BEGIN { printf "%.4f", n/60 }')

BT="-pix_fmt yuv420p -color_primaries bt709 -color_trc bt709 -colorspace bt709 -movflags +faststart"
ff() { ffmpeg -hide_banner -loglevel error -y "$@" </dev/null; }
MASTER="$OUT/Orbitfall practice match.mp4"
echo "joining"
ff -f concat -safe 0 -i cut.txt -ss "$SKIP" -i sound.wav -map 0:v -map 1:a -t "$LEN" -c:v libx264 -preset medium -crf 17 $BT -c:a aac -ar 48000 -b:a 160k "$MASTER"
per=$(( (got + PARTS - 1) / PARTS ))
for ((i = 0; i < PARTS; i++)); do
  at=$(awk -v n=$((i*per)) 'BEGIN { printf "%.4f", n/60 }')
  n=$(( got - i*per < per ? got - i*per : per ))
  rate=$(awk -v m="$MB" -v n="$n" 'BEGIN { r = m*8000/(n/60)*0.97 - 100; if (r > 6000) r = 6000; printf "%d", r }')
  p="$OUT/orbitfall-practice-match"; [ "$PARTS" -gt 1 ] && p="$p-part-$((i+1))"
  echo "phone copy, part $((i+1)) of $PARTS"
  cut=(-ss "$at" -i "$MASTER" -frames:v "$n")
  enc="-c:v libx265 -preset medium -tag:v hvc1 -b:v ${rate}k"
  ff "${cut[@]}" -map 0:v $enc -x265-params "pass=1:stats=pass.log:log-level=error" -an -f null /dev/null
  ff "${cut[@]}" -map 0:v -map 0:a -t "$(awk -v n="$n" 'BEGIN { printf "%.4f", n/60 }')" $enc -x265-params "pass=2:stats=pass.log:log-level=error" $BT -c:a aac -b:a 96k "$p.mp4"
done
for f in "$MASTER" "$OUT"/orbitfall-practice-match*.mp4; do
  say "$(basename "$f"): $(frames "$f") frames, $(ffprobe -v error -select_streams v -show_entries stream=width,height,avg_frame_rate -of csv=p=0 "$f"), $(( $(wc -c < "$f") / 1000000 )) MB"
done
say "all done in $(( $(date +%s) - S0 )) s, in $OUT"
