# Teleporters and transports: results for 24923ff

Commit `24923fffce2acd894a4490d727ae48ccb2c7d3af` ("measure: 500 units through teleporters under 100 transports"),
from branch `measure/planets`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, the same as in the
  horde rounds. Window 1280x800, in front, with nothing heavy running.
- **Build:** `go build -o /tmp/orbitfall-planets ./cmd/game`.
- **Runs:** each one was `/tmp/orbitfall-planets -mute -settings S ...`, exactly as written in `docs/measure/MEASURE.md`.

All eight timed runs and the clip exited with code 0.

## Numbers

| run | look | units (in view) | FPS | mean ms | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms | sim ms/tick (mean / worst) |
|---|---|---|---|---|---|---|---|---|---|
| crossing | High | 714 (712) | 183.2 | 5.46 | 7.27 | 8.33 | 133.8 | 0.0% | 0.77 / 1.14 |
| crossing | Low | 714 (712) | 431.0 | 2.32 | 3.89 | 11.76 | 243.5 | 0.0% | 0.73 / 1.02 |
| tiny army | High | 998 (996) | 154.3 | 6.48 | 8.38 | 8.82 | 117.8 | 0.0% | 1.83 / 3.46 |
| tiny army | Low | 999 (997) | 246.5 | 4.06 | 4.99 | 9.72 | 188.7 | 0.0% | 1.83 / 2.63 |
| large army | High | 202 (201) | 148.1 | 6.75 | 8.31 | 9.11 | 118.2 | 0.0% | 0.41 / 0.79 |
| large army | Low | 202 (201) | 452.7 | 2.21 | 3.78 | 9.37 | 251.3 | 0.0% | 0.41 / 0.79 |
| titans army | High | 1001 (1000) | 120.0 | 8.33 | 8.90 | 13.65 | 102.3 | 0.0% | 1.97 / 5.47 |
| titans army | Low | 1001 (1000) | 180.6 | 5.54 | 6.85 | 12.86 | 139.2 | 0.0% | 1.94 / 5.36 |

The crossing scene has 714 units: the 500 small units, the 100 transports, and the teleporters, commander and other
pieces. No frame took longer than 16.7 ms in any run. The battles are close to horde round 6 (6a1f29d, army camera, High):

| | tiny | large | titans |
|---|---|---|---|
| round 6 | 153 | 145 | 120 |
| this round | 154 | 148 | 120 |

The crossing report's first line says `perf  army  high`, with nothing in the place where the battle kind usually
goes. That's only how the label is written, but it may be worth naming the scene there.

## Pictures

- `crossing-high.png` and `crossing-low.png`, taken at tick about 460:
  - The teleporters stand on a grassy hill, and the selected one has a wireframe dome around it.
  - A rank of blue tanks fills the foreground.
  - A long curved line of blue unit icons runs from the right edge into the middle teleporters. These are most likely
    the transports flying over, shown as icons.
  - Low looks the same as High apart from flatter light and sky. Nothing looks broken.
- `crossing.mp4`, the clip (with `-clean`, so no icons and no interface):
  - At the start, three blocks of small bots stand in front of the teleporters.
  - Around the middle, they're crowding into the gates.
  - Near the end, the bots are gone and a rank of tanks is in the foreground.
  - **The 100 transports can't be made out as models in the frames I looked at (1 s, 7.5 s and 14 s).** In the
    screenshots they only show up as icons. This may be worth a look: they may be too high or too small for this
    camera, or out of frame.

## Clip

`crossing.mp4`:

- **Format:** H.264 High profile (level 4.0), 4:2:0 (yuv420p), 8-bit, 1280x800.
- **Length:** 900 frames, 15.000 s, at 60.00 frames a second, with an even 16.7 ms gap between frames.
- **Size:** 14.1 MB, encoded at 7.5 Mbit/s with the same AVFoundation encoder as the earlier 60 fps videos.

The first clip run wrote no frames. The game exited with code 0 but logged "Failed to open file" for every frame,
because the `-record` folder didn't exist yet and this build doesn't create it. I created the empty folder and ran the
same command again, and that run wrote all 900 frames. If `-record` should create its folder itself, that's a
small fix to make.

I deleted the frames after encoding.
