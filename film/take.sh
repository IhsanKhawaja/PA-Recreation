#!/bin/bash
# film/take.sh NAME [EVERY]: films one take into film/out/NAME.mp4. EVERY 60 draws only every 60th frame, for a look.
cd "$(dirname "$0")/.." || exit 1
name=$1 every=${2:-1}
case $name in near*) planet="Stone Rain";; far*) planet=film/farside.json;; *) echo "which take?"; exit 2;; esac
[ -x film/orbitfall-film ] || go build -o film/orbitfall-film ./cmd/game || exit 1
out=film/out; mkdir -p $out; rm -rf "$out/$name"; mkdir "$out/$name"
start=$(date +%s)
film/orbitfall-film -settings "$PWD/$out/settings.json" -window 1280x800 -look ${LOOK:-high} -film $name -film-out "$out/$name/" \
  -film-every $every -planet "$planet" -ai=false -fog=false -demo-engine moon -demo-engine-cam play > $out/$name.log 2>&1
r=$?; grep "^film " $out/$name.log; n=$(ls "$out/$name" | wc -l | tr -d ' ')
echo "$name: exit $r, $n frames, $(($(date +%s)-start)) s"; [ $r = 0 ] || { tail -5 $out/$name.log; exit $r; }
[ $every = 1 ] || exit 0
if command -v ffmpeg >/dev/null; then
  ffmpeg -y -loglevel error -framerate 60 -i "$out/$name/%05d.jpg" -vf "scale='min(1920,iw)':-2" -c:v libx264 -preset medium -crf ${CRF:-17} -pix_fmt yuv420p "$out/$name.mp4"
else
  swift film/encode.swift "$out/$name" "$out/$name.mp4"
fi && ls -lh "$out/$name.mp4"
