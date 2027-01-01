# Mac results for mac/drone-burner

Mac: Apple M5 Pro, 18 cores, 48 GB, macOS 27.0.1, Go 1.27.1. Jobs 1 to 3 ran on b5d3bf2; d2d629f (fallout look, client only) came in after job 1 and is what job 4 will run.

## 1. All tests

All pass. `go vet` clean, `gofmt -l cmd internal` empty, 29 packages ok. The race run of Burner, Fallout and Detonate passes too. Took 203 s.

```
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/appicon	0.123s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/game	38.582s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/netbench	187.253s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/ai	46.331s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client	32.891s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen	48.613s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/connect	27.332s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/flight	2.008s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/galaxy	0.841s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/geo	0.901s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/horde	2.237s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/lessons	2.080s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/meet	2.463s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netmatch	3.592s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netplay	52.502s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/nostr	2.759s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/placement	0.157s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/planetspec	26.496s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/protocol	0.176s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim	71.865s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs	0.091s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ	0.085s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx	0.135s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav	1.029s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet	4.380s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/tight	2.336s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/vision	0.381s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/war	0.137s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/warmatch	18.151s
-- race:
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim	2.261s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/ai	2.295s
```

## A. The walks at 720 and 3,000 health (22b0890)

Both ran side by side in 119 s.

### 720 health

```
    burnertrial_test.go:47: light   guard, alone              bot_burner radar false: there  0 of 20, went off 180 from the middle on average after 24 s, the blast took  8125 metal of a base of 22250 and the ten seconds after it   240 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              bot_burner radar true : there  0 of 20, went off 180 from the middle on average after 24 s, the blast took  8092 metal of a base of 22450 and the ten seconds after it   258 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              tank_nuke  radar false: there 18 of 20, went off  76 from the middle on average after 41 s, the blast took 20678 metal of a base of 22250 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              tank_nuke  radar true : there 18 of 20, went off  76 from the middle on average after 41 s, the blast took 20868 metal of a base of 22450 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     bot_burner radar false: there  3 of 20, went off 115 from the middle on average after 30 s, the blast took 14722 metal of a base of 22250 and the ten seconds after it   240 more (and 2385 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     bot_burner radar true : there  3 of 20, went off 115 from the middle on average after 30 s, the blast took 15040 metal of a base of 22450 and the ten seconds after it   518 more (and 2378 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     tank_nuke  radar false: there 18 of 20, went off  76 from the middle on average after 40 s, the blast took 14812 metal of a base of 22250 and the ten seconds after it     0 more (and 2008 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     tank_nuke  radar true : there 18 of 20, went off  76 from the middle on average after 40 s, the blast took 14505 metal of a base of 22450 and the ten seconds after it     0 more (and 1838 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side bot_burner radar false: there  6 of 20, went off 113 from the middle on average after 30 s, the blast took 11252 metal of a base of 22250 and the ten seconds after it   892 more (and 1992 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side bot_burner radar true : there  7 of 20, went off 113 from the middle on average after 30 s, the blast took 11535 metal of a base of 22450 and the ten seconds after it   622 more (and 1672 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side tank_nuke  radar false: there 18 of 20, went off  67 from the middle on average after 43 s, the blast took 12012 metal of a base of 22250 and the ten seconds after it     0 more (and 1525 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side tank_nuke  radar true : there 18 of 20, went off  73 from the middle on average after 42 s, the blast took 12912 metal of a base of 22450 and the ten seconds after it     0 more (and 1388 of its own side's)
    burnertrial_test.go:47: typical guard, alone              bot_burner radar false: there  0 of 20, went off 220 from the middle on average after 17 s, the blast took  2018 metal of a base of 27450 and the ten seconds after it  1488 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              bot_burner radar true : there  0 of 20, went off 220 from the middle on average after 17 s, the blast took  2010 metal of a base of 27650 and the ten seconds after it  1008 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              tank_nuke  radar false: there  0 of 20, went off 124 from the middle on average after 32 s, the blast took 16338 metal of a base of 27450 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              tank_nuke  radar true : there  0 of 20, went off 124 from the middle on average after 32 s, the blast took 16325 metal of a base of 27650 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     bot_burner radar false: there  0 of 20, went off 201 from the middle on average after 19 s, the blast took  4698 metal of a base of 27450 and the ten seconds after it   498 more (and  485 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     bot_burner radar true : there  0 of 20, went off 200 from the middle on average after 19 s, the blast took  4768 metal of a base of 27650 and the ten seconds after it   750 more (and  355 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     tank_nuke  radar false: there  8 of 20, went off  86 from the middle on average after 36 s, the blast took 21190 metal of a base of 27450 and the ten seconds after it    18 more (and   55 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     tank_nuke  radar true : there  9 of 20, went off  93 from the middle on average after 35 s, the blast took 20340 metal of a base of 27650 and the ten seconds after it    18 more (and   75 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side bot_burner radar false: there  0 of 20, went off 211 from the middle on average after 18 s, the blast took  3908 metal of a base of 27450 and the ten seconds after it  2608 more (and  792 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side bot_burner radar true : there  0 of 20, went off 211 from the middle on average after 18 s, the blast took  3562 metal of a base of 27650 and the ten seconds after it  2812 more (and  870 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side tank_nuke  radar false: there  1 of 20, went off  98 from the middle on average after 35 s, the blast took 17155 metal of a base of 27450 and the ten seconds after it     0 more (and  105 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side tank_nuke  radar true : there  1 of 20, went off  97 from the middle on average after 35 s, the blast took 17260 metal of a base of 27650 and the ten seconds after it     0 more (and   90 of its own side's)
    burnertrial_test.go:47: army    guard, alone              bot_burner radar false: there  0 of 20, went off 151 from the middle on average after 27 s, the blast took  5850 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              bot_burner radar true : there  0 of 20, went off 151 from the middle on average after 27 s, the blast took  5850 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              tank_nuke  radar false: there  0 of 20, went off 117 from the middle on average after 36 s, the blast took  9200 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              tank_nuke  radar true : there  0 of 20, went off 117 from the middle on average after 36 s, the blast took  9200 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     bot_burner radar false: there  0 of 20, went off 171 from the middle on average after 25 s, the blast took  5000 metal of a base of 10000 and the ten seconds after it     0 more (and  315 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     bot_burner radar true : there  0 of 20, went off 171 from the middle on average after 25 s, the blast took  5000 metal of a base of 10000 and the ten seconds after it     0 more (and  315 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     tank_nuke  radar false: there  0 of 20, went off 148 from the middle on average after 32 s, the blast took  5500 metal of a base of 10000 and the ten seconds after it     0 more (and   20 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     tank_nuke  radar true : there  0 of 20, went off 148 from the middle on average after 32 s, the blast took  5500 metal of a base of 10000 and the ten seconds after it     0 more (and   20 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side bot_burner radar false: there  0 of 20, went off 138 from the middle on average after 28 s, the blast took  4500 metal of a base of 10000 and the ten seconds after it     0 more (and  175 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side bot_burner radar true : there  0 of 20, went off 138 from the middle on average after 28 s, the blast took  4500 metal of a base of 10000 and the ten seconds after it     0 more (and  175 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side tank_nuke  radar false: there  3 of 20, went off 100 from the middle on average after 37 s, the blast took  6175 metal of a base of 10000 and the ten seconds after it     0 more (and  145 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side tank_nuke  radar true : there  3 of 20, went off 100 from the middle on average after 37 s, the blast took  6175 metal of a base of 10000 and the ten seconds after it     0 more (and  145 of its own side's)
```

### 3,000 health

```
    burnertrial_test.go:47: light   guard, alone              bot_burner radar false: there  1 of 20, went off 111 from the middle on average after 30 s, the blast took 17778 metal of a base of 22250 and the ten seconds after it   142 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              bot_burner radar true : there  2 of 20, went off 111 from the middle on average after 30 s, the blast took 17848 metal of a base of 22450 and the ten seconds after it   125 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              tank_nuke  radar false: there 18 of 20, went off  76 from the middle on average after 41 s, the blast took 20678 metal of a base of 22250 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, alone              tank_nuke  radar true : there 18 of 20, went off  76 from the middle on average after 41 s, the blast took 20868 metal of a base of 22450 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     bot_burner radar false: there 15 of 20, went off  83 from the middle on average after 33 s, the blast took 17525 metal of a base of 22250 and the ten seconds after it   140 more (and 2340 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     bot_burner radar true : there 14 of 20, went off  83 from the middle on average after 33 s, the blast took 17862 metal of a base of 22450 and the ten seconds after it   140 more (and 2350 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     tank_nuke  radar false: there 18 of 20, went off  76 from the middle on average after 40 s, the blast took 14812 metal of a base of 22250 and the ten seconds after it     0 more (and 2008 of its own side's)
    burnertrial_test.go:47: light   guard, behind an army     tank_nuke  radar true : there 18 of 20, went off  76 from the middle on average after 40 s, the blast took 14505 metal of a base of 22450 and the ten seconds after it     0 more (and 1838 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side bot_burner radar false: there 17 of 20, went off  79 from the middle on average after 34 s, the blast took 13070 metal of a base of 22250 and the ten seconds after it    18 more (and 2292 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side bot_burner radar true : there 18 of 20, went off  79 from the middle on average after 34 s, the blast took 13405 metal of a base of 22450 and the ten seconds after it    25 more (and 1985 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side tank_nuke  radar false: there 18 of 20, went off  67 from the middle on average after 43 s, the blast took 12012 metal of a base of 22250 and the ten seconds after it     0 more (and 1525 of its own side's)
    burnertrial_test.go:47: light   guard, army from the side tank_nuke  radar true : there 18 of 20, went off  73 from the middle on average after 42 s, the blast took 12912 metal of a base of 22450 and the ten seconds after it     0 more (and 1388 of its own side's)
    burnertrial_test.go:47: typical guard, alone              bot_burner radar false: there  0 of 20, went off 191 from the middle on average after 20 s, the blast took  8035 metal of a base of 27450 and the ten seconds after it    30 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              bot_burner radar true : there  0 of 20, went off 191 from the middle on average after 20 s, the blast took  7808 metal of a base of 27650 and the ten seconds after it   270 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              tank_nuke  radar false: there  0 of 20, went off 124 from the middle on average after 32 s, the blast took 16338 metal of a base of 27450 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, alone              tank_nuke  radar true : there  0 of 20, went off 124 from the middle on average after 32 s, the blast took 16325 metal of a base of 27650 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     bot_burner radar false: there  0 of 20, went off 170 from the middle on average after 21 s, the blast took  9930 metal of a base of 27450 and the ten seconds after it    30 more (and  425 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     bot_burner radar true : there  0 of 20, went off 171 from the middle on average after 21 s, the blast took  9268 metal of a base of 27650 and the ten seconds after it   210 more (and  348 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     tank_nuke  radar false: there  8 of 20, went off  86 from the middle on average after 36 s, the blast took 21190 metal of a base of 27450 and the ten seconds after it    18 more (and   55 of its own side's)
    burnertrial_test.go:47: typical guard, behind an army     tank_nuke  radar true : there  9 of 20, went off  93 from the middle on average after 35 s, the blast took 20340 metal of a base of 27650 and the ten seconds after it    18 more (and   75 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side bot_burner radar false: there  0 of 20, went off 184 from the middle on average after 20 s, the blast took  8078 metal of a base of 27450 and the ten seconds after it  1010 more (and  615 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side bot_burner radar true : there  0 of 20, went off 183 from the middle on average after 20 s, the blast took  8038 metal of a base of 27650 and the ten seconds after it   750 more (and  502 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side tank_nuke  radar false: there  1 of 20, went off  98 from the middle on average after 35 s, the blast took 17155 metal of a base of 27450 and the ten seconds after it     0 more (and  105 of its own side's)
    burnertrial_test.go:47: typical guard, army from the side tank_nuke  radar true : there  1 of 20, went off  97 from the middle on average after 35 s, the blast took 17260 metal of a base of 27650 and the ten seconds after it     0 more (and   90 of its own side's)
    burnertrial_test.go:47: army    guard, alone              bot_burner radar false: there  0 of 20, went off 139 from the middle on average after 28 s, the blast took  6825 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              bot_burner radar true : there  0 of 20, went off 139 from the middle on average after 28 s, the blast took  6825 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              tank_nuke  radar false: there  0 of 20, went off 117 from the middle on average after 36 s, the blast took  9200 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, alone              tank_nuke  radar true : there  0 of 20, went off 117 from the middle on average after 36 s, the blast took  9200 metal of a base of 10000 and the ten seconds after it     0 more (and    0 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     bot_burner radar false: there  0 of 20, went off 158 from the middle on average after 26 s, the blast took  5300 metal of a base of 10000 and the ten seconds after it     0 more (and  250 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     bot_burner radar true : there  0 of 20, went off 158 from the middle on average after 26 s, the blast took  5300 metal of a base of 10000 and the ten seconds after it     0 more (and  250 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     tank_nuke  radar false: there  0 of 20, went off 148 from the middle on average after 32 s, the blast took  5500 metal of a base of 10000 and the ten seconds after it     0 more (and   20 of its own side's)
    burnertrial_test.go:47: army    guard, behind an army     tank_nuke  radar true : there  0 of 20, went off 148 from the middle on average after 32 s, the blast took  5500 metal of a base of 10000 and the ten seconds after it     0 more (and   20 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side bot_burner radar false: there  0 of 20, went off 125 from the middle on average after 29 s, the blast took  5675 metal of a base of 10000 and the ten seconds after it     0 more (and  178 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side bot_burner radar true : there  0 of 20, went off 125 from the middle on average after 29 s, the blast took  5675 metal of a base of 10000 and the ten seconds after it     0 more (and  178 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side tank_nuke  radar false: there  3 of 20, went off 100 from the middle on average after 37 s, the blast took  6175 metal of a base of 10000 and the ten seconds after it     0 more (and  145 of its own side's)
    burnertrial_test.go:47: army    guard, army from the side tank_nuke  radar true : there  3 of 20, went off 100 from the middle on average after 37 s, the blast took  6175 metal of a base of 10000 and the ten seconds after it     0 more (and  145 of its own side's)
```

## B. All tests (22b0890)

All pass: `go vet` clean, gofmt empty, 29 packages ok, and the race run of Burner, Fallout and Detonate passes. Took 209 s beside A and C.

```
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/appicon	0.223s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/game	86.782s
ok  	github.com/IhsanKhawaja/PA-Recreation/cmd/netbench	187.581s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/ai	111.201s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client	67.709s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen	133.782s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/connect	32.311s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/flight	6.777s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/galaxy	1.264s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/geo	1.566s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/horde	5.085s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/lessons	6.128s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/meet	2.423s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netmatch	3.910s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/netplay	53.794s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/nostr	2.722s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/placement	0.164s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/planetspec	16.694s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/protocol	0.188s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim	140.543s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs	0.101s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/econ	0.105s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx	0.147s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/nav	3.113s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim/planet	10.887s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/tight	8.104s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/vision	1.150s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/war	0.164s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/warmatch	56.572s
-- race:
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/sim	2.431s
ok  	github.com/IhsanKhawaja/PA-Recreation/internal/ai	2.456s
```

## C. 40 matches, old (sim/planet-smashing) against new (22b0890)

None unfinished, no panic or NaN. Wins the same (p1 17, p2 23); 4 of the 40 differ a little, seed 38 the most (32554 against 35303 ticks). The new side built one bot_burner in all 40.

```
length (min): mean 17.9, sd 4.5, min 10.0, median 18.0, max 27.5
length (min): mean 18.0, sd 4.6, min 10.0, median 18.0, max 29.4
length buckets: <8 min 0, 8-15 12, 15-20 14, 20+ 14, unfinished 0
wins: p1 17, p2 23, draws 0, unfinished 0 (of 40)
-- diff:
22c22
<    21      p1  21062 |        3    24%   76  234  315   822 |        3    24%   48   85  304   892 | 
---
>    21      p1  21088 |        3    24%   76  234  319   822 |        3    24%   48   85  304   892 | 
26c26
<    25      p2  25991 |        6    18%   62  124  367   882 |        3    18%   69  270  367   976 | 
---
>    25      p2  25989 |        6    18%   62  124  367   882 |        3    18%   69  270  368   976 | 
30c30
<    29      p2  22165 |        3    26%   83  113  397   802 |        3    25%   83  229  311   852 | 
---
>    29      p2  22157 |        3    26%   83  113  397   802 |        3    25%   83  229  307   852 | 
39c39
<    38      p2  32554 |        5    25%   83  162  649   862 |        6    25%   76  203  548   832 | 
---
>    38      p2  35303 |        5    25%   83  174  701   862 |        6    25%   76  271  625   832 | 
43c43
< length (min): mean 17.9, sd 4.5, min 10.0, median 18.0, max 27.5
---
> length (min): mean 18.0, sd 4.6, min 10.0, median 18.0, max 29.4
48,55c48,55
< throttled ticks (energy eff < 1 / metal eff < 1): p1 2.4% / 46.0%, p2 2.1% / 43.8%
< metal lost to full storage: p1 0.2% of 83/s, p2 0.3% of 89/s
< kills (all games): p1 11567, p2 11731 (lost: p1 12666, p2 12390; losses without a killer are units destroyed by elimination)
< attacks on a base: 4.4 per game; units at once: mean 17.1, median 13.0, p90 38.0, max 65
< attack metal: mean 2741.2, median 2100.0, p90 5800.0, max 9740
< land units lost: 432.2 per game, with friends beside them: mean 16.4, median 13.0, p90 34.0, max 83; 7% had fewer than 3
< even until (min): mean 12.9, median 13.0, p90 20.2, max 27; mean 70% of the game
< combat units alive at once, all players: mean 135.5, median 128.0, p90 180.0, max 236
---
> throttled ticks (energy eff < 1 / metal eff < 1): p1 2.4% / 46.2%, p2 2.1% / 43.9%
> metal lost to full storage: p1 0.2% of 83/s, p2 0.3% of 90/s
> kills (all games): p1 11601, p2 11795 (lost: p1 12722, p2 12464; losses without a killer are units destroyed by elimination)
> attacks on a base: 4.5 per game; units at once: mean 17.2, median 14.0, p90 38.0, max 65
> attack metal: mean 2769.8, median 2130.0, p90 5800.0, max 9740
> land units lost: 434.3 per game, with friends beside them: mean 16.5, median 13.0, p90 34.0, max 83; 7% had fewer than 3
> even until (min): mean 13.0, median 13.0, p90 20.2, max 28; mean 70% of the game
> combat units alive at once, all players: mean 135.4, median 128.0, p90 180.0, max 236
58,59c58,59
< built (all games): metal_extractor 1624, energy_plant 979, metal_storage 5, energy_storage 1, laser_tower 234, aa_turret 268, radar 109, artillery_turret 25, teleporter 63, bot_factory 148, vehicle_factory 176, air_factory 111, naval_factory 49, metal_extractor_adv 6, energy_plant_adv 1, laser_tower_adv 1, bot_factory_adv 11, vehicle_factory_adv 5, air_factory_adv 1, naval_factory_adv 15, fab_bot 462, assault_bot 1735, artillery_bot 6415, fab_vehicle 181, aa_vehicle 726, light_tank 3145, fab_bot_adv 12, sniper_bot 14, fab_vehicle_adv 3, tank_adv 4, flame_tank 4, fab_air 71, fighter 329, bomber 2666, fab_air_adv 1, fab_ship 46, frigate 568, destroyer 375, battleship 12, bot_tesla 1363, bot_aa 1029, attack_vehicle 2613, tank_armor 1524, air_scout 311, anti_orbital_turret 75, orbital_launcher 78, orbital_fighter 379, orbital_laser 196, orbital_lander 102, fab_bot_combat 975, tank_hover 1285, bot_nanoswarm 23, attack_sub 130, nuclear_sub 14, torpedo_launcher 19, drone_carrier 2, bot_missile 9
< per game: 24.5 energy plants, 40.6 extractors, 12.9 factories (both players)
---
> built (all games): metal_extractor 1629, energy_plant 976, metal_storage 5, energy_storage 2, laser_tower 234, aa_turret 269, radar 107, artillery_turret 25, teleporter 63, bot_factory 151, vehicle_factory 178, air_factory 113, naval_factory 49, metal_extractor_adv 8, energy_plant_adv 2, laser_tower_adv 1, bot_factory_adv 11, vehicle_factory_adv 5, air_factory_adv 1, naval_factory_adv 15, fab_bot 462, assault_bot 1734, artillery_bot 6432, fab_vehicle 184, aa_vehicle 731, light_tank 3156, fab_bot_adv 12, assault_bot_adv 2, sniper_bot 8, fab_vehicle_adv 3, tank_adv 3, mortar_tank 2, flame_tank 4, fab_air 71, fighter 329, bomber 2697, fab_air_adv 1, fab_ship 46, frigate 568, destroyer 375, battleship 12, bot_tesla 1374, bot_aa 1037, attack_vehicle 2642, tank_armor 1534, air_scout 313, anti_orbital_turret 75, orbital_launcher 78, orbital_fighter 378, orbital_laser 196, orbital_lander 102, fab_bot_combat 986, bot_burner 1, tank_hover 1286, bot_nanoswarm 15, attack_sub 130, nuclear_sub 14, torpedo_launcher 19, drone_carrier 2, bot_missile 11
> per game: 24.4 energy plants, 40.7 extractors, 13.1 factories (both players)
```

## D. Speed with the white sun (8e8546a, nothing else running)

`-settings` with `{"graphics":{"vsync":false,"fps_cap":0}}`: the file as written in job 4 (`{"vsync":false,"fps_cap":0}`) leaves vsync on, because the game reads those two under `"graphics"`, so every run would be capped (on mac/halley they all sat at 55 FPS). 1280x800, camera front, 20 s each, 500 s in all.

| run (kind, look, burners) | FPS | slowest frame ms | slowest second FPS |
|---|---|---|---|
| tiny low 0 | 302.0 | 8.13 | 267 |
| tiny low 1 | 348.3 | 7.38 | 320 |
| tiny low 4 | 370.6 | 10.08 | 284 |
| large low 0 | 417.9 | 8.98 | 330 |
| large low 1 | 430.6 | 6.79 | 361 |
| large low 4 | 395.2 | 7.95 | 271 |
| titans low 0 | 232.5 | 10.55 | 217 |
| titans low 1 | 229.9 | 9.69 | 222 |
| titans low 4 | 220.3 | 10.51 | 204 |
| tiny high 0 | 95.4 | 17.33 | 80 |
| tiny high 1 | 95.1 | 18.32 | 64 |
| tiny high 4 | 94.9 | 28.61 | 58 |
| large high 0 | 93.7 | 18.96 | 67 |
| large high 1 | 95.1 | 18.56 | 66 |
| large high 4 | 92.4 | 24.69 | 60 |
| titans high 0 | 80.8 | 20.13 | 64 |
| titans high 1 | 76.4 | 20.61 | 60 |
| titans high 4 | 80.3 | 21.28 | 61 |
| tiny high 4, -perf-skip fallout | 117.9 | 22.35 | 61 |
| large high 4, -perf-skip fallout | 111.0 | 20.98 | 59 |
| titans high 4, -perf-skip fallout | 90.0 | 21.97 | 61 |

On High with 4 burners the fallout costs about 20% with tiny (94.9 against 117.9 FPS without it), 17% with large and 11% with titans. The slowest frames on High with 4 burners: 28.6 ms (tiny) and 24.7 ms (large); the slowest seconds stay at 58 to 61 FPS, about what High gives without burners in the heaviest seconds.

## E. All tests again (8e8546a)

vet clean, gofmt empty, 28 of 29 packages ok, race run of Burner, Fallout and Detonate ok. One failure, while the white-sun takes were being filmed beside it:

```
--- FAIL: TestGuestComesBack (0.00s)
    --- FAIL: TestGuestComesBack/2 (4.18s)
        back_test.go:214: Host hears that Ann is back, want lost the connection
FAIL	github.com/IhsanKhawaja/PA-Recreation/internal/netplay	48.154s
```

Run again alone, it passes: `-count=5 -run TestGuestComesBack` ok, and the whole package ok. So it looks timing-dependent under load, not a fault of this branch; no fix made.
