# Horde round 3: measure/horde 3820a18 ("measure: horde round 3, which parts of High's picture cost what")

Same Mac, macOS, settings file and rules as rounds 1 and 2 (`../46a56bb/README.md`): vsync off, `fps_cap` 0,
MSAA on, 1280x800. Built in its own worktree from commit 3820a18 with the `go build` line in its `MEASURE.md`.
Every command in the file was run as written; nothing was skipped. All 39 runs exited with status 0. No
pictures were asked for. Each run is 8 timed seconds after 12 warm-up seconds, High. Orbitfall was not open.

"saved vs none" is the `none` run's mean frame time minus this run's: positive means that cheaper version made
the frame faster, negative means slower (within run-to-run noise, roughly ±0.2 ms).

### Small units, army camera, `-look-scale 2`

| run | units | FPS | mean ms | saved vs none | 99% ms | over 16.7 ms |
|---|---|---|---|---|---|---|
| `none` | 1001 | 75.6 | 13.22 |  | 14.39 | 0.7% |
| `taps` | 1001 | 74.4 | 13.43 | -0.21 | 14.76 | 0.8% |
| `noshade` | 1001 | 75.3 | 13.28 | -0.06 | 14.37 | 0.7% |
| `cloud` | 1001 | 83.4 | 11.98 | +1.24 | 13.53 | 0.7% |
| `macro` | 1001 | 81.8 | 12.23 | +0.99 | 13.38 | 0.6% |
| `grad` | 1001 | 79.3 | 12.61 | +0.61 | 13.73 | 0.6% |
| `aniso` | 1001 | 120.0 | 8.33 | +4.89 | 9.31 | 0.0% |
| `oneaxis` | 1001 | 112.5 | 8.89 | +4.33 | 10.74 | 0.0% |
| `ao` | 1001 | 75.8 | 13.19 | +0.03 | 14.34 | 0.8% |
| `aoblur` | 1001 | 75.1 | 13.31 | -0.09 | 14.55 | 0.7% |
| `bloom` | 1001 | 84.0 | 11.91 | +1.31 | 13.30 | 0.0% |
| `glow` | 1001 | 86.8 | 11.52 | +1.70 | 13.18 | 0.0% |
| `taps,cloud,grad` | 1001 | 87.4 | 11.44 | +1.78 | 12.57 | 0.6% |

### Titans, front camera, `-look-scale 2`

| run | units | FPS | mean ms | saved vs none | 99% ms | over 16.7 ms |
|---|---|---|---|---|---|---|
| `none` | 1002 | 55.2 | 18.10 |  | 24.77 | 100.0% |
| `taps` | 1002 | 55.2 | 18.11 | -0.01 | 18.87 | 100.0% |
| `noshade` | 1002 | 55.6 | 17.98 | +0.12 | 24.52 | 100.0% |
| `cloud` | 1002 | 61.1 | 16.36 | +1.74 | 16.86 | 4.5% |
| `unittex` | 1002 | 67.0 | 14.94 | +3.16 | 15.59 | 0.9% |
| `lod` | 1002 | 62.4 | 16.03 | +2.07 | 16.70 | 1.0% |
| `aniso` | 1002 | 85.6 | 11.68 | +6.42 | 12.40 | 0.6% |
| `grad` | 1002 | 57.3 | 17.46 | +0.64 | 18.07 | 99.8% |
| `ao` | 1002 | 56.1 | 17.83 | +0.27 | 18.42 | 100.0% |
| `bloom` | 1002 | 67.0 | 14.93 | +3.17 | 16.22 | 0.4% |
| `taps,cloud,grad,lod` | 1002 | 72.4 | 13.82 | +4.28 | 14.29 | 0.7% |

### Titans, army camera, `-look-scale 2`

| run | units | FPS | mean ms | saved vs none | 99% ms | over 16.7 ms |
|---|---|---|---|---|---|---|
| `none` | 1002 | 61.2 | 16.34 |  | 17.09 | 3.1% |
| `taps` | 1002 | 60.7 | 16.47 | -0.13 | 22.58 | 12.1% |
| `cloud` | 1002 | 71.4 | 14.00 | +2.34 | 14.59 | 0.7% |
| `grad` | 1002 | 64.2 | 15.57 | +0.77 | 16.02 | 0.8% |
| `lod` | 1002 | 63.1 | 15.84 | +0.50 | 16.41 | 0.8% |
| `taps,cloud,grad,lod` | 1002 | 75.3 | 13.27 | +3.07 | 13.89 | 0.7% |

### The game as it is now (High eases off by itself)

| battle | camera | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|---|
| tiny | army | 1002 | 74.4 | 13.44 | 15.30 | 52.3 | 0.8% |
| tiny | front | 1002 | 100.7 | 9.93 | 11.24 | 68.9 | 0.0% |
| tiny | close | 1002 | 119.9 | 8.34 | 9.63 | 80.5 | 0.0% |
| large | army | 202 | 73.8 | 13.55 | 14.42 | 56.8 | 0.7% |
| large | front | 202 | 90.2 | 11.08 | 12.08 | 59.4 | 0.1% |
| large | close | 202 | 128.2 | 7.80 | 10.90 | 62.6 | 0.4% |
| titans | army | 1002 | 61.0 | 16.39 | 18.34 | 43.0 | 8.2% |
| titans | front | 1002 | 61.4 | 16.30 | 17.01 | 43.5 | 3.5% |
| titans | close | 1002 | 83.8 | 11.93 | 13.31 | 53.4 | 0.7% |

## Short reading

- `aniso` is by far the biggest single saving: 4.9 ms on small units (75 → 120 FPS) and 6.4 ms on titans front
  (55 → 86 FPS). `oneaxis` saves 4.3 ms on small units.
- Next: `bloom` (1.3 ms small, 3.2 ms titans front), `unittex` (3.2 ms titans front), `cloud` (1.2–2.3 ms),
  `glow` (1.7 ms small), `lod` (0.5–2.1 ms), `macro` (1.0 ms), `grad` (0.6–0.8 ms).
- `taps`, `noshade`, `ao` and `aoblur` make no measurable difference.
- The game as it is now: small units 74–120 FPS, large 74–128 FPS, titans 61–84 FPS. Titans army 8.2% and
  front 3.5% of frames over 16.7 ms; every other scene 0.8% or less. Against round 2's full picture (same
  scenes): titans front 56.0 → 61.4 FPS with every-frame-late (100%) down to 3.5%; titans army 61.3 → 61.0;
  small units army 75.1 → 74.4.
