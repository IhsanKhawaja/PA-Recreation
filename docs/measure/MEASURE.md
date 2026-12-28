# Teleporters and transports: what to run on the Mac

Only building, running and recording the game. Install nothing and leave the player's settings file and installed app
alone. Results go to branch `measure-results/planets`, in `docs/measure/results/<short commit>/`, with a short
`README.md`. Same Mac, same settings file S and same rules as the horde rounds (vsync off, `fps_cap` 0, MSAA on,
1280x800, window in front, nothing heavy running).

```sh
go build -o /tmp/orbitfall-planets ./cmd/game
```

`G` is `/tmp/orbitfall-planets -mute -settings S`, and `R` is the results folder. Eight runs, about four minutes.

```sh
for q in high low; do
  # 500 small units going through four pairs of teleporters, 100 loaded transports flying over.
  G -seed 3 -ai=false -fog=false -demo-stage crossing -look $q -perf 20 -perf-out R/crossing-$q.txt -screenshot R/crossing-$q.png
  # The usual battles once more, to compare with the earlier rounds.
  for k in tiny large titans; do
    G -seed 5 -horde $k -horde-cam army -look $q -perf 25 -perf-out R/$k-army-$q.txt -fog=false
  done
done
```

Then a clip: 15 seconds at 60 frames a second, saved frame by frame. `D` is a new folder in your scratch space, not in
the repository (900 PNG files, a few GB).

```sh
G -seed 3 -ai=false -fog=false -demo-stage crossing -clean -look high -look-scale 2 -record D -frames 900
```

Join the frames in `D` into `R/crossing.mp4`: H.264, 60 frames a second, 1280x800, yuv420p, under 25 MB, the way the
earlier 60 fps videos were made. Commit it with the results, then remove `D`.
