# Formation line with 500 units: measure/formation ed957ea ("measure: a formation line held and given with 500 units selected")

## Mac and settings

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64. Settings file S:
`{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default), 1280x800 window.

Built in its own worktree from commit ed957ea with `go build -o /tmp/orbitfall-line ./cmd/game`. Every command in
its `MEASURE.md` was run as written; nothing was skipped. All four runs exited with status 0. Orbitfall was not open.

## Results (20 timed seconds each, after 6 warm-up seconds; small units, army camera)

| run | units (mean / most) | FPS | mean ms | median | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|---|---|
| High, army selected | 912 / 936 | 119.7 | 8.36 | 8.31 | 9.40 | 16.35 | 97.9 | 0.0% |
| High, army selected, line held and given | 998 / 1002 | 99.3 | 10.07 | 10.04 | 11.24 | 12.02 | 87.4 | 0.0% |
| Low, army selected | 912 / 936 | 157.2 | 6.36 | 6.20 | 8.11 | 8.66 | 121.2 | 0.0% |
| Low, army selected, line held and given | 998 / 1002 | 120.3 | 8.31 | 8.32 | 9.06 | 10.15 | 106.8 | 0.0% |

The line costs 1.7 ms a frame on High (120 → 99 FPS) and 1.95 ms on Low (157 → 120 FPS); no frame is over 16.7 ms.
The two kinds of run do not have the same number of units alive (912 vs 998 on average), so part of the
difference may come from that rather than from the line.

## Picture (`tiny-army-high-line.png`)

The formation line is drawn as a light green line with dots across the planet, with the label "MOVE in line: 998
units (left-click cancels)". The selection panel at the bottom shows 1 + 203 + 294 = 498 units, so the label's 998
may count more units than are selected (or count both armies); I have not checked which. Many red lines run from
the selected units towards the enemy army.
