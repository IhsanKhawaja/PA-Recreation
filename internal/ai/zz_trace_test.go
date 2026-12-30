package ai

import (
	"fmt"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"os"
	"strconv"
	"testing"
)

func envi(k string, d int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil {
		return v
	}
	return d
}
func TestTrace(t *testing.T) {
	if os.Getenv("TRACE") == "" {
		t.Skip()
	}
	cfg := sim.DefaultConfig()
	cfg.Seed = uint64(envi("SEED", 1))
	cfg.Moon, cfg.Sun, cfg.Cliffs = true, true, true
	cfg.Styles = []uint8{uint8(envi("S1", 1)), uint8(envi("S2", 0))}
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	a, b := New(1, td).Playing(cfg.Styles, nil), New(2, td).Playing(cfg.Styles, nil)
	d := NewDriver(w, a, b)
	p := a
	if os.Getenv("WHO") == "2" {
		p = b
	}
	for i := 0; i < envi("MIN", 10)*1200; i++ {
		if over, _, _ := w.GameOver(); over {
			fmt.Println("over", w.Tick())
			break
		}
		d.Step(nil)
		for _, c := range d.last {
			if c.Player == p.id && os.Getenv("CMD") != "" && (c.Kind == protocol.CmdBuild || c.Kind == protocol.CmdQueueUnit) {
				fmt.Printf("  %d:%02d %v %s\n", w.Tick()/1200, w.Tick()/20%60, c.Kind, c.Def)
			}
		}
		if w.Tick()%uint64(envi("EVERY", 400)) != 1 {
			continue
		}
		roles := map[role]int{}
		m := 0.0
		kinds := map[protocol.DefID]int{}
		for _, s := range p.army {
			roles[s.role]++
			m += defs.Get(s.def).Cost.Metal
			kinds[s.def]++
		}
		fmt.Printf("%d:%02d metal %.0f +%.0f -%.0f en %.0f +%.0f -%.0f ext %d army %.0f home %d wave %d def %d ret %d wing %d | seen %d | ", w.Tick()/1200, w.Tick()/20%60, p.metal.Stored, p.metal.Income, p.metal.Demand, p.enrg.Stored, p.enrg.Income, p.enrg.Demand, p.extractors(), m, roles[roleHome], roles[roleWave], roles[roleDefend], roles[roleRetreat], roles[roleWing], len(p.enemies))
		for _, x := range p.active {
			n, pw, c := p.members(x.n)
			fmt.Printf("[w%d n%d/%d v%.0f stop %d/%d hold %d raid %v har %d goal %.0f] ", x.n, n, x.size, pw.value()/1000, x.stop, len(x.stops), x.holdAt, x.raid, x.harass, dist(c, x.goal))
		}
		fmt.Println(kinds, "k/l", w.Players[p.id-1].Kills, w.Players[p.id-1].Lost)
	}
}
