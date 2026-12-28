# Horde speed test, round 2: what costs the graphics card the most

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a short `README.md`. Same Mac, same settings file and same rules as
round 1 (vsync off, `fps_cap` 0, MSAA on, 1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-horde ./cmd/game && go build -o /tmp/simbench-horde ./cmd/simbench
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5 -look high -horde-warm 12 -perf 10`, and `R` is the results
folder. Every run quits by itself. 27 short runs, about 8 minutes. No pictures or clip needed this time.

```sh
# Each part left out in turn. "none" is the full picture.
for part in none shadows wide ground water plants units effects glow; do
  G -horde titans -horde-cam army  -fog=false -perf-skip $part -perf-out R/titans-army-skip-$part.txt
  G -horde titans -horde-cam front -fog=false -perf-skip $part -perf-out R/titans-front-skip-$part.txt
done
for part in none shadows ground plants effects glow; do
  G -horde tiny -horde-cam army -perf-skip $part -perf-out R/tiny-army-skip-$part.txt
done

# The fixes so far: a whole army selected, the enemy AI playing, and Low.
G -horde tiny -horde-cam front -horde-select -perf-out R/tiny-front-high-selected.txt
G -horde tiny -horde-cam army -horde-ai -perf-out R/tiny-army-high-ai.txt
G -horde titans -horde-cam army -look low -fog=false -perf-out R/titans-army-low.txt
/tmp/simbench-horde -seed 5 -horde tiny,large,titans -ticks 800 > R/sim.txt
```
