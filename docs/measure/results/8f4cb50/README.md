# Huge armies on the largest designed planet: measure/planet-hordes 8f4cb50 ("measure: huge armies on the largest designed planet")

## Mac and settings

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64. Settings file S:
`{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default), 1280x800 window.

Built in its own worktree from commit 8f4cb50 with `go build -o /tmp/orbitfall-hordes ./cmd/game`. Every command in its
`MEASURE.md` was run as written; nothing was skipped. All nine runs exited with status 0. `tiny` and `large` used
`docs/planets/largest.json`, `titans` used `docs/planets/largest-dry.json`. The player's settings file, saved planets and
installed app were left alone. Orbitfall was not open.

## Runs (20 timed seconds after 6 warm-up seconds)

The simulation column is from each report's `simulation: N ticks, mean ...` line (a tick is due every 50 ms).

| run | units (mean / most) | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean tick ms (99% / worst) |
|---|---|---|---|---|---|---|---|
| tiny-front-largest-high | 910 / 937 | 120.3 | 8.31 | 10.14 | 94.2 | 0.0% | 2.03 (2.94 / 3.23) |
| tiny-army-largest-high | 910 / 937 | 138.9 | 7.20 | 8.98 | 108.8 | 0.0% | 2.02 (2.88 / 3.14) |
| tiny-front-largest-low | 910 / 937 | 240.3 | 4.16 | 6.03 | 159.3 | 0.0% | 2.02 (2.91 / 3.07) |
| large-front-largest-high | 201 / 201 | 107.1 | 9.34 | 11.26 | 87.4 | 0.0% | 0.46 (0.79 / 0.84) |
| large-army-largest-high | 201 / 201 | 127.1 | 7.87 | 9.09 | 105.2 | 0.0% | 0.45 (0.76 / 0.80) |
| large-front-largest-low | 201 / 201 | 371.0 | 2.70 | 4.69 | 183.4 | 0.0% | 0.46 (0.81 / 0.89) |
| titans-front-largest-high | 852 / 873 | 92.7 | 10.79 | 13.05 | 74.7 | 0.0% | 2.14 (4.70 / 5.19) |
| titans-army-largest-high | 853 / 873 | 120.3 | 8.32 | 10.42 | 94.5 | 0.0% | 2.07 (4.84 / 5.03) |
| titans-front-largest-low | 853 / 873 | 238.9 | 4.19 | 6.34 | 141.4 | 0.0% | 2.08 (4.61 / 5.13) |

No run had a frame over 16.7 ms. The slowest is titans from the front camera on High: 93 FPS, slowest 1% of frames at
75 FPS. The simulation stays at about 2 ms a tick on average with 900 small units or 850 titans (worst tick 5.2 ms), well
inside its 50 ms.
