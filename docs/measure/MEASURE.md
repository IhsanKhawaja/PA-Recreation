# Huge armies on the largest designed planet: what to run on the Mac

Only building, running and recording. Install nothing and leave the player's settings file, saved planets and installed
app alone. Results go to branch `measure-results/planet-hordes`, in `docs/measure/results/<short commit>/`, with a short
`README.md` (which Mac, macOS and settings, and a table of the runs). Two runs of about 30 seconds: the titans again, without the fog
that hid some of the thousand.

```sh
go build -o /tmp/orbitfall-hordes ./cmd/game
```

`S` is the baseline settings file (vsync off, `fps_cap` 0, MSAA on, 1280x800), `R` the results folder. Every run stages a
battle between two moving, fighting armies, times itself and quits. The window should be in front and nothing else heavy
running. `titans` is on a planet with less sea because its armies need the ground.

```sh
G="/tmp/orbitfall-hordes -mute -settings S -seed 5 -horde-warm 6 -perf 20 -look high -horde titans -fog=false -planet docs/planets/largest-dry.json"
$G -horde-cam front -perf-out R/titans-front-largest-nofog-high.txt
$G -horde-cam army  -perf-out R/titans-army-largest-nofog-high.txt
```

For each run the table should have the units, FPS, mean ms, 99% ms, slowest 1% FPS and the simulation's mean tick ms.
