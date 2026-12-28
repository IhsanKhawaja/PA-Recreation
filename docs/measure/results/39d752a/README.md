# The missile: results for 39d752a

Commit `39d752a1540eb7dbbb0c5fc93705c52cd5ec71fc` ("measure: a missile landing in an army, frame rates and a clip"),
from branch `measure/nuke`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, the same as in the
  horde rounds. Window 1280x800, in front, with nothing heavy running.
- **Build:** `go build -o /tmp/orbitfall-nuke ./cmd/game`.
- **Runs:** `/tmp/orbitfall-nuke -mute -settings S -seed 5 -ai=false -fog=false -moon=false ...`, exactly as written in
  `docs/measure/MEASURE.md`.

Both timed runs and the clip exited with code 0.

## Numbers (`-demo-stage nuke`, 25 s)

| look | FPS | mean ms | median | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms | most particles | most triangles | sim ms/tick |
|---|---|---|---|---|---|---|---|---|---|---|
| High | 190.4 | 5.25 | 4.88 | 8.26 | 9.79 | 117.0 | 0.0% | 5000 | 3.56 M | 0.04 |
| Low | 1004.2 | 1.00 | 0.82 | 2.59 | 9.18 | 352.0 | 0.0% | 1200 | 0.34 M | 0.03 |

FPS for each second, with the High run first and the Low run after the slash:

| second | 1 | 2 | 3 | 4 | 5 | 6 | 8 | 10 | 12 | 15–25 |
|---|---|---|---|---|---|---|---|---|---|---|
| FPS (High / Low) | 160/745 | 138/684 | 137/734 | 149/803 | 152/821 | 154/821 | 159/839 | 180/973 | 212/1118 | about 215/1137 |

- **When it's slowest:** in the first 3 seconds, while the fireball and the particles are at their largest (5000 at most
  on High). It's fastest once the cloud has faded. The worst single frame was 9.8 ms on High.
- **What costs most:** the High report puts most of the time in "finish" (mean 3.3 ms) and "present" (mean 0.8 ms,
  99% 3.7 ms). Shadows (0.27 ms) and ground (0.40 ms) are small next to those.
- **The army isn't on screen during the measurement:** the report counts 3 units with 1 in view (and 1 wreck). The nuke
  stage (`cmd/game/demostage.go`) skips ahead until the missile is about to land, and the timed 25 s begin there. The
  90 enemy units die at impact, in the first ticks. So these numbers are the explosion and its cloud over an empty
  field, not an army fighting under the cloud. To time a cloud standing over a living army, the stage would need units
  that survive the blast, such as some placed farther away.

## Clip (`-demo-stage launch`)

`nuke.mp4`:

- **Format:** H.264 High profile (level 4.0), 4:2:0 (yuv420p), 8-bit, 1280x800.
- **Length:** 960 frames, 16.000 s, at 60.00 frames a second, with an even 16.7 ms gap between frames.
- **Size:** 13.1 MB, encoded at 7.5 Mbit/s with the same AVFoundation encoder as the earlier 60 fps videos.

There are three stills from it:

- `clip-1s-launch.png`: the missile climbs out of the silo on the right, trailing smoke. The red army stands on the
  far hill.
- `clip-5s-blast.png`: the smoke trail arcs over the planet. An orange fireball sits over the impact point with a
  pink glow in the sky. Scorch marks lie where the army stood, and the army is gone.
- `clip-11s-cloud.png`: a grey mushroom-shaped cloud stands over the scorched ground, slowly fading.

Nothing looks broken. My frame check counted 848 of 959 frame pairs as changed. None of the 960 frames is
byte-identical to the one before, so the other 111 are frames where very little moves, such as while the cloud fades.

I deleted the frames after encoding.
