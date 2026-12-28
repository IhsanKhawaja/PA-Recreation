# First launch speed test, again: measure/first-quality 50eb467 ("measure: the first launch speed test again, now timing the full picture (three runs are enough)")

## Mac

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64.

## How it was run

As for d6fe3e9 (`../d6fe3e9/README.md`): built in its own worktree from commit 50eb467 with
`go build -o /tmp/orbitfall-fq ./cmd/game`, fresh throwaway settings files in the measuring session's scratch folder
(none existed before its run), nothing clicked or pressed, each run stopped by its process id half a second after the
line appeared. The commit message says three runs are enough, but the commit's `MEASURE.md` still asks for five, so five
were run. The player's own settings file was not touched.

## Results

| run | printed line | `quality` in runN.json afterwards | line came after the window opened |
|---|---|---|---|
| 1 | `first launch: a frame takes 7.7 ms on High, starting on high` | `high` | 2.64 s |
| 2 | `first launch: a frame takes 8.2 ms on High, starting on high` | `high` | 2.58 s |
| 3 | `first launch: a frame takes 7.9 ms on High, starting on high` | `high` | 2.60 s |
| 4 | `first launch: a frame takes 7.8 ms on High, starting on high` | `high` | 2.58 s |
| 5 | `first launch: a frame takes 7.9 ms on High, starting on high` | `high` | 2.58 s |

All five runs picked High; the measured frame was 7.7–8.2 ms (d6fe3e9: 7.5–8.0 ms). The line now comes about 2.6 s
after the window opens (d6fe3e9: about 3.0 s).
