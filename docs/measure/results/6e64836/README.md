# Horde round 5: measure/horde 6e64836 ("measure: horde round 5, every battle again, wrecks, full screen and matches")

## Mac and settings

Same Mac as rounds 1 to 4: Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in
Liquid Retina XDR display (3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64.
Settings file S: `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default,
1280x800 window). F is S with `"fullscreen":true`.

Built in its own worktree from commit 6e64836 with the two `go build` lines in its `MEASURE.md`. Every command
in the file was run as written; nothing was skipped. All 34 game runs and simbench exited with status 0.
Orbitfall was not open.

## Results

The "sim" column is the simulation's time inside a frame. It is near zero now that the sim runs off the main
thread, so it does not compare with round 1's column; `sim.txt` has the sim's own time per tick.

### 1. The battles (40 s each, same commands as round 1)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean / 99% ms |
|---|---|---|---|---|---|---|---|
| tiny-army-high | 979 | 147.8 | 6.77 | 8.57 | 115.2 | 0.0% | 0.01 / 0.00 |
| large-army-high | 201 | 142.2 | 7.03 | 8.39 | 117.2 | 0.0% | 0.06 / 0.64 |
| titans-army-high | 1002 | 120.0 | 8.33 | 8.91 | 107.6 | 0.0% | 0.00 / 0.00 |
| tiny-front-high | 979 | 117.5 | 8.51 | 12.01 | 81.6 | 0.0% | 0.01 / 0.01 |
| large-front-high | 201 | 116.9 | 8.55 | 11.20 | 87.6 | 0.0% | 0.08 / 0.68 |
| titans-front-high | 1002 | 104.2 | 9.60 | 12.73 | 77.3 | 0.0% | 0.00 / 0.00 |
| tiny-close-high | 979 | 132.1 | 7.57 | 10.89 | 89.3 | 0.0% | 0.00 / 0.00 |
| large-close-high | 201 | 127.3 | 7.86 | 11.51 | 81.5 | 0.1% | 0.07 / 0.68 |
| titans-close-high | 1002 | 106.9 | 9.36 | 13.76 | 69.0 | 0.0% | 0.00 / 0.00 |
| tiny-army-low | 979 | 242.6 | 4.12 | 5.79 | 167.1 | 0.0% | 0.01 / 0.00 |
| large-army-low | 201 | 427.5 | 2.34 | 3.89 | 246.9 | 0.0% | 0.02 / 0.56 |
| titans-army-low | 1002 | 180.5 | 5.54 | 6.94 | 140.3 | 0.0% | 0.00 / 0.00 |
| tiny-front-low | 979 | 258.0 | 3.88 | 5.18 | 183.1 | 0.0% | 0.01 / 0.00 |
| large-front-low | 201 | 424.2 | 2.36 | 4.25 | 224.9 | 0.0% | 0.02 / 0.55 |
| titans-front-low | 1002 | 233.7 | 4.28 | 5.98 | 157.2 | 0.0% | 0.00 / 0.00 |
| tiny-close-low | 979 | 292.6 | 3.42 | 5.08 | 190.1 | 0.0% | 0.01 / 0.00 |
| large-close-low | 201 | 498.2 | 2.01 | 3.33 | 285.3 | 0.0% | 0.02 / 0.52 |
| titans-close-low | 1002 | 295.0 | 3.39 | 4.99 | 196.5 | 0.0% | 0.00 / 0.00 |

### 2. A battle 90 s in, with and without wrecks (army camera, 10 s)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean / 99% ms |
|---|---|---|---|---|---|---|---|
| tiny-late-high | 1002 | 118.0 | 8.48 | 10.12 | 89.2 | 0.1% | 0.00 / 0.00 |
| tiny-late-high-no-wrecks | 1002 | 141.6 | 7.06 | 8.52 | 114.1 | 0.0% | 0.00 / 0.00 |
| titans-late-high | 1002 | 112.6 | 8.88 | 10.84 | 90.6 | 0.0% | 0.00 / 0.00 |
| titans-late-high-no-wrecks | 1002 | 120.0 | 8.33 | 9.09 | 105.8 | 0.0% | 0.00 / 0.00 |
| tiny-late-low | 1002 | 179.4 | 5.57 | 6.61 | 134.0 | 0.0% | 0.00 / 0.00 |
| tiny-late-low-no-wrecks | 1002 | 221.6 | 4.51 | 6.39 | 150.9 | 0.0% | 0.00 / 0.00 |
| titans-late-low | 1002 | 167.4 | 5.97 | 7.74 | 126.9 | 0.0% | 0.00 / 0.00 |
| titans-late-low-no-wrecks | 1002 | 179.5 | 5.57 | 6.79 | 136.4 | 0.0% | 0.00 / 0.00 |

### Whole army selected, and the AI commanding the enemy (15 s)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean / 99% ms |
|---|---|---|---|---|---|---|---|
| tiny-front-high-selected | 936 | 104.9 | 9.53 | 11.15 | 80.9 | 0.1% | 0.00 / 0.00 |
| tiny-army-high-ai | 878 | 150.7 | 6.64 | 8.29 | 119.0 | 0.0% | 0.00 / 0.00 |

### Full screen (front camera, 10 s)

The reports' first line: `perf tiny front  high  1728x1117` (all four give the same size).

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean / 99% ms |
|---|---|---|---|---|---|---|---|
| tiny-full-high | 1002 | 103.2 | 9.69 | 11.32 | 87.7 | 0.0% | 0.00 / 0.00 |
| tiny-full-low | 1002 | 215.4 | 4.64 | 6.43 | 142.7 | 0.0% | 0.00 / 0.00 |
| titans-full-high | 1002 | 96.0 | 10.41 | 11.88 | 83.2 | 0.0% | 0.00 / 0.00 |
| titans-full-low | 1002 | 201.6 | 4.96 | 6.91 | 135.2 | 0.0% | 0.00 / 0.00 |

### Matches between computer opponents (20 s)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean / 99% ms |
|---|---|---|---|---|---|---|---|
| match-high | 135 | 162.7 | 6.15 | 8.55 | 81.6 | 0.2% | 0.03 / 0.50 |
| match4-high | 208 | 190.4 | 5.25 | 7.87 | 76.4 | 0.2% | 0.04 / 0.67 |

### Headless sim (`sim.txt`, 800 ticks, seed 5)

```
horde     units  shots  fresh | ms per tick: mean  p50  p99  max | snapshot mean/max |   KB/tick     GCs  hash
tiny        995    625   2953 |              1.61  1.61  2.30  4.62 |      0.12 /  0.45 |       608      27  2abad903bfc8407f
large       201    122    261 |              0.29  0.27  0.55  1.49 |      0.02 /  0.12 |       119       7  c5c62aa699bcbd4b
titans     1002    368    482 |              1.61  1.52  3.30  6.41 |      0.09 /  0.25 |       374      17  27cad940535157b6
```

The hashes differ from rounds 1 and 2 (the horde now leaves wrecks).

## Against round 1 (same commands, 40 s battles)

| battle | High FPS, round 1 → 5 (army / front / close) | Low FPS, round 1 → 5 (army / front / close) |
|---|---|---|
| tiny | 67 / 95 / 114 → **148 / 118 / 132** | 218 / 267 / 288 → **243 / 258 / 293** |
| large | 72 / 92 / 123 → **142 / 117 / 127** | 431 / 485 / 500 → **428 / 424 / 498** |
| titans | 52 / 49 / 70 → **120 / 104 / 107** | 120 / 179 / 260 → **181 / 234 / 295** |

Round 1 had 15.8–84.7% of frames over 16.7 ms in the titans and tiny High runs; round 5 has at most 0.1% in any run.
Every battle on both looks now stays above 100 FPS on average, and the slowest 1% of frames stays above 69 FPS.

## Short reading

- Wrecks after 90 s of fighting cost 1.4 ms on tiny High (142 → 118 FPS), 0.55 ms on titans High, 1.1 ms on tiny Low
  and 0.4 ms on titans Low.
- The whole army selected: 105 FPS (round 1: 40). The computer commanding the enemy: 151 FPS (round 1: 62).
- Full screen is 1728 x 1117 (the display's size in points): tiny 103 / 215 FPS and titans 96 / 202 FPS (High / Low),
  no frame over 16.7 ms.
- Matches between computer opponents: two armies 163 FPS, four armies 190 FPS (both 0.2% of frames over 16.7 ms).
- Headless sim: tiny 1.61 ms and titans 1.61 ms a tick on average, worst 4.6 and 6.4 ms.

## Pictures that look wrong

- `tiny-close-high.png` and `tiny-close-low.png` look wrong in the same way as round 1: the camera seems to be under
  the ground, so the picture is upside down: the sky and clouds fill the lower half, the trees and the red army hang
  downwards across the middle, and the dark underside of the blue army fills the top. Both runs exited normally.
  `large-close-*` and `titans-close-*` look normal.
- The titans no longer have "?" icons; they are drawn as full models.
