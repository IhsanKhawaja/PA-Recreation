# Planet designer: measure/planet-designer 457b3f3 ("measure: planets of every size, in the designer and in a match")

## Mac and settings

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64. Settings file S:
`{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default), 1280x800 window.

Built in its own worktree from commit 457b3f3 with `go build -o /tmp/orbitfall-planets ./cmd/game`. Every command in its
`MEASURE.md` was run as written; nothing was skipped. The benchmark, all four matches and the designer picture exited with
status 0. The player's settings file, saved planets and the installed app were left alone (there is still no Orbitfall
folder under Application Support after the runs). Orbitfall was not open.

## Planet generation benchmark (`design-bench.txt`, 5 runs each)

| planet size | Low | High |
|---|---|---|
| 300 | 47 ms | 56 ms |
| 500 | 115 ms | 152 ms |
| 800 | 284 ms | 399 ms |

## Matches between computer opponents (`-demo-match 9`, 20 timed seconds)

| run | units (mean / most) | FPS | mean ms | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|---|
| usual planet, High | 177 / 184 | 188.8 | 5.30 | 7.70 | 22.49 | 74.8 | 0.2% |
| largest planet, High | 286 / 290 | 187.1 | 5.34 | 7.91 | 19.17 | 95.9 | 0.0% |
| usual planet, Low | 177 / 184 | 608.9 | 1.64 | 3.16 | 9.07 | 298.9 | 0.0% |
| largest planet, Low | 285 / 290 | 470.1 | 2.13 | 3.82 | 7.65 | 250.9 | 0.0% |

The largest planet (`docs/planets/largest.json`) runs as fast as the usual one on High (187 vs 189 FPS) and somewhat
slower on Low (470 vs 609 FPS), with about 60% more units in the match.

## Picture (`designer.png`)

Yes: it shows a planet beside a panel of sliders. The panel, titled "Planet designer", has a Planet dropdown ("New
planet"), Name ("Highlands"), Seed (2) with a Random button, sliders for Size (500), Water (30%), Mountains (9%) and
Metal spots (30), the green line "Everyone has land and metal here.", and Save, Back and Use it buttons. To the right is
a planet with oceans, green land, sand, snow at the top and yellow metal-spot markers.
