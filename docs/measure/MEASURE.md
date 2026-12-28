# Planet designer: what to run on the Mac

Only building, running and recording. Install nothing and leave the player's settings file, saved planets and installed
app alone. Results go to branch `measure-results/planet-designer`, in `docs/measure/results/<short commit>/`, with a short
`README.md` (which Mac, macOS and settings). About four minutes.

```sh
go build -o /tmp/orbitfall-planets ./cmd/game
go test ./internal/client -run '^$' -bench DesignPlanet -benchtime 5x > R/design-bench.txt
```

`S` is the baseline settings file (vsync off, `fps_cap` 0, MSAA on, 1280x800), `R` the results folder. Every run quits by
itself. The window should be in front and nothing else heavy running.

```sh
G="/tmp/orbitfall-planets -mute -settings S -seed 5 -demo-match 9 -perf 20"
for q in high low; do
  $G -look $q -perf-out R/match-usual-$q.txt
  $G -look $q -perf-out R/match-largest-$q.txt -planet docs/planets/largest.json
done
/tmp/orbitfall-planets -mute -settings S -look high -demo-menu designer -frames 60 -screenshot R/designer.png
```

Say in the README what the runs printed (units, FPS) and whether the picture shows a planet beside a panel of sliders.
