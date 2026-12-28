# New graphics: what to measure on the Mac (round 5, clips only)

Only building, running and recording the game. Build with `go build -o /tmp/orbitfall-look ./cmd/game`
and run it as `G` below, from the same machine state as the baseline (vsync off, `fps_cap` 0, MSAA on).
Results go in `docs/looktest/results/` on `experiment/look-test-results`, in a new folder and a new section.
`S` is the baseline's settings file.

New since round 4: explosions are less blinding and no longer cut off in a straight line at the ground.

## 1. One check that the speed held (one run each)

```sh
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -frames 1200 -look high -screenshot match-high.png
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot war-base -record-from 150 -frames 450 -screenshot high-war-base.png
```

## 2. Clips

Each writes numbered PNGs, exactly 1/60 s apart. Join each into a 60 fps H.264 mp4 as before, commit only the
mp4s, and delete the PNGs.

```sh
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -look high -frames 1680 -record DIR1   # match-high.mp4
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -look low  -frames 840  -record DIR2   # match-low.mp4
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot film -frames 1140 -record DIR3  # battle-high.mp4
G -settings S -mute -ai=false -fog=false -moon=false -clean -look low  -look-shot film -frames 1140 -record DIR4  # battle-low.mp4
```
