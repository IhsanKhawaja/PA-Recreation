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

## Look test round 2: experiment/look-test dac0568 ("measure: round 2, skip unseen units and upload decals in one go")

Built and run the same way as round 1 (same Mac, settings file S, 1280x800 window), in its own worktree.
Every command in that commit's `docs/looktest/MEASURE.md` was run as written; nothing was skipped. Files are in
`measure-dac0568/`.

### 1. Same scene as the baseline (`-fakeunits 500`, 501 units)

| look | -dist | run 1 | run 2 | run 3 | mean |
|---|---|---|---|---|---|
| classic | 3.2 | 9.37 ms (106.8) | 9.53 ms (104.9) | 9.51 ms (105.1) | **9.47 ms (105.6)** |
| classic -fast | 3.2 | 6.74 ms (148.4) | 6.73 ms (148.6) | 6.72 ms (148.9) | **6.73 ms (148.6)** |
| low | 3.2 | 8.16 ms (122.6) | 8.30 ms (120.4) | 8.24 ms (121.3) | **8.23 ms (121.5)** |
| high | 3.2 | 12.48 ms (80.1) | 12.53 ms (79.8) | 12.53 ms (79.8) | **12.51 ms (79.9)** |
| classic | 1.5 | 11.01 ms (90.8) | 10.99 ms (91.0) | 10.98 ms (91.0) | **10.99 ms (91.0)** |
| classic -fast | 1.5 | 4.96 ms (201.6) | 4.96 ms (201.8) | 5.01 ms (199.4) | **4.98 ms (200.9)** |
| low | 1.5 | 5.56 ms (179.8) | 5.78 ms (173.1) | 5.60 ms (178.5) | **5.65 ms (177.1)** |
| high | 1.5 | 13.09 ms (76.4) | 13.14 ms (76.1) | 13.01 ms (76.9) | **13.08 ms (76.5)** |

### 2. Only the two remade models, daylight (`-fake-detailed -demo-sun 40 -fog=false -dist 1.5`)

| look | units | run 1 | run 2 | mean |
|---|---|---|---|---|
| low | 503 | 5.31 ms (188.2) | 5.08 ms (196.9) | **5.20 ms (192.5)** |
| low | 1503 | 8.50 ms (117.7) | 8.46 ms (118.2) | **8.48 ms (117.9)** |
| high | 503 | 10.14 ms (98.6) | 10.25 ms (97.5) | **10.20 ms (98.1)** |
| high | 1503 | 12.96 ms (77.1) | 12.96 ms (77.2) | **12.96 ms (77.2)** |
| classic | 1504 | 26.81 ms (37.3) | 26.67 ms (37.5) | **26.74 ms (37.4)** |

### 3. Staged scene (one run each)

| look | tank | factory | base | rts |
|---|---|---|---|---|
| classic | 2.08 ms (481.6) | 1.80 ms (555.5) | 1.81 ms (551.9) | 1.82 ms (548.0) |
| low | 2.04 ms (490.5) | 2.04 ms (491.1) | 2.00 ms (499.2) | 2.13 ms (468.6) |
| high | 7.65 ms (130.8) | 7.54 ms (132.5) | 8.72 ms (114.6) | 9.56 ms (104.6) |

### 4. The clip again

`clip-high-60fps.mp4`: 1200 recorded frames joined as in round 1. H.264, 1280x800, 20.000 s, 60.00 fps
measured, every frame 1/60 s apart, all 1199 consecutive frame pairs differ, 25 MB. Only the mp4 is committed.

### Round 2 against round 1 and the baseline

| scene | baseline (main) | round 1 | round 2 |
|---|---|---|---|
| classic, -dist 3.2 | 9.84 ms | 9.48 ms | 9.47 ms (classic -fast: 6.73 ms) |
| classic, -dist 1.5 | 11.00 ms | 11.05 ms | 10.99 ms (classic -fast: 4.98 ms) |
| low, -dist 3.2 | | 10.05 ms | 8.23 ms |
| low, -dist 1.5 | | 12.09 ms | 5.65 ms |
| high, -dist 3.2 | | 12.98 ms | 12.51 ms |
| high, -dist 1.5 | | 15.17 ms | 13.08 ms |
| remade models, high, 500 | | 15.70 ms | 10.20 ms |
| remade models, high, 1500 | | 30.55 ms | 12.96 ms |

Low is now faster than classic without `-fast`. High at 500 units still costs about 12.5–13 ms on the baseline
scene, close to round 1; the staged High scenes went from 8.6–9.8 ms to 7.5–9.6 ms.
In the `-fast` screenshot of the baseline scene the visible units are all there (`s1-classicfast-d1.5-run1.png`).

## Look test round 3: experiment/look-test 5f95886 ("measure: round 3, full upgrade with all models and effects")

Built and run the same way (same Mac, settings file S, own worktree). S2 is S plus `"resolution":"1920x1080"`.
Every command in that commit's `docs/looktest/MEASURE.md` was run as written; nothing was skipped. Files are in
`measure-5f95886/`. Every run exited with status 0, and no log has a panic.

### 1. Same scene as the baseline (`-fakeunits 500`, 501 units, 1280x800)

| look | -dist | run 1 | run 2 | mean |
|---|---|---|---|---|
| classic | 3.2 | 9.57 ms (104.5) | 9.43 ms (106.0) | **9.50 ms (105.3)** |
| classic | 1.5 | 10.98 ms (91.0) | 10.97 ms (91.1) | **10.98 ms (91.1)** |
| low | 3.2 | 8.22 ms (121.7) | 8.10 ms (123.5) | **8.16 ms (122.5)** |
| low | 1.5 | 8.33 ms (120.0) | 8.32 ms (120.2) | **8.32 ms (120.1)** |
| high | 3.2 | 11.63 ms (86.0) | 11.62 ms (86.1) | **11.62 ms (86.0)** |
| high | 1.5 | 15.85 ms (63.1) | 15.85 ms (63.1) | **15.85 ms (63.1)** |

### 2. Real match, two AIs, seed 5 (`-demo-match 7.8`, 1190 timed frames, about 120 units)

S2 asks for 1920x1080; the real window was **1728 x 980** (limited by the display).

| look | window | run 1 | run 2 | mean |
|---|---|---|---|---|
| classic | 1280x800 | 5.74 ms (174.1) | 5.63 ms (177.7) | **5.69 ms (175.9)** |
| classic | 1728x980 | 5.83 ms (171.5) | 5.72 ms (174.8) | **5.78 ms (173.2)** |
| low | 1280x800 | 5.87 ms (170.4) | 5.68 ms (175.9) | **5.78 ms (173.2)** |
| low | 1728x980 | 6.19 ms (161.5) | 6.08 ms (164.5) | **6.13 ms (163.0)** |
| high | 1280x800 | 14.38 ms (69.5) | 14.28 ms (70.0) | **14.33 ms (69.8)** |
| high | 1728x980 | 14.47 ms (69.1) | 14.43 ms (69.3) | **14.45 ms (69.2)** |

### 3. Staged battle (one run each, 35 units, 440 timed frames, 1280x800)

| look | war | war-low | war-base | war-top | fleet |
|---|---|---|---|---|---|
| low | 10.76 ms (92.9) | 10.43 ms (95.8) | 11.05 ms (90.5) | 11.13 ms (89.9) | 11.31 ms (88.4) |
| high | 18.01 ms (55.5) | 18.76 ms (53.3) | 18.88 ms (53.0) | 16.22 ms (61.7) | 14.84 ms (67.4) |

### 4. Loading times (`-demo-quality low,high,classic,high,low,high`, on a copy of S)

```
quality low loaded in 0.53 s
quality high loaded in 0.82 s
quality classic loaded in 0.07 s
quality high loaded in 0.79 s
quality low loaded in 0.52 s
quality high loaded in 0.79 s
```

The copy of S ended with `"quality":"high"` written into it.

### 5. Clips

All joined as before (H.264, 1280x800, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair
differs). Only the mp4s are committed.

| file | frames | length | size |
|---|---|---|---|
| `match-high.mp4` | 1680 | 28.0 s | 35 MB |
| `match-low.mp4` | 840 | 14.0 s | 18 MB |
| `battle-high.mp4` | 600 | 10.0 s | 13 MB |

### Round 3 in short

- Baseline scene, 500 units: classic 9.5 / 11.0 ms (unchanged), Low 8.2 / 8.3 ms, High 11.6 / 15.9 ms (at -dist 3.2 / 1.5).
- Real match: classic 5.7 ms, Low 5.8 ms, High 14.3 ms (about 70 FPS); the bigger window adds at most 0.4 ms.
- Staged battle: Low 10.4–11.3 ms; High 14.8–18.9 ms, so High drops under 60 FPS (53–56) in the three `war` views at 1280x800.
- Switching quality live: High loads in 0.79–0.82 s, Low in 0.52–0.53 s, classic in 0.07 s.

## Look test round 4: experiment/look-test b8c6380 ("measure: round 4, one upload for all unit instances")

Built and run the same way (same Mac, settings file S, own worktree). Every command in that commit's
`docs/looktest/MEASURE.md` was run as written; nothing was skipped. Files are in `measure-b8c6380/`. Every run
exited with status 0, and no log has a panic. Because Low and High got much faster, I checked the pictures:
`s1-low-d1.5-run1.png` and `s3-high-war-base.png` show every unit and structure.

### 1. Same scene as the baseline (`-fakeunits 500`, 501 units, 1280x800)

| look | -dist | run 1 | run 2 | mean |
|---|---|---|---|---|
| classic | 3.2 | 9.40 ms (106.4) | 9.45 ms (105.8) | **9.43 ms (106.1)** |
| classic | 1.5 | 10.99 ms (91.0) | 11.01 ms (90.8) | **11.00 ms (90.9)** |
| low | 3.2 | 4.04 ms (247.5) | 4.05 ms (246.7) | **4.04 ms (247.2)** |
| low | 1.5 | 2.58 ms (387.3) | 2.50 ms (400.5) | **2.54 ms (393.7)** |
| high | 3.2 | 8.96 ms (111.6) | 8.94 ms (111.9) | **8.95 ms (111.7)** |
| high | 1.5 | 7.62 ms (131.2) | 7.59 ms (131.7) | **7.61 ms (131.5)** |

### 2. Real match, two AIs, seed 5 (1190 timed frames, about 120 units)

S2 asks for 1920x1080; the real window was again **1728 x 980**.

| look | window | run 1 | run 2 | mean |
|---|---|---|---|---|
| classic | 1280x800 | 5.70 ms (175.3) | 5.95 ms (168.1) | **5.83 ms (171.7)** |
| classic | 1728x980 | 5.91 ms (169.1) | 6.02 ms (166.0) | **5.96 ms (167.6)** |
| low | 1280x800 | 1.73 ms (579.5) | 1.70 ms (587.4) | **1.71 ms (583.1)** |
| low | 1728x980 | 1.90 ms (526.7) | 1.94 ms (515.4) | **1.92 ms (520.8)** |
| high | 1280x800 | 6.44 ms (155.3) | 6.46 ms (154.8) | **6.45 ms (155.0)** |
| high | 1728x980 | 6.90 ms (144.9) | 6.90 ms (144.8) | **6.90 ms (144.9)** |

### 3. Staged battle (one run each, 35 units, 440 timed frames, 1280x800)

| look | war | war-low | war-base | war-top | fleet |
|---|---|---|---|---|---|
| low | 6.40 ms (156.3) | 6.28 ms (159.3) | 6.25 ms (159.9) | 6.44 ms (155.3) | 6.36 ms (157.3) |
| high | 10.14 ms (98.7) | 10.26 ms (97.5) | 11.56 ms (86.5) | 11.52 ms (86.8) | 9.56 ms (104.6) |

### 4. Loading times (`-demo-quality low,high,classic,high,low,high`, on a copy of S)

```
quality low loaded in 0.54 s
quality high loaded in 0.80 s
quality classic loaded in 0.07 s
quality high loaded in 0.80 s
quality low loaded in 0.54 s
quality high loaded in 0.79 s
```

### 5. Clips

All joined as before (H.264, 1280x800, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair
differs). Only the mp4s are committed.

| file | frames | length | size |
|---|---|---|---|
| `match-high.mp4` | 1680 | 28.0 s | 35 MB |
| `match-low.mp4` | 840 | 14.0 s | 17 MB |
| `battle-high.mp4` | 1140 | 19.0 s | 24 MB |
| `battle-low.mp4` | 1140 | 19.0 s | 24 MB |

### Round 4 against round 3

| scene | classic | Low r3 → r4 | High r3 → r4 |
|---|---|---|---|
| baseline scene, -dist 3.2 | 9.4 ms | 8.2 → 4.0 ms | 11.6 → 9.0 ms |
| baseline scene, -dist 1.5 | 11.0 ms | 8.3 → 2.5 ms | 15.9 → 7.6 ms |
| match, 1280x800 | 5.8 ms | 5.8 → 1.7 ms | 14.3 → 6.5 ms |
| match, 1728x980 | 6.0 ms | 6.1 → 1.9 ms | 14.5 → 6.9 ms |
| staged battle | | 10.4–11.3 → 6.3–6.4 ms | 14.8–18.9 → 9.6–11.6 ms |

High now holds 60 FPS in section 3: its slowest view is 11.6 ms (86 FPS). Low is faster than classic everywhere measured.
High is faster than classic on the baseline scene but slower in the match (6.5 vs 5.8 ms at 1280x800). Loading times are unchanged.

## Look test round 5: experiment/look-test 571c414 ("measure: round 5, final clips; docs for the full upgrade")

Built and run the same way (same Mac, settings file S, own worktree). Every command in that commit's
`docs/looktest/MEASURE.md` was run as written; nothing was skipped. Files are in `measure-571c414/`. Every run
exited with status 0, and no log has a panic.

### 1. Speed check (one run each, 1280x800)

| scene | round 4 | round 5 |
|---|---|---|
| match, High (1190 timed frames, 121 units) | 6.44 / 6.46 ms | **6.45 ms (155.0 FPS)** |
| staged battle `war-base`, High (440 timed frames, 35 units) | 11.56 ms | **11.52 ms (86.8 FPS)** |

The speed held.

### 2. Clips

All joined as before (H.264, 1280x800, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair
differs). Only the mp4s are committed.

| file | frames | length | size |
|---|---|---|---|
| `match-high.mp4` | 1680 | 28.0 s | 35 MB |
| `match-low.mp4` | 840 | 14.0 s | 17 MB |
| `battle-high.mp4` | 1140 | 19.0 s | 24 MB |
| `battle-low.mp4` | 1140 | 19.0 s | 24 MB |

## Look test round 6: experiment/look-test 8d866c8 ("Low: no far bushes")

Commit 8d866c8 exactly (the newest on the branch; its message does not start with "measure:"), following its
`docs/looktest/MEASURE.md` ("round 6, livelier planets"). Built with `go build -o /tmp/orbitfall-look ./cmd/game` in
its own worktree; same Mac, same settings file S (vsync off, `fps_cap` 0, MSAA on), 1280x800 window. Files are
in `round6-8d866c8/`. Every run exited with status 0, and no log has a panic.

One change from the file as written: the `-demo-quality` run was given a copy of S, not S itself, because in
rounds 3 and 4 that run wrote `"quality":"high"` into its settings file, which would have changed S for the later
runs. This time the copy came back without a `quality` value, so S would not have changed either way.

### 1. Speed (one run each; anything under 90 FPS repeated once)

| run | timed frames | units | frame time | FPS |
|---|---|---|---|---|
| `match-high` | 1190 | 121 | 6.42 ms | 155.8 |
| `match-low` | 1190 | 121 | 2.11 ms | 473.4 |
| `high-war-base` | 440 | 35 | 11.84 ms | **84.5** |
| `high-war-base`, repeat | 440 | 35 | 11.93 ms | **83.8** |
| `high-jungle` | 390 | 2 | 5.87 ms | 170.2 |
| `low-jungle` | 390 | 2 | 0.78 ms | 1281.9 |
| `high-orbit` | 390 | 2 | 8.72 ms | 114.6 |

`high-war-base` is the only run under 90 FPS, in both tries. In round 5 the same run was 11.52 ms (86.8 FPS),
so it is about 0.4 ms slower with the livelier planets. The match on High is unchanged (6.45 → 6.42 ms).

Loading times printed by the `-demo-quality low,high` run (`quality.png`):

```
quality low loaded in 0.61 s
quality high loaded in 0.85 s
```

Round 4 had 0.54 s for Low and 0.79–0.80 s for High.

### Pictures

I looked at `high-jungle.png`, `low-jungle.png`, `high-orbit.png` and a frame of the site clip; they show what
the file describes (dense jungle with trees and palms, the planet from orbit with biomes, snow, lava and rivers,
and a building site in the jungle). `low-jungle.png` has a plain gradient sky with no clouds, while High has
clouds; I have not checked whether Low is meant to have clouds.

### 2. Clips

All joined as in earlier rounds with a small Swift program using macOS's built-in AVFoundation (nothing
installed): H.264, 1280x800, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair differs.

| file | frames | length | size |
|---|---|---|---|
| `tour-high.mp4` | 1440 | 24.0 s | 30 MB |
| `site-high.mp4` | 660 | 11.0 s | 14 MB |
| `match-high.mp4` | 1440 | 24.0 s | 29 MB |

Only the mp4s are committed. This round's PNG frames were deleted after joining. (Frames from rounds 1 to 5 are
still in the measuring session's scratch folder; deleting them was refused then.)
