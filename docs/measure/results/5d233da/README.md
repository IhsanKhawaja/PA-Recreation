# The hitch with four computer players: results for 5d233da

Commit `5d233da9dda68886900409209e3275dd0c5f1d67` ("measure: the hitch with four computer players"), from branch
`measure/hitch`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`. Window 1280x800, in
  front, with nothing heavy running.
- **before:** `2ab0cfb` ("Merge pull request #203 from IhsanKhawaja/client/marker-overlap"), built as
  `/tmp/orbitfall-before`. I put its worktree beside my other build worktrees, not at `/tmp/orbitfall-main`, and
  removed it afterwards.
- **after:** `5d233da`, built as `/tmp/orbitfall-after`.
- **Runs:** `-mute -settings S -seed 5 -demo-match <t> -demo-players 4 -fog=false -demo-sun 40 -look high -perf 30`, as in
  `docs/measure/MEASURE.md`.

All four runs exited with code 0.

## Summary

| run | units (mean / most) | FPS | worst frame | slowest 1% FPS | over 16.7 ms | sim tick mean / 99% / worst |
|---|---|---|---|---|---|---|
| t=7 before | 223 / 234 | 150.6 | 34.90 ms | 64.5 | 0.3% | 0.44 / 0.92 / **16.72** ms |
| t=7 after | 189 / 201 | 163.1 | 32.79 ms | 84.6 | 0.1% | 0.36 / 0.91 / 5.29 ms |
| t=11 before | 166 / 178 | 190.3 | 26.68 ms | 88.3 | 0.1% | 0.31 / 0.79 / 3.22 ms |
| t=11 after | 246 / 257 | 152.7 | 45.24 ms | 59.4 | 0.3% | 0.56 / 1.13 / **34.80** ms |

How to read this:

- **before, t=7:** this time the slowest tick was 16.7 ms, not the 63.7 ms seen in `measure/final-check`. So the big
  tick isn't the same in every run, even with the same seed. The long frames here are all around 7 s and come from
  drawing ("models" 29.9 ms, "ground" 18.3 ms, shadows), not from the simulation.
- **after, t=7:** the worst tick is down to 5.3 ms. But the two worst frames, both around 7 s, are still drawing
  (models 27.4 and 25.7 ms), the same models burst as before.
- **after, t=11:** this run has the worst tick of the four, 34.8 ms. The slowest frames listed are at 0.0–0.34 s
  ("rest" 41.9 ms, then "present" 31–40 ms), which looks like the start-up of the window and the loading of the match
  onto the GPU. The list doesn't say which frame the 34.8 ms tick fell in.
- **The armies differ between before and after:** after has fewer units at t=7 (189 against 223) and more at t=11 (246
  against 166). So the change affects how the game plays out, and the same `-demo-match` time isn't the same battle in
  both versions. Compare the before and after numbers with that in mind.

## Simulation line and slowest frames for each run

### t=7 before
```
simulation: 600 ticks, mean 0.44 ms  median 0.29  99% 0.92  worst 16.72 (a tick is due every 50 ms)
slowest frames:
    7.07 s    34.90 ms:  models 29.9
    7.29 s    29.24 ms:  shadows 7.8  ground 18.3
    7.84 s    25.55 ms:  shadows 4.3  shots 9.6  present 9.4
    7.25 s    25.46 ms:  shadows 15.2  models 7.6
    7.33 s    22.40 ms:  shadows 3.5  models 8.1  present 8.0
    6.75 s    21.73 ms:  shadows 2.6  models 16.5
```

### t=7 after
```
simulation: 600 ticks, mean 0.36 ms  median 0.24  99% 0.91  worst 5.29 (a tick is due every 50 ms)
slowest frames:
    7.02 s    32.79 ms:  models 27.4
    6.75 s    30.83 ms:  models 25.7
   16.74 s    22.39 ms:  ground 17.1  present 2.6
   23.67 s    19.29 ms:  shadows 1.9  present 14.4
    5.09 s    19.11 ms:  shadows 15.6
   13.80 s    16.07 ms:  ground 12.7
```

### t=11 before
```
simulation: 601 ticks, mean 0.31 ms  median 0.20  99% 0.79  worst 3.22 (a tick is due every 50 ms)
slowest frames:
   14.65 s    26.68 ms:  finish 10.2  present 14.3
    0.12 s    21.46 ms:  models 18.2
    8.71 s    19.95 ms:  models 3.1  present 13.8
    0.08 s    17.75 ms:  shadows 14.9
   17.65 s    17.54 ms:  finish 15.1
    9.14 s    16.89 ms:  models 14.1
```

### t=11 after
```
simulation: 600 ticks, mean 0.56 ms  median 0.32  99% 1.13  worst 34.80 (a tick is due every 50 ms)
slowest frames:
    0.34 s    45.24 ms:  rest 41.9
    0.05 s    42.90 ms:  present 40.1
    0.01 s    37.91 ms:  present 35.0
    0.28 s    36.00 ms:  present 31.7
   25.87 s    22.27 ms:  shadows 2.8  models 2.7  shots 14.8
   26.26 s    20.96 ms:  shadows 2.3  models 2.4  present 13.8
```
