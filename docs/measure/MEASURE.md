# Horde speed test: what to measure on the Mac

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a `README.md` that says which Mac, macOS and settings were used.

```sh
go build -o /tmp/orbitfall-horde ./cmd/game && go build -o /tmp/simbench-horde ./cmd/simbench
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5`, where `S` is the baseline settings file (vsync off, `fps_cap`
0, MSAA on, 1280x800). `R` is the results folder. Every run times itself, writes its report to `-perf-out` and quits.
Nothing else heavy should be running, and the window should be in front.

## 1. The battles

40 seconds each: the armies march at each other, then fight at full strength while the wrecks pile up. 18 runs, about
14 minutes. The same commands as round 1, so the numbers compare.

```sh
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -perf 40 -perf-out R/tiny-$cam-$q.txt   -screenshot R/tiny-$cam-$q.png
  G -horde large  -horde-cam $cam -look $q -perf 40 -perf-out R/large-$cam-$q.txt  -screenshot R/large-$cam-$q.png
  G -horde titans -horde-cam $cam -look $q -perf 40 -perf-out R/titans-$cam-$q.txt -screenshot R/titans-$cam-$q.png -fog=false
done; done
```

## 2. The hard cases

```sh
# A battle that has raged for a minute and a half, with its wrecks and without them.
for q in high low; do for k in tiny titans; do
  G -horde $k -horde-cam army -look $q -fog=false -horde-warm 90 -perf 10 -perf-out R/$k-late-$q.txt
  G -horde $k -horde-cam army -look $q -fog=false -horde-warm 90 -perf 10 -perf-skip wrecks -perf-out R/$k-late-$q-no-wrecks.txt
done; done

# The whole army selected, and the computer commanding the enemy.
G -horde tiny -horde-cam front -look high -horde-warm 12 -horde-select -perf 15 -perf-out R/tiny-front-high-selected.txt
G -horde tiny -horde-cam army  -look high -horde-warm 12 -horde-ai     -perf 15 -perf-out R/tiny-army-high-ai.txt

# Full screen: F is S with "fullscreen": true. Say in the README what size the reports' first lines give.
for k in tiny titans; do
  /tmp/orbitfall-horde -mute -settings F -seed 5 -horde $k -horde-cam front -look high -fog=false -horde-warm 12 -perf 10 -perf-out R/$k-full-high.txt
  /tmp/orbitfall-horde -mute -settings F -seed 5 -horde $k -horde-cam front -look low  -fog=false -horde-warm 12 -perf 10 -perf-out R/$k-full-low.txt
done

# Ordinary matches between computer opponents: two armies, and four.
G -demo-match 7.8 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match-high.txt
G -demo-match 7 -demo-players 4 -fog=false -demo-sun 40 -look high -perf 20 -perf-out R/match4-high.txt

/tmp/simbench-horde -seed 5 -horde tiny,large,titans -ticks 800 > R/sim.txt
```

## Explosions in a horde

Since the smoke of flying wreckage no longer takes every particle, a battle of 1,000 shows its explosions, which cover
far more of the screen than before. Run this on main and on the branch. 12 runs of 20 s for each, about 5 minutes. The
missile comes down 3 s in. Target: no second under 60 FPS.

```sh
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -fog=false -horde-warm 12 -horde-nuke 3 -perf 20 -perf-out R/nuke-tiny-$cam-$q.txt
  G -horde titans -horde-cam $cam -look $q -fog=false -horde-warm 12 -horde-nuke 3 -perf 20 -perf-out R/nuke-titans-$cam-$q.txt
done; done
```
