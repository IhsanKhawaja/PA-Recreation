# The missile: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/nuke`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as the horde rounds (vsync off, `fps_cap` 0, MSAA on,
1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-nuke ./cmd/game
```

`G` is `/tmp/orbitfall-nuke -mute -settings S -seed 5 -ai=false -fog=false -moon=false`, and `R` is the results folder.
Two runs of 25 seconds: the frame rate while a missile lands in an army and its cloud stands.

```sh
for q in high low; do
  G -demo-stage nuke -look $q -perf 25 -perf-out R/nuke-$q.txt
done
```

Then a clip: 16 seconds at 60 frames a second, saved frame by frame.
`D` is a new folder in your scratch space, not in the repository (960 PNG files, a few GB).

```sh
G -demo-stage launch -clean -look high -look-scale 2 -record D -frames 960
```

Join the frames in `D` into `R/nuke.mp4`: H.264, 60 frames a second, 1280x800, yuv420p, under 25 MB, the way
the earlier 60 fps videos were made. Commit it with the results, then remove `D`.
