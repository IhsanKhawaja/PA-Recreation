# First launch speed test: measure/first-quality d6fe3e9 ("measure: the first launch speed test")

## Mac

Apple M5 Pro (GPU 20 cores, 18 CPU cores, 48 GB), macOS 27.0.1 (26A434), built-in Liquid Retina XDR display
(3456 x 2234 Retina), OpenGL 4.1 Metal (raylib), go1.27.1 darwin/arm64.

## How it was run

Built in its own worktree from commit d6fe3e9 with `go build -o /tmp/orbitfall-fq ./cmd/game`. Every command in
its `MEASURE.md` was run as written, nothing skipped, with one difference: the five throwaway settings files were
made in the measuring session's scratch folder instead of `/tmp/orbitfall-fq-settings` (none existed before its
run). The player's own settings file was not touched. Nothing was clicked or pressed. Each run was stopped by its
process id half a second after the line appeared. Every output line was timestamped from launch; "after the window
opened" is measured from raylib's `DISPLAY: Device initialized successfully` line.

## Results

| run | printed line | `quality` in runN.json afterwards | line came after the window opened |
|---|---|---|---|
| 1 | `first launch: a frame takes 7.7 ms on High, starting on high` | `high` | 3.07 s |
| 2 | `first launch: a frame takes 7.5 ms on High, starting on high` | `high` | 3.04 s |
| 3 | `first launch: a frame takes 8.0 ms on High, starting on high` | `high` | 3.04 s |
| 4 | `first launch: a frame takes 7.7 ms on High, starting on high` | `high` | 3.03 s |
| 5 | `first launch: a frame takes 7.6 ms on High, starting on high` | `high` | 3.03 s |

All five runs picked High; the measured frame was 7.5–8.0 ms. The window opened 0.13–0.34 s after launch.
