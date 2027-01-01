#!/bin/bash
# film/burner.sh NAME [EVERY]: films one take into film/out/NAME.mp4. EVERY 60 draws only every 60th frame, for a look.
cd "$(dirname "$0")/.." || exit 1
name=$1 every=${2:-1} fog=false
case $name in
  burn1) stage=film-burner-walk;;
  burn2|burn3|burn4|burn6|burn7) stage=film-burner;;
  burn5a) stage=film-burner-radar;;
  burn5b) stage=film-burner-radar fog=true;;
  *) echo "which take?"; exit 2;;
esac
bin=${BIN:-film/orbitfall-film}
[ -x $bin ] || go build -o $bin ./cmd/game || exit 1
out=film/out; mkdir -p $out; rm -rf "$out/$name"; mkdir "$out/$name"
film=$name; case $name in burn5*) film=burn5;; esac
start=$(date +%s)
$bin -settings "$PWD/$out/settings.json" -window ${SIZE:-1280x800} -look ${LOOK:-high} ${SCALE:+-look-scale $SCALE} -film $film -film-out "$out/$name/" -film-wav "$out/$name.wav" \
  -film-every $every -ai=false -fog=$fog -demo-stage $stage > $out/$name.log 2>&1
r=$?; grep "^film " $out/$name.log; n=$(ls "$out/$name" | wc -l | tr -d ' ')
echo "$name: exit $r, $n frames, $(($(date +%s)-start)) s"; [ $r = 0 ] || { tail -5 $out/$name.log; exit $r; }
[ $every = 1 ] || exit 0
ffmpeg -y -loglevel error -framerate 60 -i "$out/$name/%05d.jpg" -i "$out/$name.wav" -vf "scale='min(1920,iw)':-2" -c:v libx264 -preset medium -crf ${CRF:-19} -pix_fmt yuv420p -c:a aac -b:a 192k -shortest "$out/$name.mp4" && ls -lh "$out/$name.mp4"
