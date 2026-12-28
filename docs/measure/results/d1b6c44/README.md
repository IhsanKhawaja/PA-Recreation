# The real titans: measure/titans d1b6c44 ("measure: 240 real titans in one battle, frame rates and a clip")

## Mac and settings

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64. Settings file S:
`{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}` (other values default), 1280x800 window.

Built in its own worktree from commit d1b6c44 with `go build -o /tmp/orbitfall-titans ./cmd/game`. Every command in its
`MEASURE.md` was run as written; nothing was skipped. All eight runs and the recording exited with status 0. The player's
settings file and the installed app were left alone. Orbitfall was not open.

## Frame rates (25 timed seconds each, fog off)

| run | units | FPS | mean ms | 99% ms | slowest 1% FPS | over 16.7 ms |
|---|---|---|---|---|---|---|
| colossi-army-high | 242 | 135.1 | 7.40 | 8.55 | 114.7 | 0.0% |
| colossi-front-high | 242 | 147.2 | 6.79 | 8.35 | 117.0 | 0.0% |
| colossi-close-high | 242 | 147.1 | 6.80 | 8.40 | 116.4 | 0.0% |
| titans-front-high | 1002 | 113.5 | 8.81 | 11.25 | 87.4 | 0.0% |
| colossi-army-low | 242 | 358.5 | 2.79 | 4.10 | 224.9 | 0.0% |
| colossi-front-low | 242 | 354.5 | 2.82 | 4.52 | 192.3 | 0.0% |
| colossi-close-low | 242 | 355.3 | 2.81 | 4.21 | 223.4 | 0.0% |
| titans-front-low | 1002 | 238.9 | 4.19 | 5.04 | 172.7 | 0.0% |

240 real titans (242 units with the commanders) run at 135–147 FPS on High and 355–359 FPS on Low, no frame over
16.7 ms; the 1,000 smaller stand-ins run at 114 / 239 FPS (High / Low), as in the horde rounds.

## Pictures

`colossi-front-*.png` and `colossi-close-*.png` look almost the same as `colossi-army-*.png`: the whole planet from far
away, covered in red and blue titans with their icons. The front and close cameras do not seem to move in for this
battle (in the horde rounds, front and close were much nearer the units). The numbers above for front and close
therefore probably measure nearly the same view as army. The pictures otherwise look normal.

## The clip: `colossi-battle.mp4`

`-horde colossi -horde-cam film -fog=false -clean -look high -look-scale 2 -record D -frames 1200`, with `D` in the
measuring session's scratch folder. The 1,200 PNG frames were joined with a small Swift program using macOS's built-in
AVFoundation (nothing installed), as for the earlier 60 fps videos: H.264 High profile, 4:2:0 at 8 bits (yuv420p),
1280x800, 7.5 Mbit/s, 20.000 s, 60.00 fps measured, every frame 1/60 s apart, every consecutive pair differs, 18.8 MB.
The middle frame shows giant red titans striding over the lava-cracked ground from a low camera.
