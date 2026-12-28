# Horde speed test: what to measure on the Mac

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a `README.md` that says which Mac, macOS and settings were used.

```sh
go build -o /tmp/orbitfall-horde ./cmd/game && go build -o /tmp/simbench-horde ./cmd/simbench
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5`, where `S` is the baseline settings file (vsync off, `fps_cap`
0, MSAA on, 1280x800). `R` is the results folder. Every run times itself, writes its report to `-perf-out` and quits. Nothing else heavy should
be running on the Mac, and the window should be in front.

## 1. The battles

Each run is 40 seconds: the armies march at each other, then fight at full strength. 18 runs, about 14 minutes.

```sh
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -perf 40 -perf-out R/tiny-$cam-$q.txt   -screenshot R/tiny-$cam-$q.png
  G -horde large  -horde-cam $cam -look $q -perf 40 -perf-out R/large-$cam-$q.txt  -screenshot R/large-$cam-$q.png
  G -horde titans -horde-cam $cam -look $q -perf 40 -perf-out R/titans-$cam-$q.txt -screenshot R/titans-$cam-$q.png -fog=false
done; done
```

## 2. What limits it

```sh
G -horde titans -horde-cam army -look high -look-scale 1 -fog=false -horde-warm 12 -perf 15 -perf-out R/titans-army-high-scale1.txt
G -horde tiny   -horde-cam army -look high -look-scale 1 -horde-warm 12 -perf 15 -perf-out R/tiny-army-high-scale1.txt
G -horde tiny   -horde-cam front -look high -horde-warm 12 -horde-select -perf 15 -perf-out R/tiny-front-high-selected.txt
G -horde tiny   -horde-cam army -look high -horde-ai -horde-warm 12 -perf 15 -perf-out R/tiny-army-high-ai.txt
G -demo-match 7.8 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match-high.txt
G -horde titans -horde-cam army -look high -fog=false -horde-warm 12 -perf 20 -cpuprofile /tmp/titans.prof
G -horde tiny   -horde-cam front -look high -horde-warm 12 -perf 20 -cpuprofile /tmp/tiny.prof
go tool pprof -top -nodecount 45 /tmp/orbitfall-horde /tmp/titans.prof > R/titans-prof.txt
go tool pprof -top -cum -nodecount 70 /tmp/orbitfall-horde /tmp/titans.prof >> R/titans-prof.txt
go tool pprof -top -nodecount 45 /tmp/orbitfall-horde /tmp/tiny.prof > R/tiny-prof.txt
go tool pprof -top -cum -nodecount 70 /tmp/orbitfall-horde /tmp/tiny.prof >> R/tiny-prof.txt
/tmp/simbench-horde -seed 5 -horde tiny,large,titans -ticks 800 > R/sim.txt
```

## 3. Not in this round

No clip yet: it comes with the last round, after the speed fixes.
