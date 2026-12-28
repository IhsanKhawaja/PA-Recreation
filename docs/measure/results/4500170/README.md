# The last commit before the Mac app: results for 4500170

Commit `4500170ac1f075887860839630905652b6871418` ("measure: the last commit at the army sizes"), from branch
`measure/final-check-2`, run on 28 Dec 2026.

- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file S:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`. Window 1280x800, in
  front, with nothing heavy running.
- **Build:** `go build -o /tmp/orbitfall-final2 ./cmd/game`.
- **Runs:** `/tmp/orbitfall-final2 -mute -settings S -seed 5 -horde <k> -horde-cam army -look high -perf 15 ... -fog=false`,
  exactly as written in `docs/measure/MEASURE.md`.

All three runs exited with code 0.

| horde (High, army, 15 s) | units in view | FPS | mean ms | 99% ms | worst ms | slowest 1% FPS | over 16.7 ms | sim ms/tick (mean / worst) | `measure/final-check` (039aad9, 25 s) |
|---|---|---|---|---|---|---|---|---|---|
| tiny | 997 | 160.1 | 6.24 | 8.18 | 8.89 | 119.7 | 0.0% | 1.75 / 2.55 | 155.6 |
| large | 201 | 153.0 | 6.54 | 8.21 | 9.19 | 119.2 | 0.0% | 0.39 / 0.77 | 148.0 |
| titans | 1001 | 120.0 | 8.33 | 8.86 | 9.87 | 108.9 | 0.0% | 1.96 / 5.52 | 119.9 |

These are the same as or slightly faster than final-check. Part of the gap may come from the shorter 15 s run, which
ends sooner in the fight. No frame took longer than 16.7 ms.

The titans run has come out at exactly 120.0 FPS, with mean and median both 8.33 ms, in this round, final-check and
the planets round. That pattern looks like the frame rate is being held at the display's 120 Hz rather than limited
by the work. If that's right, this number is a ceiling, not the real cost. The other armies run above 120, so it isn't
the settings file, which has vsync off and `fps_cap` 0.

## Pictures

I opened all three screenshots.

- **tiny and large:** two armies meet across the planet, with models, health bars, explosions and smoke. Nothing looks
  broken.
- **titans:** the whole planet covered in red and blue icons. **Every titan icon still shows a "?"**, as in
  final-check (the units are named "Titan tank/bot (test)").
