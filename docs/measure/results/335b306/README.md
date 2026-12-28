# The drawing hitch when new models come into view: results for 335b306

Commit `335b3067186d044344cf159fa78ebe0fd7e891a2` ("measure: the drawing hitch when new models come into view"), from
branch `measure/uploads`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`. Window 1280x800, in
  front, with nothing heavy running.
- **before:** `/tmp/orbitfall-before`, the build of `2ab0cfb` from the `measure/hitch` round, reused as written.
- **uploads:** this commit, built as `/tmp/orbitfall-uploads`.
- **Runs:** `-mute -settings S -seed 5 -demo-match 7 -demo-players 4 -fog=false -demo-sun 40 -look high -perf 15`, run in
  the order before-1, uploads-1, before-2, uploads-2.

All four runs exited with code 0. Every run had the same army: 231 units on average, 234 at most.

## Summary

| run | FPS | worst frame | slowest 1% FPS | over 16.7 ms | worst frame from "models" | sim tick 99% / worst |
|---|---|---|---|---|---|---|
| before-1 | 148.8 | 36.33 ms | 73.2 | 0.3% | none in the top 6 | 5.79 / 30.70 ms |
| uploads-1 | 149.2 | 35.71 ms | 68.9 | 0.3% | **29.3 ms** at 6.91 s | 0.79 / 3.15 ms |
| before-2 | 149.0 | 47.99 ms | 58.8 | 0.3% | none in the top 6 | 17.22 / 27.89 ms |
| uploads-2 | 150.3 | 30.03 ms | 65.9 | 0.3% | 13.0 ms at 6.95 s | 1.76 / 17.14 ms |

How to read this:

- **The worst frames haven't gone away.** Every run, before and after, has its worst frames between 6.8 and 8.0 s, and
  0.3% of frames take over 16.7 ms in all four runs. The worst frame is 30–48 ms in every run.
- **The cause changes from run to run, in both builds.** In before-1 and before-2, the worst frames are the simulation
  (one tick of 23–31 ms) plus shadows of 15–16 ms. In uploads-1, the worst frame is models at 29.3 ms, the same burst
  seen in `measure/hitch`. In uploads-2, it's shadows (15–25 ms) and one 17 ms tick.
- **Models still cost 12–13 ms in a frame around 7–8 s in both uploads runs.** In uploads-1 one frame had models at
  29 ms. So with this commit, model work can still reach about 30 ms in a single frame.
- **Shadows are a steady part of it.** In every run, one or more frames between 7.2 and 7.9 s spend 14–25 ms on shadows.
- **The run-to-run spread is as wide as the before/after difference.** With two runs of each, I can't tell whether this
  commit makes the hitch smaller.

## Slowest frames of each run

### before-1
```
simulation: 300 ticks, mean 0.58 ms  median 0.32  99% 5.79  worst 30.70
    6.99 s    36.33 ms:  simulation 30.7
    7.74 s    20.15 ms:  shadows 16.7
    7.48 s    19.93 ms:  shadows 4.0  finish 12.7
    7.62 s    18.27 ms:  shadows 15.0
    7.29 s    18.22 ms:  shadows 13.8
    7.39 s    18.14 ms:  simulation 12.6  shadows 1.8
```

### uploads-1
```
simulation: 300 ticks, mean 0.42 ms  median 0.30  99% 0.79  worst 3.15
    6.91 s    35.71 ms:  shadows 3.7  models 29.3
    7.30 s    33.23 ms:  shadows 10.9  ground 9.0  present 10.4
    7.33 s    20.19 ms:  ground 8.3  present 8.2
    7.72 s    19.22 ms:  shadows 4.2  models 12.6
    8.00 s    18.10 ms:  shadows 4.1  models 11.7
    7.24 s    17.40 ms:  shadows 4.2  present 9.8
```

### before-2
```
simulation: 300 ticks, mean 0.66 ms  median 0.31  99% 17.22  worst 27.89
    7.12 s    47.99 ms:  simulation 27.9  shadows 16.0
    6.82 s    28.51 ms:  simulation 23.7
    7.47 s    22.88 ms:  shadows 4.1  finish 11.0  present 5.0
    7.73 s    19.45 ms:  shadows 16.1
    7.98 s    19.23 ms:  shadows 4.0  present 11.7
    7.86 s    19.12 ms:  shadows 15.8
```

### uploads-2
```
simulation: 300 ticks, mean 0.49 ms  median 0.31  99% 1.76  worst 17.14
    7.26 s    30.03 ms:  shadows 15.4  present 10.6
    7.34 s    28.90 ms:  simulation 17.1  shadows 7.8
    7.23 s    28.89 ms:  shadows 24.9
    7.79 s    19.18 ms:  shadows 4.1  models 12.4
    6.95 s    19.14 ms:  shadows 3.4  models 13.0
    7.65 s    18.47 ms:  shadows 4.4  finish 10.6
```
