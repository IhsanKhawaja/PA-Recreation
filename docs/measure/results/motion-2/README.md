# Motion, round 2: the newest main against this morning

- **Built from:** main at **`ba94412`** ("Merge pull request #254 from IhsanKhawaja/client/motion-settings"). It
  includes #255 (sim/weight) and 9756a1b ("Low runs without its shadow map where the card has none").
- **App:** **Orbitfall.app 0.1.1208**, built with `scripts/macapp.sh` and installed in `~/Applications`, replacing
  0.1.1012.
- **Compared with:** this morning's `measure-results/motion` (77f358e). A is main at `47f9653`, B is `measure/motion`
  at `b12e690`. This round is C.
- **Mac:** Apple M5 Pro MacBook running macOS 27.0.1 (26A434).
- **Settings file:** `{"graphics":{"fullscreen":false,"vsync":false,"fps_cap":0,"msaa":true}}`, window 1280x800, kept
  awake with caffeinate. The runs took place from 18:12 to 18:18 UTC on 29 Dec 2026.
- **Runs:** the same command as this morning's before/after runs:
  `-mute -settings S -seed 5 -horde <tiny|large|titans> -horde-cam <army|front|close> -look <high|low> -fog=false
  -horde-warm 8 -perf 15`. That's the three crowds with three cameras on High and Low: 18 runs. Colossi were left out
  to keep this short.

## What went wrong or differs

- **The Mac was in use:** the owner was at the Mac and typing in the Claude app while it ran, and Music was playing.
  Before the runs, `top` showed WindowServer at 30% CPU, the Claude app at 9%, Music at 9% and coreaudiod at 5%. This
  morning the Mac was idle, so these numbers may be a little low.
- **The open check:** the app opened, but its window came up behind the full-screen Claude app, so my screen grab
  didn't show it. I checked the menu with the installed app's own `-demo-menu main -screenshot` instead. The new menu
  shows Play, Multiplayer, Saved matches, Tutorial, Settings and Quit. The menu doesn't show a version number; the
  app's Info.plist says 0.1.1208.
- **Nothing failed:** all 18 runs exited with code 0.

## Results

In the table below, A, B and C are average FPS. "C slowest s" is the lowest FPS of any whole second, "C longest" is
the longest single frame in ms, and "C slowest 1%" is the slowest 1% of frames, as FPS.

| horde | camera | look | units in view | A avg | B avg | **C avg** | C slowest s | C longest | C slowest 1% | C − B | C − A |
|---|---|---|---|---|---|---|---|---|---|---|---|
| tiny | army | Low | 996 | 222.0 | 195.6 | **234.6** | 225 | 6.36 | 166.3 | **+39.0** | +12.6 |
| tiny | front | Low | 771 | 234.2 | 222.7 | **232.3** | 217 | 9.43 | 150.4 | +9.6 | −1.9 |
| tiny | close | Low | 605 | 239.8 | 238.3 | **239.7** | 236 | 8.38 | 188.1 | +1.4 | −0.1 |
| large | army | Low | 201 | 362.6 | 362.0 | **360.4** | 359 | 9.43 | 235.0 | −1.6 | −2.2 |
| large | front | Low | 171 | 353.1 | 365.8 | **337.2** | 311 | 9.97 | 193.5 | −28.6 | −15.9 |
| large | close | Low | 139 | 456.9 | 462.5 | **437.0** | 389 | 9.81 | 234.0 | −25.5 | −19.9 |
| titans | army | Low | 1000 | 162.3 | 139.5 | **166.2** | 157 | 8.68 | 123.0 | **+26.7** | +3.9 |
| titans | front | Low | 694 | 208.4 | 180.1 | **195.4** | 191 | 7.46 | 141.5 | **+15.3** | −13.0 |
| titans | close | Low | 218 | 244.0 | 239.7 | **256.8** | 251 | 11.07 | 184.3 | +17.1 | +12.8 |
| tiny | army | High | 996 | 144.1 | 149.4 | **137.9** | 125 | 17.93 | 100.3 | −11.5 | −6.2 |
| tiny | front | High | 771 | 115.7 | 119.2 | **119.7** | 112 | 11.69 | 94.0 | +0.5 | +4.0 |
| tiny | close | High | 605 | 136.7 | 144.6 | **142.1** | 129 | 18.88 | 102.9 | −2.5 | +5.4 |
| large | army | High | 201 | 140.7 | 144.0 | **143.2** | 139 | 16.63 | 102.9 | −0.8 | +2.5 |
| large | front | High | 171 | 104.6 | 111.1 | **104.9** | 93 | 12.21 | 85.1 | −6.2 | +0.3 |
| large | close | High | 139 | 106.4 | 123.0 | **108.2** | 85 | 21.30 | 72.0 | −14.8 | +1.8 |
| titans | army | High | 1000 | 116.3 | 118.5 | **119.8** | 118 | 10.46 | 106.1 | +1.3 | +3.5 |
| titans | front | High | 693 | 99.6 | 95.6 | **101.1** | 88 | 13.48 | 76.8 | +5.5 | +1.5 |
| titans | close | High | 218 | 97.3 | 86.6 | **96.6** | 71 | 15.79 | 65.1 | +10.0 | −0.7 |

## Summary

- **The Low slowdown in the biggest crowds is fixed.**

  | Low crowd | this morning (B) | now (C) | main before the motion work (A) |
  |---|---|---|---|
  | tiny army | 195.6 | 234.6 (+39) | 222.0 |
  | titans army | 139.5 | 166.2 (+27) | 162.3 |
  | titans front | 180.1 | 195.4 (+15) | 208.4 |

  Tiny army and titans army are now faster than main was before the motion work. Titans front is still 13 FPS below
  A, but 15 FPS above this morning.
- **Large units on Low got slower with the front and close cameras:** −26 to −29 FPS against this morning. They still
  run at 337–437 FPS, and no second fell under 311.
- **High is about the same as before the motion work (A):** within −6 to +5 FPS in every run. Close titans recover
  from this morning's 86.6 to 96.6. Tiny army (−11.5) and large close (−14.8) are slower than this morning's B, but
  both are close to A, and the Mac was busier this time.
- **No second fell under 60 FPS in any run.** The lowest was 71 FPS (titans, close camera, High). The longest single
  frame was 21.3 ms (large, close camera, High).
