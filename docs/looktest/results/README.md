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

## Look test: experiment/look-test fb0a0f0 ("measure: graphics look test, Low and High")

Built with `go build -o /tmp/orbitfall-look ./cmd/game` in its own worktree, same Mac and same settings
file as the baseline (S). S2 is S plus `"resolution":"2560x1440"`. Every command in
`docs/looktest/MEASURE.md` was run as written; nothing in it was skipped. Frame times are the game's printed
average over 290 timed frames; FPS in brackets. Files are in `measure-fb0a0f0/`, named after the section
(`s1-high-d1.5-run2.png` and so on).

### 1. Same scene as the baseline (`-fakeunits 500`, 501 units, 1280x800)

| look | -dist | run 1 | run 2 | run 3 | mean |
|---|---|---|---|---|---|
| classic | 3.2 | 9.44 ms (106.0) | 9.45 ms (105.9) | 9.54 ms (104.8) | **9.48 ms (105.5)** |
| classic | 1.5 | 11.01 ms (90.8) | 11.03 ms (90.6) | 11.11 ms (90.0) | **11.05 ms (90.5)** |
| low | 3.2 | 9.96 ms (100.4) | 10.12 ms (98.8) | 10.08 ms (99.2) | **10.05 ms (99.5)** |
| low | 1.5 | 12.10 ms (82.7) | 12.07 ms (82.9) | 12.10 ms (82.7) | **12.09 ms (82.7)** |
| high | 3.2 | 12.84 ms (77.9) | 12.96 ms (77.1) | 13.14 ms (76.1) | **12.98 ms (77.0)** |
| high | 1.5 | 15.21 ms (65.7) | 15.10 ms (66.2) | 15.20 ms (65.8) | **15.17 ms (65.9)** |

### 2. Only the two remade models, daylight (`-fake-detailed -demo-sun 40 -fog=false -dist 1.5`, 1280x800)

| case | units | run 1 | run 2 | mean |
|---|---|---|---|---|
| low, 500 | 503 | 13.44 ms (74.4) | 13.60 ms (73.5) | **13.52 ms (74.0)** |
| high, 500 | 503 | 15.70 ms (63.7) | 15.69 ms (63.7) | **15.70 ms (63.7)** |
| high, 500, -look-scale 1 | 503 | 15.62 ms (64.0) | 15.63 ms (64.0) | **15.62 ms (64.0)** |
| high, 1500 | 1504 | 30.53 ms (32.8) | 30.57 ms (32.7) | **30.55 ms (32.7)** |

### 3. Bigger window (S2 asks for 2560x1440)

Real window: **1728 x 980** (screen and render size, as raylib printed; the window was limited to the display's 1728 x 1117 points).

| case | run 1 | run 2 | mean |
|---|---|---|---|
| high | 15.70 ms (63.7) | 15.73 ms (63.6) | **15.71 ms (63.6)** |
| high, -look-scale 1 | 15.31 ms (65.3) | 15.33 ms (65.2) | **15.32 ms (65.3)** |
| low | 13.44 ms (74.4) | 13.63 ms (73.4) | **13.54 ms (73.9)** |

### 4. Staged scene (one run each, 1280x800)

| look | tank | factory | base | rts |
|---|---|---|---|---|
| classic | 2.17 ms (460.8) | 1.82 ms (548.5) | 1.95 ms (511.8) | 1.82 ms (548.4) |
| low | 2.31 ms (433.8) | 2.29 ms (436.0) | 2.34 ms (427.6) | 2.17 ms (461.4) |
| high | 8.66 ms (115.5) | 8.58 ms (116.6) | 9.82 ms (101.8) | 9.55 ms (104.7) |

### 5. The clip

`clip-high-60fps.mp4`: 1200 frames from `-look high -look-shot clip -frames 1200 -record DIR`, joined with a
small Swift program using macOS's built-in AVFoundation (nothing installed). H.264, 1280x800, 20.000 s,
60.00 fps measured, every frame 1/60 s apart, all 1199 consecutive frame pairs differ, 10 Mbit/s, 25 MB.
The PNGs were not committed. Recording the 1200 frames took 148 s of wall time.

### Loading time, `-look high`

The game prints no loading time, so this was measured from outside: the staged clip scene with
`-look high -frames 2 -screenshot`, launch to exit, three times: **1.77 s, 1.78 s, 1.78 s**. That is an
upper bound on launch to first frame (it also includes two frames, saving a PNG and quitting).

### Comparison with the baseline

- Classic on the look-test branch matches main within noise (9.48 vs 9.84 ms at 3.2; 11.05 vs 11.00 ms at 1.5).
- Low costs +0.6 ms at -dist 3.2 and +1.0 ms at 1.5 over classic; High +3.5 ms and +4.1 ms.
- With 500 remade models in daylight, High is 15.7 ms (64 FPS); 1500 of them is 30.6 ms (33 FPS).
- The 1728x980 window costs no more than 1280x800 (15.71 vs 15.70 ms High, 13.54 vs 13.52 ms Low).
- `-look-scale 1` saves 0.1 ms at 1280x800 and 0.4 ms at 1728x980.
