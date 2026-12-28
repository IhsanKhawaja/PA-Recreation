# Huge armies on the largest designed planet: what to run on the Mac

Only building, running and recording. Install nothing and leave the player's settings file, saved planets and installed
app alone. Results go to branch `measure-results/planet-hordes`, in `docs/measure/results/<short commit>/`, with a short
`README.md` (which Mac, macOS and settings, and a table of the runs). Nine runs of about 30 seconds.

```sh
go build -o /tmp/orbitfall-hordes ./cmd/game
```

`S` is the baseline settings file (vsync off, `fps_cap` 0, MSAA on, 1280x800), `R` the results folder. Every run stages a
battle between two moving, fighting armies, times itself and quits. The window should be in front and nothing else heavy
running. `titans` is on a planet with less sea because its armies need the ground.

```sh
G="/tmp/orbitfall-hordes -mute -settings S -seed 5 -horde-warm 6 -perf 20"
for k in tiny large titans; do
  P=docs/planets/largest.json; [ $k = titans ] && P=docs/planets/largest-dry.json
  $G -look high -horde $k -horde-cam front -planet $P -perf-out R/$k-front-largest-high.txt
  $G -look high -horde $k -horde-cam army  -planet $P -perf-out R/$k-army-largest-high.txt
  $G -look low  -horde $k -horde-cam front -planet $P -perf-out R/$k-front-largest-low.txt
done
```

For each run the table should have the units, FPS, mean ms, 99% ms, slowest 1% FPS and the simulation's mean tick ms.
