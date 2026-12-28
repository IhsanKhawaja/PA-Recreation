# Check of the night's client work: what to run on the Mac

Only building, running and recording. Install nothing and leave the player's settings file and installed app alone.
Results go to branch `measure-results/night-check`, in `docs/measure/results/<short commit>/`, with a short `README.md`
(which Mac, macOS and settings).

```sh
go build -o /tmp/orbitfall-night ./cmd/game
```

`G` is `/tmp/orbitfall-night -mute -settings S -seed 5`, where `S` is the baseline settings file (vsync off, `fps_cap` 0,
MSAA on, 1280x800). `R` is the results folder. Every run times itself, writes its report and quits. Eight runs, under
four minutes. The window should be in front and nothing else heavy running.

```sh
for q in high low; do
  G -horde tiny   -horde-cam front -look $q -horde-warm 6 -horde-select -perf 20 -perf-out R/tiny-front-$q-selected.txt
  G -horde tiny   -horde-cam army  -look $q -perf 20 -perf-out R/tiny-army-$q.txt
  G -horde large  -horde-cam front -look $q -perf 20 -perf-out R/large-front-$q.txt
  G -horde titans -horde-cam front -look $q -perf 20 -perf-out R/titans-front-$q.txt -fog=false
done
```

Then the app's icon, without installing anything:

```sh
scripts/macapp.sh --no-install
iconutil -c iconset -o /tmp/orbitfall-night.iconset dist/Orbitfall.app/Contents/Resources/Orbitfall.icns; ls -l /tmp/orbitfall-night.iconset
qlmanage -t -s 256 -o /tmp dist/Orbitfall.app
```

Say in the README whether the script finished, which files `iconutil` wrote, and what the 16 and 32 pixel ones look
like (a planet on a dark tile, or garbled). Put the 16, 32 and 256 pixel pictures in `R`. Delete `dist` afterwards.
