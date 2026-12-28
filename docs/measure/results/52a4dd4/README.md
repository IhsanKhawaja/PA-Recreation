# A thousand titans on the largest planet, all in sight: measure/planet-hordes 52a4dd4 ("measure: a thousand titans on the largest planet, all in sight")

## Mac and settings

Same Mac and settings as `../8f4cb50/README.md`: Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434),
OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64; settings file S `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`,
1280x800 window.

Built in its own worktree from commit 52a4dd4 with `go build -o /tmp/orbitfall-hordes ./cmd/game`. Both commands in its
`MEASURE.md` were run as written; nothing was skipped. Both runs exited with status 0. (A first attempt from my zsh shell
did not start the game, because zsh passed the whole `$G` line as one program name; it was rerun from a `sh` script.
Nothing ran in that attempt.) Orbitfall was not open.

## Runs (High, fog off, `docs/planets/largest-dry.json`, 20 timed seconds after 6 warm-up seconds)

| run | units (mean / most) | units in view (mean / most) | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms | sim mean tick ms (99% / worst) |
|---|---|---|---|---|---|---|---|---|
| titans-front-largest-nofog-high | 1001 / 1002 | 849 / 867 | 88.7 | 11.27 | 13.67 | 70.7 | 0.0% | 2.06 (4.70 / 5.07) |
| titans-army-largest-nofog-high | 1001 / 1002 | 1000 / 1001 | 119.1 | 8.40 | 9.84 | 99.1 | 0.0% | 2.01 (4.66 / 4.97) |

With fog off, all thousand titans are alive (1,001 units on average, against about 853 with fog in round 8f4cb50) and
in view from the army camera (1,000). Against 8f4cb50: front 92.7 → 88.7 FPS, army 120.3 → 119.1 FPS. No frame over
16.7 ms; the simulation stays at about 2 ms a tick (worst 5.1 ms).
