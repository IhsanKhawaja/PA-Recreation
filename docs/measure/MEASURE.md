# The real titans: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/titans`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as the horde rounds (vsync off, `fps_cap` 0, MSAA on,
1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-titans ./cmd/game
```

`G` is `/tmp/orbitfall-titans -mute -settings S -seed 5`, and `R` is the results folder. Eight runs, about four minutes.

```sh
# 240 of the game's own titans in one battle, and the 1,000 smaller stand-ins again to compare.
for q in high low; do
  for cam in army front close; do
    G -horde colossi -horde-cam $cam -look $q -perf 25 -perf-out R/colossi-$cam-$q.txt -screenshot R/colossi-$cam-$q.png -fog=false
  done
  G -horde titans -horde-cam front -look $q -perf 25 -perf-out R/titans-front-$q.txt -fog=false
done
```

Then a clip: 20 seconds at 60 frames a second, saved frame by frame, so it is smooth however long saving takes.
`D` is a new folder in your scratch space, not in the repository (1,200 PNG files, a few GB).

```sh
G -horde colossi -horde-cam film -fog=false -clean -look high -look-scale 2 -record D -frames 1200
```

Join the frames in `D` into `R/colossi-battle.mp4`: H.264, 60 frames a second, 1280x800, yuv420p, under 25 MB, the way
the earlier 60 fps videos were made. Commit it with the results, then remove `D`.
