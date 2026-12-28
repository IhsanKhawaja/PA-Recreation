# New graphics: what to measure on the Mac (round 6, livelier planets)

Only building, running and recording the game. Build with `go build -o /tmp/orbitfall-look ./cmd/game`
and run it as `G` below, from the same machine state as the baseline (vsync off, `fps_cap` 0, MSAA on).
Results go in `docs/looktest/results/` on `experiment/look-test-results`, in a new folder and a new section.
`S` is the baseline's settings file.

New since round 5: smoother and finer ground, nine biomes, about 10,000 trees and rocks, no hex outlines.

## 1. Speed (one run each, plus one repeat of anything under 90 FPS)

```sh
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -frames 1200 -look high -screenshot match-high.png
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -frames 1200 -look low  -screenshot match-low.png
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -look-shot war-base -record-from 150 -frames 450 -screenshot high-war-base.png
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -seed 5 -look-shot biome:jungle -frames 400 -screenshot high-jungle.png
G -settings S -mute -ai=false -fog=false -moon=false -clean -look low  -seed 5 -look-shot biome:jungle -frames 400 -screenshot low-jungle.png
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -seed 7 -dist 3 -demo-sun 30 -frames 400 -screenshot high-orbit.png
G -settings S -mute -look classic -demo-quality low,high -frames 60 -screenshot quality.png   # the two loading times it prints
```

## 2. Clips

Each writes numbered PNGs, exactly 1/60 s apart. Join each into a 60 fps H.264 mp4 as before, commit only the
mp4s, and delete the PNGs.

```sh
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -seed 7 -look-shot tour -frames 1440 -record DIR1        # tour-high.mp4
G -settings S -mute -ai=false -fog=false -moon=false -clean -look high -seed 5 -look-shot site:jungle -frames 660 -record DIR2  # site-high.mp4
G -settings S -mute -seed 5 -demo-match 7.8 -fog=false -demo-sun 40 -clean -look high -frames 1440 -record DIR3                 # match-high.mp4
```
