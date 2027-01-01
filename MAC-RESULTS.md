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
