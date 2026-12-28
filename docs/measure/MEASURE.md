# Horde speed test, round 3: which parts of High's picture cost what

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a short `README.md`. Same Mac, same settings file and same rules as
rounds 1 and 2 (vsync off, `fps_cap` 0, MSAA on, 1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-horde ./cmd/game
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5 -look high -horde-warm 12 -perf 8`, and `R` is the results
folder. Every run quits by itself. About 38 short runs, 11 minutes. No pictures or clip. The names after `-perf-skip`
are cheaper versions of parts of the shaders, for measuring only (some look wrong, that is fine).

```sh
for part in none taps noshade cloud macro grad aniso oneaxis ao aoblur bloom glow taps,cloud,grad; do
  G -horde tiny -horde-cam army -look-scale 2 -perf-skip $part -perf-out R/tiny-army-$part.txt
done
for part in none taps noshade cloud unittex lod aniso grad ao bloom taps,cloud,grad,lod; do
  G -horde titans -horde-cam front -fog=false -look-scale 2 -perf-skip $part -perf-out R/titans-front-$part.txt
done
for part in none taps cloud grad lod taps,cloud,grad,lod; do
  G -horde titans -horde-cam army -fog=false -look-scale 2 -perf-skip $part -perf-out R/titans-army-$part.txt
done

# The game as it is now on main: High eases off its extra pixels by itself when frames run late.
for kind in tiny large titans; do for cam in army front close; do
  G -horde $kind -horde-cam $cam -fog=false -perf-out R/now-$kind-$cam.txt
done; done
```
