# Mac results for mac/halley

Mac: Apple M5 Pro, 18 cores, 48 GB, macOS 27.0.1, Go 1.27.1. Branch commit 780f890; main for job 3 at 20229a7.

## 1. All tests

All pass. `go vet` clean, `gofmt -l cmd internal` empty, 29 packages ok, no failures. Took 200 s.

```
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/appicon	0.184s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/game	38.732s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/netbench	184.905s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/ai	46.035s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client	32.039s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen	49.260s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/connect	26.814s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/flight	2.068s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/galaxy	0.874s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/geo	0.859s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/horde	2.068s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/lessons	2.280s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/meet	2.372s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netmatch	3.571s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netplay	50.199s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/nostr	2.729s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/placement	0.171s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/planetspec	7.690s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/protocol	0.166s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim	72.309s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs	0.085s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ	0.086s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx	0.147s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav	0.989s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet	4.516s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/tight	2.816s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/vision	0.404s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/war	0.136s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/warmatch	18.223s
```

## 2. Matches with belts and moons, old code (780f890)

Stopped as asked in job 5 once 80c3013 arrived. The first three finished (24 each); the second three had not started. No panic or NaN.

```
== m-rain-absurd
length (min): mean 30.6, sd 8.9, min 17.8, median 27.4, max 52.7
length buckets: <8 min 0, 8-15 0, 15-20 2, 20+ 21, unfinished 1
planet engines: 105 begun in 21 matches, 56 finished; 6 bodies sent off in 6 matches, 2 stopped, 2 hit in 2 matches, 0 drifted into another; 0 matches ended by one; 8 commanders got away
wins: p1 8, p2 15, draws 0, unfinished 1 (of 24)
p2 begins an engine on body 5 at 21.2
p1 begins an engine on body 4 at 22.9
p2 begins an engine on body 5 at 25.2
p1 begins an engine on body 4 at 26.1
p1 begins an engine on body 4 at 28.4
p2 begins an engine on body 6 at 32.6
p2 begins an engine on body 7 at 36.4
p1 begins an engine on body 4 at 23.4
p1 begins an engine on body 4 at 25.3
p2 begins an engine on body 5 at 26.1
p1 begins an engine on body 4 at 27.3
p1 begins an engine on body 4 at 24.7
p2 begins an engine on body 5 at 25.5
p1 begins an engine on body 4 at 26.9
p2 begins an engine on body 5 at 29.3
p1 begins an engine on body 4 at 29.5
p1 sends body 4 into 3 at 31.5
body 4 is stopped at 31.7
p1 begins an engine on body 4 at 31.7
p2 begins an engine on body 5 at 32.6
p1 begins an engine on body 4 at 32.7
p2 begins an engine on body 5 at 33.6
p1 begins an engine on body 7 at 36.8
p1 begins an engine on body 7 at 39.0
p2 begins an engine on body 8 at 44.1
p2 begins an engine on body 9 at 50.6
p2 begins an engine on body 5 at 21.6
p2 begins an engine on body 5 at 24.5
p2 begins an engine on body 5 at 22.3
p1 begins an engine on body 4 at 23.0
p1 begins an engine on body 4 at 25.7
p2 begins an engine on body 5 at 26.0
p1 begins an engine on body 4 at 28.3
p2 begins an engine on body 5 at 29.5
p1 sends body 4 into 3 at 30.5
p2 begins an engine on body 5 at 20.7
p1 begins an engine on body 4 at 23.5
p2 begins an engine on body 5 at 24.9
p2 begins an engine on body 5 at 27.7
p1 begins an engine on body 4 at 28.3
p1 begins an engine on body 4 at 31.2
p1 sends body 4 into 3 at 33.6
body 4 hits 3 at 35.6
p2 begins an engine on body 6 at 35.6
p1 begins an engine on body 7 at 37.6
p1 begins an engine on body 7 at 42.4
p1 begins an engine on body 7 at 44.5
p1 begins an engine on body 4 at 22.8
p2 begins an engine on body 6 at 24.6
p1 begins an engine on body 4 at 27.4
p1 begins an engine on body 4 at 30.5
p2 begins an engine on body 7 at 31.1
p1 sends body 4 into 3 at 33.0
body 4 hits 3 at 35.1
p2 begins an engine on body 7 at 36.3
p1 begins an engine on body 5 at 38.2
p1 begins an engine on body 5 at 41.2
p1 begins an engine on body 5 at 43.3
p1 begins an engine on body 4 at 22.8
p1 begins an engine on body 4 at 24.9
p2 begins an engine on body 5 at 25.6
p2 begins an engine on body 5 at 22.0
p1 begins an engine on body 4 at 22.5
p1 begins an engine on body 4 at 25.0
p1 begins an engine on body 4 at 27.4
p2 begins an engine on body 5 at 28.1
p1 begins an engine on body 6 at 32.3
p1 begins an engine on body 4 at 22.2
p2 begins an engine on body 5 at 23.4
p1 begins an engine on body 4 at 26.4
p2 begins an engine on body 5 at 26.8
p1 begins an engine on body 4 at 28.9
p2 begins an engine on body 5 at 36.5
p2 begins an engine on body 5 at 40.5
p2 begins an engine on body 5 at 43.5
p1 begins an engine on body 4 at 22.4
p1 begins an engine on body 4 at 26.1
p2 begins an engine on body 5 at 26.3
p2 begins an engine on body 5 at 23.1
p1 begins an engine on body 4 at 23.4
p1 begins an engine on body 4 at 23.0
p2 begins an engine on body 5 at 24.3
p1 begins an engine on body 4 at 25.0
p1 begins an engine on body 4 at 23.1
p1 begins an engine on body 4 at 26.3
p1 begins an engine on body 4 at 29.8
p2 begins an engine on body 6 at 35.8
p1 begins an engine on body 4 at 22.9
p2 begins an engine on body 5 at 24.0
p1 begins an engine on body 4 at 25.0
p2 begins an engine on body 4 at 23.6
p2 begins an engine on body 4 at 27.8
p1 begins an engine on body 5 at 28.1
p1 begins an engine on body 4 at 23.4
p2 begins an engine on body 5 at 21.8
p1 begins an engine on body 4 at 24.3
p2 begins an engine on body 5 at 24.9
p1 begins an engine on body 4 at 27.8
p1 begins an engine on body 4 at 30.1
p1 sends body 4 into 3 at 32.5
body 4 is stopped at 33.4
p1 begins an engine on body 4 at 33.4
p1 begins an engine on body 4 at 34.4
p2 begins an engine on body 5 at 34.5
p2 begins an engine on body 5 at 37.2
p2 begins an engine on body 5 at 40.0
p1 begins an engine on body 4 at 24.2
p2 begins an engine on body 6 at 26.1
p2 begins an engine on body 5 at 21.3
p1 begins an engine on body 4 at 22.8
p2 begins an engine on body 5 at 25.2
p1 begins an engine on body 4 at 26.2
p2 begins an engine on body 5 at 28.7
p1 begins an engine on body 4 at 29.0
p1 sends body 4 into 3 at 31.4
== m-rain-hard
length (min): mean 23.2, sd 4.5, min 11.7, median 24.5, max 29.6
length buckets: <8 min 0, 8-15 3, 15-20 1, 20+ 20, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 21, p2 3, draws 0, unfinished 0 (of 24)
p1 begins an engine on body 4 at 27.8
== m-rain-same
length (min): mean 21.4, sd 4.7, min 15.3, median 21.0, max 37.7
length buckets: <8 min 0, 8-15 0, 15-20 10, 20+ 14, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 12, p2 12, draws 0, unfinished 0 (of 24)
p2 begins an engine on body 4 at 37.6
```

## 5. Jobs 1 and 2 again, on 80c3013

### Job 1

All pass again: `go vet` clean, gofmt empty, 29 packages ok. Took 194 s.

### Job 2, first three (Stone Rain)

No unfinished match now (rain-absurd had 1 on the old code). No panic or NaN. The second three follow in the next commit.

```
== m-rain-absurd
length (min): mean 31.5, sd 9.7, min 17.8, median 27.9, max 52.7
length buckets: <8 min 0, 8-15 0, 15-20 2, 20+ 22, unfinished 0
planet engines: 105 begun in 21 matches, 56 finished; 8 bodies sent off in 6 matches, 2 stopped, 4 hit in 2 matches, 0 drifted into another; 0 matches ended by one; 10 commanders got away
wins: p1 9, p2 15, draws 0, unfinished 0 (of 24)
p2 begins an engine on body 5 at 21.2
p1 begins an engine on body 4 at 22.9
p2 begins an engine on body 5 at 25.2
p1 begins an engine on body 4 at 26.1
p1 begins an engine on body 4 at 28.4
p2 begins an engine on body 6 at 32.6
p2 begins an engine on body 7 at 36.4
p1 begins an engine on body 4 at 23.4
p1 begins an engine on body 4 at 25.3
p2 begins an engine on body 5 at 26.1
p1 begins an engine on body 4 at 27.3
p1 begins an engine on body 4 at 24.7
p2 begins an engine on body 5 at 25.5
p1 begins an engine on body 4 at 26.9
p2 begins an engine on body 5 at 29.3
p1 begins an engine on body 4 at 29.5
p1 sends body 4 into 3 at 31.5
body 4 is stopped at 31.7
p1 begins an engine on body 4 at 31.7
p2 begins an engine on body 5 at 32.6
p1 begins an engine on body 4 at 32.7
p2 begins an engine on body 5 at 33.6
p1 begins an engine on body 7 at 36.8
p1 begins an engine on body 7 at 39.0
p2 begins an engine on body 8 at 44.1
p2 begins an engine on body 9 at 50.6
p2 begins an engine on body 5 at 21.6
p2 begins an engine on body 5 at 24.5
p2 begins an engine on body 5 at 22.3
p1 begins an engine on body 4 at 23.0
p1 begins an engine on body 4 at 25.7
p2 begins an engine on body 5 at 26.0
p1 begins an engine on body 4 at 28.3
p2 begins an engine on body 5 at 29.5
p1 sends body 4 into 3 at 30.5
p2 begins an engine on body 5 at 20.7
p1 begins an engine on body 4 at 23.5
p2 begins an engine on body 5 at 24.9
p2 begins an engine on body 5 at 27.7
p1 begins an engine on body 4 at 28.3
p1 begins an engine on body 4 at 31.2
p1 sends body 4 into 3 at 33.6
body 4 hits 3 at 35.6
p2 begins an engine on body 6 at 35.6
p1 begins an engine on body 7 at 37.6
p1 begins an engine on body 7 at 42.4
p1 begins an engine on body 7 at 44.5
p1 sends body 7 into 5 at 46.7
body 7 hits 5 at 48.2
p1 begins an engine on body 4 at 22.8
p2 begins an engine on body 6 at 24.6
p1 begins an engine on body 4 at 27.4
p1 begins an engine on body 4 at 30.5
p2 begins an engine on body 7 at 31.1
p1 sends body 4 into 3 at 33.0
body 4 hits 3 at 35.1
p2 begins an engine on body 7 at 36.3
p1 begins an engine on body 5 at 38.2
p1 begins an engine on body 5 at 41.2
p1 begins an engine on body 5 at 43.3
p1 sends body 5 into 6 at 45.5
body 5 hits 6 at 47.5
p1 begins an engine on body 4 at 22.8
p1 begins an engine on body 4 at 24.9
p2 begins an engine on body 5 at 25.6
p2 begins an engine on body 5 at 22.0
p1 begins an engine on body 4 at 22.5
p1 begins an engine on body 4 at 25.0
p1 begins an engine on body 4 at 27.4
p2 begins an engine on body 5 at 28.1
p1 begins an engine on body 6 at 32.3
p1 begins an engine on body 4 at 22.2
p2 begins an engine on body 5 at 23.4
p1 begins an engine on body 4 at 26.4
p2 begins an engine on body 5 at 26.8
p1 begins an engine on body 4 at 28.9
p2 begins an engine on body 5 at 36.5
p2 begins an engine on body 5 at 40.5
p2 begins an engine on body 5 at 43.5
p1 begins an engine on body 4 at 22.4
p1 begins an engine on body 4 at 26.1
p2 begins an engine on body 5 at 26.3
p2 begins an engine on body 5 at 23.1
p1 begins an engine on body 4 at 23.4
p1 begins an engine on body 4 at 23.0
p2 begins an engine on body 5 at 24.3
p1 begins an engine on body 4 at 25.0
p1 begins an engine on body 4 at 23.1
p1 begins an engine on body 4 at 26.3
p1 begins an engine on body 4 at 29.8
p2 begins an engine on body 6 at 35.8
p1 begins an engine on body 4 at 22.9
p2 begins an engine on body 5 at 24.0
p1 begins an engine on body 4 at 25.0
p2 begins an engine on body 4 at 23.6
p2 begins an engine on body 4 at 27.8
p1 begins an engine on body 5 at 28.1
p1 begins an engine on body 4 at 23.4
p2 begins an engine on body 5 at 21.8
p1 begins an engine on body 4 at 24.3
p2 begins an engine on body 5 at 24.9
p1 begins an engine on body 4 at 27.8
p1 begins an engine on body 4 at 30.1
p1 sends body 4 into 3 at 32.5
body 4 is stopped at 33.4
p1 begins an engine on body 4 at 33.4
p1 begins an engine on body 4 at 34.4
p2 begins an engine on body 5 at 34.5
p2 begins an engine on body 5 at 37.2
p2 begins an engine on body 5 at 40.0
p1 begins an engine on body 4 at 24.2
p2 begins an engine on body 6 at 26.1
p2 begins an engine on body 5 at 21.3
p1 begins an engine on body 4 at 22.8
p2 begins an engine on body 5 at 25.2
p1 begins an engine on body 4 at 26.2
p2 begins an engine on body 5 at 28.7
p1 begins an engine on body 4 at 29.0
p1 sends body 4 into 3 at 31.4
== m-rain-hard
length (min): mean 23.2, sd 4.5, min 11.7, median 24.5, max 29.6
length buckets: <8 min 0, 8-15 3, 15-20 1, 20+ 20, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 21, p2 3, draws 0, unfinished 0 (of 24)
p1 begins an engine on body 4 at 27.8
== m-rain-same
length (min): mean 21.4, sd 4.7, min 15.3, median 21.0, max 37.7
length buckets: <8 min 0, 8-15 0, 15-20 10, 20+ 14, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 12, p2 12, draws 0, unfinished 0 (of 24)
p2 begins an engine on body 4 at 37.6
```

### Job 2, second three (80c3013)

None unfinished, no panic or NaN. Few engines: 8 begun in all 56 matches, none finished.

```
== m-two-apart
length (min): mean 21.6, sd 4.9, min 11.9, median 21.6, max 37.6
length buckets: <8 min 0, 8-15 3, 15-20 2, 20+ 19, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 13, p2 11, draws 0, unfinished 0 (of 24)
p1 begins an engine on body 3 at 37.5
== m-four-apart
length (min): mean 32.7, sd 5.2, min 23.5, median 31.6, max 43.2
length buckets: <8 min 0, 8-15 0, 15-20 0, 20+ 16, unfinished 0
planet engines: 6 begun in 2 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 1, p2 2, p3 6, p4 7, draws 0, unfinished 0 (of 16)
p4 begins an engine on body 2 at 30.0
p1 begins an engine on body 5 at 31.6
p4 begins an engine on body 5 at 34.5
p4 begins an engine on body 2 at 39.9
p4 begins an engine on body 5 at 40.9
p3 begins an engine on body 2 at 27.4
== m-three-apart
length (min): mean 26.0, sd 2.9, min 19.5, median 26.9, max 30.6
length buckets: <8 min 0, 8-15 0, 15-20 1, 20+ 15, unfinished 0
planet engines: 1 begun in 1 matches, 0 finished; 0 bodies sent off in 0 matches, 0 stopped, 0 hit in 0 matches, 0 drifted into another; 0 matches ended by one; 0 commanders got away
wins: p1 3, p2 8, p3 5, draws 0, unfinished 0 (of 16)
p2 begins an engine on body 3 at 25.4
```

## 3. The usual 40 matches, main (20229a7) against 80c3013

**same**: identical output. Took 29 s.

## 6. Job 1 on 5a5c485 (the code of c816ae0)

All pass: `go vet` clean, gofmt empty, 29 packages ok. Took 187 s.

## 4. Speed: a note first

`/tmp/perf.json` as written in job 4 (`{"vsync":false,"fps_cap":0}`) leaves vsync on, because the game reads those two under `"graphics"` (internal/client/settings.go). Every run came out at 55 FPS. It is running again with `{"graphics":{"vsync":false,"fps_cap":0}}`; the numbers follow in the next commit.

## 4. Speed (5a5c485, nothing else running, vsync really off)

`-settings` with `{"graphics":{"vsync":false,"fps_cap":0}}`, 1280x800, 20 s each (the smash 40 s). 322 s in all.

| run | FPS | slowest frame ms | slowest second FPS |
|---|---|---|---|
| tiny-none low | 350.9 | 8.48 | 300 (second 20) |
| tiny-belt low | 330.1 | 7.52 | 279 (second 20) |
| tiny-main low | 350.0 | 7.34 | 305 (second 20) |
| titans-none low | 255.1 | 9.18 | 239 (second 13) |
| titans-belt low | 251.7 | 8.48 | 238 (second 18) |
| smash low | 612.9 | 11.01 | 514 (second 24) |
| tiny-none high | 117.6 | 15.47 | 106 (second 20) |
| tiny-belt high | 113.4 | 13.51 | 104 (second 19) |
| tiny-main high | 114.8 | 15.41 | 106 (second 18) |
| titans-none high | 108.9 | 17.09 | 99 (second 20) |
| titans-belt high | 109.2 | 14.75 | 98 (second 19) |
| smash high | 159.5 | 12.80 | 152 (second 23) |

"tiny-main" is main (20229a7). The belt costs about 6% with tiny on Low and little elsewhere; this branch and main are level. The smash (whole flight and crash): slowest second 514 FPS on Low and 152 on High, no frame over 13 ms on High.

Smash on High, FPS / worst ms / shots for each of the 40 seconds:

```
    176/11/0 171/11/0 166/11/0 166/11/0 164/10/0 163/11/0 161/10/0 157/11/0 156/12/0 158/12/0 161/12/0 161/12/0 160/11/0 158/12/0 158/12/0 157/12/0 155/12/0 153/12/0 155/13/0 156/12/0 154/12/0 153/12/0 152/12/0 152/12/0 154/11/0 157/11/0 158/13/0 159/12/0 158/12/0 159/12/0 156/12/0 154/12/0 154/11/0 155/12/0 160/12/0 161/12/0 163/11/0 163/12/0 162/11/0 163/11/0
```
