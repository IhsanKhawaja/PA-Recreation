# Formation line with 500 units: what to measure on the Mac

Only building, running and recording the game. Results go to branch `measure-results/formation`, in
`docs/measure/results/<short commit>/`, with a short `README.md` (which Mac, macOS and settings).

```sh
go build -o /tmp/orbitfall-line ./cmd/game
```

`G` is `/tmp/orbitfall-line -mute -settings S -seed 5`, where `S` is the baseline settings file (vsync off, `fps_cap`
0, MSAA on, 1280x800). `R` is the results folder. Every run times itself, writes its report to `-perf-out` and quits.
Four runs, about two minutes. The window should be in front and nothing else heavy running.

```sh
for q in high low; do
  G -horde tiny -horde-cam army -look $q -horde-warm 6 -horde-select             -perf 20 -perf-out R/tiny-army-$q-selected.txt
  G -horde tiny -horde-cam army -look $q -horde-warm 6 -horde-select -horde-line -perf 20 -perf-out R/tiny-army-$q-line.txt -screenshot R/tiny-army-$q-line.png
done
```
