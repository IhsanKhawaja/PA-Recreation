# Night check: measure/night-check 5bbd145 ("measure: frame rates after the night's client work, and the app icon")

## Mac and settings

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64. Settings file S:
`{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default), 1280x800 window.

Built in its own worktree from commit 5bbd145 with `go build -o /tmp/orbitfall-night ./cmd/game`. The player's
settings file and the installed app were left alone (the installed app still reports commit 3235a17 afterwards).
Orbitfall was not open.

## Frame rates (20 timed seconds each)

All eight runs exited with status 0.

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|
| tiny-front-high-selected | 942 | 109.4 | 9.14 | 11.10 | 75.3 | 0.2% |
| tiny-army-high | 985 | 159.4 | 6.27 | 8.16 | 120.4 | 0.0% |
| large-front-high | 201 | 129.8 | 7.71 | 11.07 | 88.8 | 0.0% |
| titans-front-high | 1002 | 116.3 | 8.60 | 11.60 | 79.6 | 0.0% |
| tiny-front-low-selected | 942 | 145.3 | 6.88 | 8.55 | 114.6 | 0.0% |
| tiny-army-low | 985 | 256.7 | 3.90 | 5.12 | 182.7 | 0.0% |
| large-front-low | 201 | 481.1 | 2.08 | 3.99 | 237.1 | 0.0% |
| titans-front-low | 1002 | 238.8 | 4.19 | 5.08 | 172.8 | 0.0% |

## The app icon

- `scripts/macapp.sh --no-install` finished (exit 0): "building dist/Orbitfall.app (0.1.849, 5bbd145)", signed ad hoc,
  nothing installed.
- `iconutil -c iconset` (exit 0; written to the measuring session's scratch folder instead of `/tmp`) wrote ten files:
  `icon_16x16.png`, `icon_16x16@2x.png`, `icon_32x32.png`, `icon_32x32@2x.png`, `icon_128x128.png`,
  `icon_128x128@2x.png`, `icon_256x256.png`, `icon_256x256@2x.png`, `icon_512x512.png`, `icon_512x512@2x.png`.
- The 16 and 32 pixel icons (`icon-16.png`, `icon-32.png`) show a planet on a dark blue rounded tile, not garbled. At 16
  pixels the planet is a blue-green blob with a lighter spot; at 32 pixels the ring around it and the moon can be made out.
  The 256 pixel icon (`icon-256.png`) is a green and blue planet with clouds, a glowing ring and a small grey moon on a
  dark starry rounded square.
- `qlmanage -t -s 256 -o ... dist/Orbitfall.app` did not finish: it printed nothing and wrote no file in over ten
  minutes, so I stopped it. The 256 pixel picture here is `icon_256x256.png` from the iconset instead.
- `dist` was deleted afterwards.
