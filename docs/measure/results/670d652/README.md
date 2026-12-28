# Horde round 4: measure/horde 670d652 ("measure: horde round 4, cheaper textures, glow and models")

Same Mac, macOS, settings file and rules as rounds 1 to 3 (`../46a56bb/README.md`): vsync off, `fps_cap` 0,
MSAA on, 1280x800. Built in its own worktree from commit 670d652 with the `go build` line in its `MEASURE.md`.
Every command in the file was run as written; nothing was skipped. All 31 runs exited with status 0. Each run is
8 timed seconds after 12 warm-up seconds, fog off. Orbitfall was not open.

### Every battle, both looks (High at `-look-scale 2`)

| battle | camera | units | High FPS | High mean / 99% ms | High over 16.7 ms | Low FPS | Low mean / 99% ms | Low over 16.7 ms |
|---|---|---|---|---|---|---|---|---|
| tiny | army | 1002 | 162.6 | 6.15 / 8.17 | 0.0% | 239.6 | 4.17 / 5.12 | 0.0% |
| tiny | front | 1002 | 155.5 | 6.43 / 8.28 | 0.0% | 266.9 | 3.75 / 5.14 | 0.0% |
| tiny | close | 1002 | 155.6 | 6.43 / 8.13 | 0.0% | 295.8 | 3.38 / 4.84 | 0.0% |
| large | army | 202 | 154.0 | 6.49 / 8.13 | 0.0% | 445.2 | 2.25 / 3.78 | 0.0% |
| large | front | 202 | 127.6 | 7.84 / 9.07 | 0.0% | 473.2 | 2.11 / 3.27 | 0.0% |
| large | close | 202 | 147.0 | 6.80 / 8.90 | 0.1% | 477.5 | 2.09 / 3.28 | 0.0% |
| titans | army | 1002 | 103.4 | 9.67 / 11.30 | 0.0% | 131.2 | 7.62 / 8.71 | 0.0% |
| titans | front | 1002 | 117.9 | 8.48 / 10.33 | 0.0% | 200.4 | 4.99 / 6.66 | 0.0% |
| titans | close | 1002 | 134.2 | 7.45 / 9.18 | 0.1% | 297.1 | 3.37 / 4.85 | 0.0% |

### What is left to gain (High, `-look-scale 2`; saved = full run minus this run)

| part left out | titans front FPS | mean ms | saved | small units army FPS | mean ms | saved |
|---|---|---|---|---|---|---|
| shadows | 125.9 | 7.94 | +0.54 | 181.0 | 5.53 | +0.62 |
| ground | 120.1 | 8.32 | +0.16 | 162.0 | 6.17 | -0.02 |
| units | 130.1 | 7.69 | +0.79 | 170.6 | 5.86 | +0.29 |
| plants | 119.0 | 8.40 | +0.08 | 160.6 | 6.23 | -0.08 |
| effects | 121.5 | 8.23 | +0.25 | 170.0 | 5.88 | +0.27 |
| glow | 120.6 | 8.29 | +0.19 | 165.8 | 6.03 | +0.12 |

### Titans, front, High as the game runs it (no `-look-scale`), with a picture

117.7 FPS, mean 8.50 ms, 99% 10.38 ms, 0.0% over 16.7 ms, 1002 units. Picture: `titans-front.png`.

The picture looks right: both titan armies drawn as full models with health bars, explosions, smoke and the
lava-cracked ground; no "?" icons (round 1 had them on every titan).

## Short reading

- High at full 2 x 2 pixels now runs every battle at 103–163 FPS with no frame over 16.7 ms (at most 0.1%).
  Low runs 131–478 FPS.
- Against round 3 (same scenes and `-look-scale 2`): small units army 75.6 → 162.6 FPS, titans front 55.2 → 117.9,
  titans army 61.2 → 103.4.
- What is left on High is small: shadows 0.5–0.6 ms, units 0.3–0.8 ms, effects about 0.25 ms; ground, plants and
  glow under 0.2 ms.
- Titans, army camera on Low (131 FPS, 7.6 ms) is the slowest Low scene by far, only a little faster than
  titans army on High (103 FPS); its parts were not broken down in this round.
