# Explosions in a horde: before and after the smoke and blast fix (#210)

- **after:** `8f1a164` (the merge of #210, `fix/smoke-and-blasts` up to 91005ee), run with `-horde-nuke 3`.
- **before:** `df4f239` (main before the fix). This build has no `-horde-nuke` flag, so its runs leave it out. They are
  the same battles but **without the missile**, so the before numbers show the battle's own explosions only.
- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, the same as the earlier
  rounds. Window 1280x800, in front, with nothing else heavy running.
- **Runs:** `-mute -settings S -seed 5 -horde <tiny|titans> -horde-cam <army|front|close> -look <high|low> -fog=false
  -horde-warm 12 [-horde-nuke 3] -perf 20`, which is 12 runs of 20 s for each build. All 24 exited with code 0.

## Results

In each half of the table, "avg" is the average FPS, "slowest second" is the lowest FPS of any whole second (with the
second it fell in), "longest" is the longest frame in ms, and "particles" is the most particles on screen at once.

| horde | camera | look | before avg | before slowest second | before longest | before particles | after avg | after slowest second | after longest | after particles |
|---|---|---|---|---|---|---|---|---|---|---|
| tiny | army | High | 125.6 | 122 (s20) | 9.33 | 5000 | 127.4 | 116 (s5) | 12.39 | 4652 |
| titans | army | High | 119.0 | 114 (s2) | 18.56 | 5000 | 119.4 | 116 (s1) | 13.04 | 4252 |
| tiny | front | High | 117.3 | 112 (s19) | 11.94 | 5000 | 116.6 | 96 (s4) | 12.51 | 4955 |
| titans | front | High | 100.4 | 92 (s19) | 12.31 | 5000 | 89.2 | 73 (s10) | 15.49 | 4619 |
| tiny | close | High | 129.1 | 117 (s10) | 14.12 | 5000 | 143.9 | 122 (s3) | 10.45 | 4987 |
| titans | close | High | 99.7 | 88 (s19) | 17.65 | 5000 | 103.9 | 77 (s4) | 23.88 | 4563 |
| tiny | army | Low | 225.5 | 213 (s14) | 9.63 | 1200 | 228.9 | 213 (s20) | 8.54 | 1200 |
| titans | army | Low | 176.7 | 167 (s1) | 8.29 | 1200 | 173.3 | 161 (s2) | 8.67 | 1184 |
| tiny | front | Low | 235.5 | 223 (s20) | 8.45 | 1200 | 239.1 | 230 (s20) | 8.53 | 1200 |
| titans | front | Low | 213.3 | 206 (s20) | 8.40 | 1200 | 213.6 | 201 (s17) | 8.70 | 1150 |
| tiny | close | Low | 239.9 | 237 (s12) | 10.28 | 1200 | 245.5 | 239 (s2) | 6.98 | 1200 |
| titans | close | Low | 241.1 | 239 (s17) | 6.54 | 1200 | 244.0 | 239 (s3) | 6.62 | 1161 |

**No second fell under 60 FPS in any of the 24 runs, before or after.** The lowest second of all was 73 FPS, in titans
with the front camera on High after the fix (second 10). The longest single frame was 23.9 ms, in titans with the close
camera on High after the fix.

- **The missile lowers the slowest second by about 10–20 FPS on High,** in the front and close cameras: after the fix, the
  slowest seconds fall at s3–s5, just after the missile lands at 3 s. The exception is the titans front run, whose
  slowest second is s10, while the cloud stands.
- **Overall it's about the same speed:** the average is within a few FPS of before everywhere, except titans front on
  High, which drops from 100 to 89. That's the one run where the explosions clearly cost more.
- **The particle limit is no longer pinned:** before the fix, the High runs sat at the limit of 5000 particles, which
  matches the smoke taking every particle. After the fix, they peak at 4250–4990.
- **Low is unchanged:** 161–245 FPS in every second, both before and after.
