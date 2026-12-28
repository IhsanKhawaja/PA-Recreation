# Horde round 6 (last): measure/horde 6a1f29d ("measure: horde round 6, the final fixes and the 60 fps clip")

Same Mac, macOS, settings file S and rules as rounds 1 to 5 (`../46a56bb/README.md`, `../6e64836/README.md`):
vsync off, `fps_cap` 0, MSAA on, 1280x800. Built in its own worktree from commit 6a1f29d with the `go build` line in
its `MEASURE.md`. Every command in the file was run as written; nothing was skipped. All 22 timed runs and the
recording exited with status 0. Orbitfall was not open.

### The battles (40 s each)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|
| tiny-army-high | 979 | 152.8 | 6.55 | 8.28 | 117.5 | 0.0% |
| large-army-high | 201 | 145.2 | 6.89 | 8.38 | 117.1 | 0.0% |
| titans-army-high | 1002 | 120.0 | 8.33 | 8.89 | 105.8 | 0.0% |
| tiny-front-high | 979 | 127.4 | 7.85 | 10.09 | 93.7 | 0.0% |
| large-front-high | 201 | 117.6 | 8.50 | 11.17 | 88.6 | 0.0% |
| titans-front-high | 1002 | 106.7 | 9.37 | 12.51 | 78.5 | 0.0% |
| tiny-close-high | 979 | 152.9 | 6.54 | 9.39 | 100.6 | 0.0% |
| large-close-high | 201 | 128.3 | 7.80 | 11.43 | 82.7 | 0.1% |
| titans-close-high | 1002 | 106.3 | 9.41 | 13.88 | 69.2 | 0.0% |
| tiny-army-low | 979 | 246.0 | 4.07 | 5.46 | 171.8 | 0.0% |
| large-army-low | 201 | 444.6 | 2.25 | 4.07 | 234.8 | 0.0% |
| titans-army-low | 1002 | 183.0 | 5.46 | 6.95 | 141.2 | 0.0% |
| tiny-front-low | 979 | 261.9 | 3.82 | 5.15 | 183.5 | 0.0% |
| large-front-low | 201 | 425.3 | 2.35 | 4.38 | 215.1 | 0.0% |
| titans-front-low | 1002 | 234.2 | 4.27 | 6.03 | 158.3 | 0.0% |
| tiny-close-low | 979 | 298.8 | 3.35 | 5.15 | 186.1 | 0.0% |
| large-close-low | 201 | 495.1 | 2.02 | 3.50 | 251.6 | 0.0% |
| titans-close-low | 1002 | 307.1 | 3.26 | 4.83 | 197.2 | 0.0% |

### A battle 90 s in, with its wrecks (army camera, 10 s)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|
| tiny-late-high | 1002 | 120.0 | 8.33 | 9.06 | 106.3 | 0.0% |
| titans-late-high | 1002 | 114.9 | 8.71 | 10.61 | 86.7 | 0.0% |
| tiny-late-low | 1002 | 192.4 | 5.20 | 6.68 | 143.3 | 0.0% |
| titans-late-low | 1002 | 164.2 | 6.09 | 7.86 | 123.2 | 0.0% |

## Against round 5 (same commands)

- The battles are within a few percent of round 5 everywhere (for example titans High army / front / close
  120 / 104 / 107 → 120 / 107 / 106 FPS, tiny High 148 / 118 / 132 → 153 / 127 / 153 FPS). No run has more than 0.1%
  of frames over 16.7 ms; the slowest 1% of frames stays above 69 FPS.
- Late battles with wrecks: tiny High 118 → 120 FPS, titans High 113 → 115, tiny Low 179 → 192, titans Low 167 → 164.
  Tiny High with wrecks is now the same as round 5 without wrecks drew (120 vs 142 FPS: still 1.3 ms behind).

## Pictures

- `tiny-close-high.png` and `tiny-close-low.png` are fixed: the camera is now on the ground among the units' legs,
  the right way up (in rounds 1 and 5 it was under the ground and the picture was upside down).
- `tiny-army-*` and `tiny-front-*` look normal.

## The clip: `titans-battle.mp4`

`-horde titans -horde-cam film -fog=false -clean -look high -look-scale 2 -record D -frames 1440`, with `D` in the
measuring session's scratch folder. The 1,440 PNG frames were joined with a small Swift program using macOS's
built-in AVFoundation (nothing installed), as for the earlier 60 fps videos: H.264 High profile, 4:2:0 at 8 bits
(yuv420p), 1280x800, 7.5 Mbit/s, 24.000 s, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair of
frames differs, 22.5 MB. The middle frame shows the red titan army on the lava-cracked ground with the blue army
in front.
