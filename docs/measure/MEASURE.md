# Horde speed test, last round: the final fixes and the clip

Only building, running and recording the game. Results go to branch `measure-results/horde`, in
`docs/measure/results/<short commit>/`, with a short `README.md`. Same Mac, same settings file S and same rules as
the rounds before (vsync off, `fps_cap` 0, MSAA on, 1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-horde ./cmd/game
```

`G` is `/tmp/orbitfall-horde -mute -settings S -seed 5`, and `R` is the results folder.

```sh
# The battles again, on the final code.
for q in high low; do for cam in army front close; do
  G -horde tiny   -horde-cam $cam -look $q -perf 40 -perf-out R/tiny-$cam-$q.txt   -screenshot R/tiny-$cam-$q.png
  G -horde large  -horde-cam $cam -look $q -perf 40 -perf-out R/large-$cam-$q.txt
  G -horde titans -horde-cam $cam -look $q -perf 40 -perf-out R/titans-$cam-$q.txt -fog=false
done; done

# After a minute and a half, with all its wrecks: these are drawn more cheaply now.
for q in high low; do for k in tiny titans; do
  G -horde $k -horde-cam army -look $q -fog=false -horde-warm 90 -perf 10 -perf-out R/$k-late-$q.txt
done; done
```

Then the clip: 24 seconds at 60 frames a second, saved frame by frame, so it is smooth however long saving takes.
`D` is a new folder in your scratch space, not in the repository (1,440 PNG files, a few GB).

```sh
G -horde titans -horde-cam film -fog=false -clean -look high -look-scale 2 -record D -frames 1440
```

Join the frames in `D` into `R/titans-battle.mp4`: H.264, 60 frames a second, 1280x800, yuv420p, under 25 MB, the way
the earlier 60 fps videos were made. Commit it with the results, then remove `D`.
