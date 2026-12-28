# The latest main at the army sizes: results for 039aad9

Commit `039aad958e4daab283b3afd123b01c89e24a0ca7` ("measure: the latest main at the army sizes"), from branch
`measure/final-check`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, the same as in the
  horde rounds. Window 1280x800, in front, with nothing heavy running.
- **Build:** `go build -o /tmp/orbitfall-final ./cmd/game`.
- **Runs:** `/tmp/orbitfall-final -mute -settings S ...`, exactly as written in `docs/measure/MEASURE.md`.

All eleven runs exited with code 0.

## Hordes (army camera, 25 s)

| horde | look | units (in view) | FPS | mean ms | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms | sim ms/tick (mean / worst) |
|---|---|---|---|---|---|---|---|---|---|
| tiny | High | 998 (996) | 155.6 | 6.43 | 8.28 | 9.54 | 118.0 | 0.0% | 1.82 / 2.61 |
| large | High | 202 (201) | 148.0 | 6.76 | 8.32 | 8.86 | 118.2 | 0.0% | 0.40 / 0.76 |
| titans | High | 1001 (1000) | 119.9 | 8.34 | 8.97 | 16.49 | 100.6 | 0.0% | 1.97 / 5.40 |
| colossi | High | 242 (241) | 135.4 | 7.39 | 8.57 | 10.43 | 114.1 | 0.0% | 0.59 / 1.56 |
| tiny | Low | 999 (997) | 242.6 | 4.12 | 5.61 | 11.12 | 168.0 | 0.0% | 1.83 / 2.65 |
| large | Low | 202 (201) | 440.4 | 2.27 | 4.02 | 7.88 | 236.1 | 0.0% | 0.42 / 0.80 |
| titans | Low | 1001 (1000) | 180.3 | 5.55 | 6.78 | 8.03 | 143.2 | 0.0% | 1.92 / 5.32 |
| colossi | Low | 242 (241) | 357.1 | 2.80 | 4.08 | 10.65 | 211.6 | 0.0% | 0.58 / 1.50 |

Even with 1000 titans in view, the game stays above 100 FPS on High, including the slowest 1% of frames. No frame took
longer than 16.7 ms in any horde run.

Here's the same army camera in earlier rounds, as FPS on High / Low:

| horde | horde r6 (6a1f29d) | titans (d1b6c44) | planets (24923ff) | this round |
|---|---|---|---|---|
| tiny | 153 / – | – | 154 / 247 | 156 / 243 |
| large | 145 / – | – | 148 / 453 | 148 / 440 |
| titans | 120 / – | – | 120 / 181 | 120 / 180 |
| colossi | – | 135 / 355–359 | – | 135 / 357 |

Nothing has got slower since those rounds. The differences of a few FPS are within run-to-run noise.

## Matches between computer opponents (High, 20 s)

| run | units (in view) | FPS | mean ms | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms | sim ms/tick (mean / 99% / worst) |
|---|---|---|---|---|---|---|---|---|
| 2 players (`-demo-match 7.8`) | 150 (37) | 187.7 | 5.33 | 7.92 | 22.10 | 92.5 | 0.1% | 0.41 / 0.87 / 14.91 |
| 4 players (`-demo-match 7 -demo-players 4`) | 228 (34) | 154.2 | 6.48 | 11.66 | 69.49 | 53.7 | 0.4% | 0.70 / 9.40 / 63.73 |
| 4 players, 4 bodies (`-bodies 4`) | 228 (34) | 152.2 | 6.57 | 10.44 | 82.44 | 53.7 | 0.3% | 0.43 / 0.84 / 3.50 |

The longest frames in each match, from the reports' "slowest frames" lists:

- **2 players:** the worst frame (22 ms at 17.4 s) is almost all "present" (16.3 ms), the frame waiting to be shown. The
  others over 14 ms fall in the first 0.2 s, while things load onto the GPU.
- **4 players:** one 69 ms frame at 7.3 s is the simulation (63.8 ms in one tick). Its 99% tick is 9.4 ms against 0.8 ms
  in the other two runs, so this match had a few heavy ticks around 7 s, possibly the computer players planning. Two
  more frames of 20–24 ms are shadows (17.5 s) and present (18.5 s).
- **4 players, 4 bodies:** the worst frame (82 ms at 6.9 s) is "models" 48.9 ms plus present 27.9 ms, with no slow
  simulation. Its neighbours at 7.0–8.1 s are also 25–32 ms, from models and shadows. This looks like a burst of new
  models being uploaded around 7 s, perhaps the first time some unit or building comes into view. The heavy tick seen
  in the one-body four-player run didn't happen here.

These single frames show up as hitches, but at most 0.4% of frames took over 16.7 ms. Neither long frame repeated
within its run.

The two four-player runs count the same units and show the same scene: a base on snowy ground on planet 1 (the HUD says so), at tick
about 8800. The `-bodies 4` picture does show more bodies: its corner has markers for "moon 3" and "moon 4", and the
one-body picture has only "moon 2". So the extra worlds were made, but within 20 s no army had gone to them.

## Pictures

I opened each screenshot. None looks broken.

- **tiny:** two coloured armies meet across the middle of the planet. Their models are visible with health bars on top.
- **large:** looks the same as tiny, with fewer units.
- **titans:** the planet seen whole, covered in red and blue unit icons. **Every titan icon shows a "?"** (the units are
  named "Titan bot (test)", so there's probably no icon made for this test unit). This is only how the icon is drawn.
  The units and the battle are there, but players would see question marks.
- **colossi:** proper models on the whole planet, red against blue. Selected units have health bars, and wrecks lie
  where units died.
- **2-player match:** the blue commander on a sandy beach beside its buildings and bots, with a build line drawn on the
  ground.
- **4-player matches:** a base on snowy ground after a fight, with vehicles, wrecks and smoke. The message "Bulwark
  lost" is showing.
