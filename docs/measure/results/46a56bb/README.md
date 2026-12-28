# Horde round 1: measure/horde 46a56bb ("measure: horde round 1, before any speed fix")

Measured on the Mac, following `docs/measure/MEASURE.md` of commit 46a56bb, built in its own worktree with
`go build -o /tmp/orbitfall-horde ./cmd/game && go build -o /tmp/simbench-horde ./cmd/simbench`.

## Mac and settings

| | |
|---|---|
| Chip | Apple M5 Pro (GPU 20 cores), 18 CPU cores (6 + 12), 48 GB |
| macOS | 27.0.1 (26A434) |
| Display | built-in Liquid Retina XDR, 3456 x 2234 Retina |
| OpenGL (raylib) | 4.1 Metal - 91.7, GLSL 4.10 |
| Go | go1.27.1 darwin/arm64 |
| Settings file S | `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, other values default; window 1280x800 |

Every command in the file was run as written; nothing was skipped. The two CPU profiles were written to the
measuring session's scratch folder instead of `/tmp` (same contents); only the `pprof -top` text is committed.
Every run exited with status 0. Nothing else heavy was running.

## Results

From each run's `-perf-out` report (`<run>.txt` in this folder): "all" frames, plus the fighting-only FPS and
the simulation and "finish" parts. Units is the most units at once.

| run | units (most) | FPS | mean ms | median | 99% ms | slowest 1% FPS | frames over 16.7 ms | fighting FPS | sim mean / 99% ms | finish ms |
|---|---|---|---|---|---|---|---|---|---|---|
| tiny-army-high | 1001 | 67.5 | 14.81 | 13.11 | 28.43 | 33.7 | 15.8% | 67.3 | 1.50 / 11.73 | 7.53 |
| large-army-high | 201 | 71.6 | 13.98 | 14.04 | 16.66 | 56.9 | 1.0% | 71.1 | 0.31 / 2.92 | 8.15 |
| titans-army-high | 1002 | 52.3 | 19.10 | 17.19 | 36.33 | 18.9 | 55.1% | 52.3 | 2.91 / 19.56 | 6.28 |
| tiny-front-high | 1001 | 95.2 | 10.50 | 9.25 | 24.39 | 38.8 | 6.0% | 94.6 | 1.09 / 11.50 | 3.88 |
| large-front-high | 201 | 92.1 | 10.86 | 11.08 | 13.85 | 67.9 | 0.0% | 90.3 | 0.24 / 2.89 | 5.49 |
| titans-front-high | 1002 | 49.3 | 20.29 | 17.84 | 37.65 | 18.5 | 84.7% | 49.3 | 3.12 / 19.69 | 9.93 |
| tiny-close-high | 1001 | 114.1 | 8.76 | 7.68 | 22.56 | 41.6 | 4.7% | 113.2 | 0.91 / 11.06 | 2.62 |
| large-close-high | 201 | 122.8 | 8.15 | 8.24 | 12.22 | 79.2 | 0.0% | 118.5 | 0.18 / 2.81 | 2.87 |
| titans-close-high | 1002 | 69.9 | 14.30 | 13.54 | 31.83 | 22.8 | 14.7% | 69.9 | 2.17 / 19.09 | 6.26 |
| tiny-army-low | 1001 | 218.4 | 4.58 | 3.70 | 17.55 | 52.5 | 1.8% | 216.7 | 0.46 / 9.76 | 0.00 |
| large-army-low | 201 | 431.3 | 2.32 | 2.12 | 6.47 | 146.8 | 0.0% | 429.0 | 0.05 / 2.47 | 0.00 |
| titans-army-low | 1002 | 120.0 | 8.33 | 6.99 | 25.17 | 31.1 | 4.4% | 120.0 | 1.24 / 17.71 | 0.01 |
| tiny-front-low | 1001 | 267.2 | 3.74 | 3.08 | 16.77 | 55.0 | 1.1% | 265.4 | 0.38 / 9.45 | 0.00 |
| large-front-low | 201 | 485.0 | 2.06 | 1.83 | 5.70 | 157.0 | 0.0% | 475.4 | 0.05 / 2.38 | 0.00 |
| titans-front-low | 1002 | 179.0 | 5.59 | 4.64 | 22.83 | 35.7 | 3.0% | 179.0 | 0.85 / 17.28 | 0.00 |
| tiny-close-low | 1001 | 288.4 | 3.47 | 2.91 | 16.66 | 55.2 | 1.0% | 286.9 | 0.36 / 9.49 | 0.00 |
| large-close-low | 201 | 499.5 | 2.00 | 1.81 | 5.66 | 157.7 | 0.0% | 488.7 | 0.04 / 2.38 | 0.00 |
| titans-close-low | 1002 | 260.2 | 3.84 | 3.06 | 20.68 | 40.5 | 2.0% | 260.2 | 0.58 / 16.82 | 0.00 |
| titans-army-high-scale1 | 1002 | 80.8 | 12.37 | 10.59 | 29.01 | 25.8 | 8.0% | 80.8 | 1.84 / 18.31 | 1.25 |
| tiny-army-high-scale1 | 1001 | 112.3 | 8.90 | 7.74 | 22.67 | 41.9 | 4.9% | 112.3 | 0.95 / 11.38 | 2.18 |
| tiny-front-high-selected | 1001 | 40.2 | 24.88 | 23.01 | 38.16 | 25.1 | 100.0% | 40.2 | 2.66 / 12.83 | 0.76 |
| tiny-army-high-ai | 1001 | 61.8 | 16.17 | 13.34 | 42.33 | 16.8 | 21.1% | 61.8 | 2.56 / 28.38 | 7.50 |
| match-high | 125 | 140.5 | 7.12 | 6.75 | 8.81 | 92.6 | 0.0% | 140.5 | 0.07 / 1.12 | 2.77 |

### Headless sim (`sim.txt`, 800 ticks, seed 5)

```
horde     units  shots  fresh | ms per tick: mean  p50  p99  max | snapshot mean/max |   KB/tick     GCs  hash
tiny        999    297   3803 |              4.92  3.39 15.16 24.98 |      0.05 /  0.25 |       315      35  d387c5a4910918fe
large       202     58    354 |              0.99  0.49  3.17  5.56 |      0.01 /  0.11 |        66       9  9ef520ed77ad806d
titans     1001    201    566 |              7.35  3.43 41.11 84.94 |      0.06 /  0.21 |       295      33  eab5999a7802e2fc
```

### Profiles

`titans-prof.txt` and `tiny-prof.txt` (top 45 by own time, then top 70 by cumulative time). In the titans
profile, `runtime.cgocall` (calls into raylib/OpenGL) is 34% of samples and `lookgen.(*bvh).hit` 17% cumulative.

## Short reading

- 500 small a side (`tiny`, 1001 units): High 67 FPS from the army camera, 95 front, 114 close; Low 218–288 FPS.
  The worst frames come with sim ticks: the simulation part reaches 11–12 ms at the 99th percentile.
- 100 large a side (`large`, 201 units): High 72–123 FPS, Low 431–500 FPS; smooth (1% or fewer frames over 16.7 ms).
- 500 titans a side (`titans`, 1002 units): High 49–70 FPS, with 55% (army) and 85% (front) of frames over
  16.7 ms; Low 120–260 FPS. The sim alone is 7.35 ms a tick on average and up to 85 ms (headless).
- `-look-scale 1` lifts titans-army-high from 52 to 81 FPS and tiny-army-high from 68 to 112 FPS.
- With the whole tiny army selected (`-horde-select`), front High drops from 95 to 40 FPS, every frame over 16.7 ms.
- With the AI on (`-horde-ai`), tiny-army-high goes from 68 to 62 FPS; its sim 99% reaches 28 ms.
- The real match on High: 141 FPS.

## Pictures that look wrong

- `tiny-close-high.png` and `tiny-close-low.png`: the camera seems to be below the ground or the water. The view
  is upside down: trees and rocks hang from the top edge, the sky fills the lower half, and the army sits
  in a band across the middle. `large-close-*` and `titans-close-*` look normal (camera beside the units).
  Both runs exited normally; their logs end without errors.
- In every titans picture each unit carries a "?" strategic icon (the units are named "Titan bot (test)").
