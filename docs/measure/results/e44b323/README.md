# Horde round 2: measure/horde e44b323 ("measure: horde round 2, what costs the graphics card the most")

Same Mac, macOS, settings file and rules as round 1 (`../46a56bb/README.md`): vsync off, `fps_cap` 0, MSAA on,
1280x800. Built in its own worktree from commit e44b323 with the two `go build` lines in its `MEASURE.md`.
Every command in the file was run as written; nothing was skipped. All 27 game runs and simbench exited with
status 0. No pictures were asked for. Each run is 10 timed seconds after 12 warm-up seconds, High unless noted.

The first attempt sat idle for about 10 minutes because my check for "Orbitfall already open" matched my own
build command's text; it was fixed to look only at process names and the runs started again from the beginning.
Orbitfall was not open during the runs.

### Titans, army camera, High, one part left out at a time

| run | units | FPS | mean ms | 99% ms | over 16.7 ms | no-tick mean ms |
|---|---|---|---|---|---|---|
| titans-army-skip-none | 1002 | 61.3 | 16.30 | 17.58 | 18.1% | 16.28 |
| titans-army-skip-shadows | 1002 | 64.0 | 15.64 | 16.80 | 1.6% | 15.58 |
| titans-army-skip-wide | 1002 | 61.8 | 16.19 | 17.07 | 15.4% | 16.16 |
| titans-army-skip-ground | 1002 | 77.9 | 12.84 | 13.93 | 0.5% | 12.79 |
| titans-army-skip-water | 1002 | 60.6 | 16.50 | 17.46 | 28.0% | 16.48 |
| titans-army-skip-plants | 1002 | 61.1 | 16.35 | 17.49 | 23.4% | 16.32 |
| titans-army-skip-units | 1002 | 80.5 | 12.43 | 13.91 | 0.6% | 12.39 |
| titans-army-skip-effects | 1002 | 61.2 | 16.33 | 16.89 | 5.7% | 16.28 |
| titans-army-skip-glow | 1002 | 74.7 | 13.39 | 15.67 | 0.4% | 13.34 |

### Titans, front camera, High, one part left out at a time

| run | units | FPS | mean ms | 99% ms | over 16.7 ms | no-tick mean ms |
|---|---|---|---|---|---|---|
| titans-front-skip-none | 1002 | 56.0 | 17.86 | 18.56 | 100.0% | 17.85 |
| titans-front-skip-shadows | 1002 | 59.8 | 16.71 | 17.37 | 51.8% | 16.68 |
| titans-front-skip-wide | 1002 | 57.4 | 17.42 | 19.19 | 100.0% | 17.38 |
| titans-front-skip-ground | 1002 | 69.8 | 14.33 | 15.09 | 0.6% | 14.31 |
| titans-front-skip-water | 1002 | 55.7 | 17.97 | 18.94 | 100.0% | 17.93 |
| titans-front-skip-plants | 1002 | 56.2 | 17.80 | 20.33 | 100.0% | 17.78 |
| titans-front-skip-units | 1002 | 88.3 | 11.33 | 11.76 | 0.5% | 11.29 |
| titans-front-skip-effects | 1002 | 55.4 | 18.05 | 18.59 | 100.0% | 17.96 |
| titans-front-skip-glow | 1002 | 67.9 | 14.73 | 16.27 | 0.1% | 14.69 |

### Small units, army camera, High, one part left out at a time

| run | units | FPS | mean ms | 99% ms | over 16.7 ms | no-tick mean ms |
|---|---|---|---|---|---|---|
| tiny-army-skip-none | 1000 | 75.1 | 13.31 | 14.43 | 0.5% | 13.20 |
| tiny-army-skip-shadows | 1000 | 81.9 | 12.21 | 13.28 | 0.5% | 12.11 |
| tiny-army-skip-ground | 1000 | 136.2 | 7.34 | 8.63 | 0.0% | 7.30 |
| tiny-army-skip-plants | 1000 | 76.9 | 13.01 | 14.18 | 0.5% | 12.91 |
| tiny-army-skip-effects | 1000 | 75.5 | 13.24 | 14.40 | 0.5% | 13.15 |
| tiny-army-skip-glow | 1000 | 87.2 | 11.46 | 13.08 | 0.0% | 11.37 |

### The fixes so far

| run | units | FPS | mean ms | 99% ms | over 16.7 ms | no-tick mean ms |
|---|---|---|---|---|---|---|
| tiny-front-high-selected | 1000 | 102.4 | 9.77 | 11.26 | 0.0% | 9.69 |
| tiny-army-high-ai | 1001 | 75.4 | 13.27 | 14.46 | 0.7% | 13.16 |
| titans-army-low | 1002 | 134.5 | 7.44 | 8.69 | 0.0% | 7.37 |

### Headless sim (`sim.txt`, 800 ticks, seed 5)

```
horde     units  shots  fresh | ms per tick: mean  p50  p99  max | snapshot mean/max |   KB/tick     GCs  hash
tiny        999    297   3803 |              1.50  1.48  2.22  3.10 |      0.06 /  0.22 |       346      16  d387c5a4910918fe
large       202     58    354 |              0.29  0.29  0.56  1.48 |      0.02 /  0.10 |        99       5  9ef520ed77ad806d
titans     1001    201    566 |              1.58  1.49  3.55  6.17 |      0.06 /  0.20 |       319      15  eab5999a7802e2fc
```

## Short reading

- Titans, army camera: the full picture is 16.3 ms (61 FPS). Leaving out the units saves 3.9 ms, the ground 3.5 ms,
  glow 2.9 ms, shadows 0.7 ms; wide, water, plants and effects make no clear difference (under 0.2 ms).
- Titans, front camera: 17.9 ms (56 FPS), every frame over 16.7 ms. Units save 6.5 ms, ground 3.5 ms, glow 3.1 ms,
  shadows 1.2 ms.
- Small units, army camera: 13.3 ms (75 FPS). The ground saves 6.0 ms, glow 1.9 ms, shadows 1.1 ms.
- Against round 1 (same scenes, 40 s runs then): tiny-army-high 67.5 → 75.1 FPS, titans-army-high 52.3 → 61.3,
  titans-front-high 49.3 → 56.0. The whole army selected: 40 → 102 FPS. With the AI on: 62 → 75 FPS.
  Titans on Low: 120 → 135 FPS. Round 2 timed 10 s after warm-up, so the start of the march is not in it.
- Sim per tick (headless): tiny 4.92 → 1.50 ms mean, titans 7.35 → 1.58 ms, worst titans tick 85 → 6.2 ms. The hashes
  match round 1, so the sim gives the same results.
