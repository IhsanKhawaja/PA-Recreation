# Look test: frame-rate measurements on a Mac

Measured on the Mac (the cloud build of `experiment/look-test` can't measure speed).

## Machine

| | |
|---|---|
| Chip | Apple M5 Pro (GPU: 20 cores) |
| CPU cores | 18 (perflevel0: 6, perflevel1: 12) |
| Memory | 48 GB |
| macOS | 27.0.1 (26A434) |
| Display | built-in Liquid Retina XDR, 3456 x 2234 Retina (raylib display size 1728 x 1117) |
| Game window | 1280 x 800 windowed, render size 1280 x 800 |
| OpenGL (raylib) | Vendor Apple, Renderer Apple M5 Pro, Version 4.1 Metal - 91.7, GLSL 4.10 |
| Go | go1.27.1 darwin/arm64 |

## Baseline: main a076a68

Settings file: `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`
(other values at defaults). Binary built with `go build -o /tmp/orbitfall-base ./cmd/game`.

Command: `orbitfall-base -settings settings.json -fakeunits 500 -dist D -frames 300 -screenshot OUT.png`.
The game prints the average over the timed frames (290 of 300). 501 units drawn (500 fake + the sim's).

| -dist | run 1 | run 2 | run 3 | mean |
|---|---|---|---|---|
| 3.2 | 10.54 ms (94.9 FPS) | 9.41 ms (106.3 FPS) | 9.58 ms (104.4 FPS) | 9.84 ms (101.6 FPS) |
| 1.5 | 10.97 ms (91.1 FPS) | 11.06 ms (90.4 FPS) | 10.97 ms (91.1 FPS) | 11.00 ms (90.9 FPS) |

Screenshots: `baseline-a076a68/dist{3.2,1.5}-run{1,2,3}.png`.
