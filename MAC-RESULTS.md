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
