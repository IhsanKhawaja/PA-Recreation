# Horde speed test, round 4: cheaper textures, glow and models

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a short `README.md`. Same Mac, same settings file and same rules as
rounds 1 to 3 (vsync off, `fps_cap` 0, MSAA on, 1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-horde ./cmd/game
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5 -horde-warm 12 -perf 8 -fog=false`, and `R` is the results
folder. Every run quits by itself. 31 short runs, about 10 minutes. No clip this time.

```sh
# Every battle, both looks. High at its full 2 x 2 pixels.
for kind in tiny large titans; do for cam in army front close; do
  G -horde $kind -horde-cam $cam -look high -look-scale 2 -perf-out R/$kind-$cam-high.txt
  G -horde $kind -horde-cam $cam -look low -perf-out R/$kind-$cam-low.txt
done; done

# What is left to gain.
for part in shadows ground units plants effects glow; do
  G -horde titans -horde-cam front -look high -look-scale 2 -perf-skip $part -perf-out R/titans-front-skip-$part.txt
  G -horde tiny   -horde-cam army  -look high -look-scale 2 -perf-skip $part -perf-out R/tiny-army-skip-$part.txt
done

# One picture of each, to check that nothing broke on a real graphics card.
G -horde titans -horde-cam front -look high -perf-out R/titans-front-now.txt -screenshot R/titans-front.png
```
