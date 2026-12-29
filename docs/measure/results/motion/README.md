# Units that move like the real thing: results

- **A:** main at `47f9653`.
- **B:** `measure/motion` at `b12e690` ("measure: units that move like the real thing").
- Both built as written in the section "Units that move like the real thing" of `docs/measure/MEASURE.md`. I put A's
  worktree beside my other worktrees instead of at `/tmp/orbitfall-main`, and removed it afterwards.

## Setup

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, as in the earlier
  rounds. Window 1280x800, in front.
- **Kept awake:** caffeinate ran for the whole test, from 16:45 to 16:59 UTC on 29 Dec 2026.
- **Anything else using the Mac:** nothing heavy. Just before the runs, `top` showed WindowServer at 24% CPU, with
  bluetoothd, sharingd, the Claude app and an idle GoLand each at 3–5%. Nobody was using the Mac, and Orbitfall wasn't
  open.

All 40 timed runs, both simbench runs and all 7 settings runs exited with code 0. Nothing failed or was skipped.

## Before and after: 15 s each, `-horde-warm 8`

**No second fell under 60 FPS in any of the 40 runs.** The lowest second was 69 FPS (B, titans, close camera, High).

In each half of the table, "avg" is the average FPS, "slowest s" is the lowest FPS of any whole second, and "longest"
is the longest single frame in ms. "Slowest 1%" is B's slowest 1% of frames, as FPS.

| horde | camera | look | units in view | A avg | A slowest s | A longest | B avg | B slowest s | B longest | B slowest 1% | B − A avg |
|---|---|---|---|---|---|---|---|---|---|---|---|
| tiny | army | High | 996 | 144.1 | 139 | 9.88 | 149.4 | 145 | 8.81 | 117.7 | +5.3 |
| tiny | front | High | 774 | 115.7 | 109 | 11.74 | 119.2 | 110 | 11.40 | 91.9 | +3.5 |
| tiny | close | High | 613 | 136.7 | 116 | 11.47 | 144.6 | 125 | 10.09 | 103.6 | +7.9 |
| large | army | High | 201 | 140.7 | 137 | 8.95 | 144.0 | 141 | 9.85 | 113.7 | +3.3 |
| large | front | High | 169 | 104.6 | 95 | 19.89 | 111.1 | 101 | 14.52 | 86.4 | +6.5 |
| large | close | High | 135 | 106.4 | 73 | 21.87 | 123.0 | 81 | 20.61 | 71.9 | +16.6 |
| titans | army | High | 1000 | 116.3 | 110 | 11.45 | 118.5 | 113 | 17.17 | 87.8 | +2.2 |
| titans | front | High | 697 | 99.6 | 87 | 13.14 | 95.6 | 84 | 14.64 | 71.1 | −4.0 |
| titans | close | High | 217 | 97.3 | 75 | 14.82 | 86.6 | 69 | 18.55 | 56.1 | −10.7 |
| colossi | army | High | 241 | 123.5 | 119 | 9.55 | 125.1 | 121 | 14.89 | 101.5 | +1.6 |
| tiny | army | Low | 996 | 222.0 | 218 | 9.29 | 195.6 | 179 | 13.02 | 127.0 | −26.4 |
| tiny | front | Low | 774 | 234.2 | 222 | 8.30 | 222.7 | 211 | 8.14 | 150.7 | −11.5 |
| tiny | close | Low | 614 | 239.8 | 237 | 6.12 | 238.3 | 230 | 6.90 | 164.8 | −1.5 |
| large | army | Low | 201 | 362.6 | 360 | 9.85 | 362.0 | 356 | 10.71 | 222.5 | −0.6 |
| large | front | Low | 169 | 353.1 | 325 | 9.01 | 365.8 | 340 | 10.79 | 189.5 | +12.7 |
| large | close | Low | 135 | 456.9 | 419 | 9.45 | 462.5 | 428 | 9.19 | 250.6 | +5.6 |
| titans | army | Low | 1000 | 162.3 | 157 | 8.69 | 139.5 | 120 | 13.23 | 102.5 | −22.8 |
| titans | front | Low | 698 | 208.4 | 206 | 14.03 | 180.1 | 175 | 11.57 | 122.6 | −28.3 |
| titans | close | Low | 217 | 244.0 | 237 | 10.07 | 239.7 | 237 | 11.66 | 164.7 | −4.3 |
| colossi | army | Low | 241 | 281.0 | 262 | 11.05 | 296.4 | 279 | 11.25 | 191.5 | +15.4 |

- **High:** B is as fast as A or faster in 8 of the 10 runs; the savings pay for the new motion. It's slower in the two
  titan runs where the camera is near: front (−4 FPS) and close (−10.7 FPS, slowest second 69 against 75). Close titans
  are where the new motion is most visible, and their slowest 1% drops to 56 FPS.
- **Low:** B is clearly slower with the big crowds: tiny army −26, titans army −23 and titans front −28 FPS. Low still
  runs at 120 FPS or more in every second, but the savings don't cover the new motion there. Low may be keeping some
  of the motion, or the motion costs more where little else is drawn.
- **Longest frames:** a few of B's are longer than A's in the titans and colossi army runs (14–17 ms against
  10–11 ms). The longest frame in either build was 21.9 ms (A, large close High).

## Simulation (`simbench -horde tiny,large,titans,colossi -ticks 800`)

| horde | A ms/tick mean / p99 / max | B ms/tick mean / p99 / max |
|---|---|---|
| tiny | 1.63 / 2.21 / 3.39 | 1.62 / 2.25 / 3.44 |
| large | 0.30 / 0.58 / 1.55 | 0.30 / 0.56 / 1.52 |
| titans | 1.63 / 3.46 / 5.72 | 1.66 / 3.66 / 5.68 |
| colossi | 0.43 / 1.02 / 1.84 | 0.43 / 1.01 / 1.84 |

The simulation costs the same in both builds, so the new motion is only in the drawing. The state hashes differ
between A and B, and B has a unit or two more in tiny and titans. So B's sim plays out differently, as you'd expect
from units with weight.

## What the settings are worth (B, tiny, front camera, High, 10 s)

| settings | avg FPS | ms a frame | saved against "all" | slowest second | longest ms |
|---|---|---|---|---|---|
| all (default) | 122.4 | 8.17 | – | 115 | 10.45 |
| motion off | 122.7 | 8.15 | 0.02 ms | 115 | 14.08 |
| shadows basic | 124.3 | 8.05 | 0.12 ms | 117 | 10.86 |
| shadows off | 130.5 | 7.66 | 0.51 ms | 123 | 10.08 |
| picture off (contact shadows, glow, clouds, grass, smoothing) | 176.6 | 5.66 | **2.51 ms** | 172 | 12.03 |
| effects few (particles, smoke, lights, dust, sparks, debris) | 144.7 | 6.91 | 1.26 ms | 136 | 8.81 |
| everything off | 291.5 | 3.43 | **4.74 ms** | 284 | 12.98 |

- **The motion itself costs almost nothing here:** turning it off saves 0.02 ms a frame.
- **The biggest single saving is the picture group:** 2.5 ms, about 30% of the frame.
- **Everything off:** 291 FPS, more than twice the default.

## Clips

`ledges.mp4` and `climb.mp4` show `/tmp/B -settings S -demo-stage <ledges|climb> -ai=false -fog=false -moon=false
-clean`. Each is 10 s at 60 fps, 1280x800, H.264, under 5 MB.

I didn't record them from the screen. Each is the game's own frame-by-frame record (`-record D -frames 600`) of a
real window on this Mac's graphics card, joined into an mp4 with AVFoundation.

- **ledges:** a column of tanks drives up a snowy slope to a rock ledge. Each hull tilts with the ground, and dust
  kicks up from the tracks.
- **climb:** a big walker steps up onto the ledge with its feet planted on the slope, and a smaller walker follows
  behind.
