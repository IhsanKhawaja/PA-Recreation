package ai

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// TestBurnerSweep measures what Drone Burners do in AI-vs-AI games: how many are built, how each
// one ends, and what died within its reach right after, on both sides. Skipped unless
// ORBITFALL_BURNER_SWEEP is set, e.g.
//
//	ORBITFALL_BURNER_SWEEP=1-20 go test -run TestBurnerSweep -v ./internal/ai
//
// With ORBITFALL_BURNER_GIFT set each side gets one for nothing every three minutes from
// minute 8 on, to see what becomes of many. ORBITFALL_AI_INCOME is the income of both (default 1), ORBITFALL_AI_LEVEL
// their level, ORBITFALL_AI_STYLES like 2,4 how they play.
func TestBurnerSweep(t *testing.T) {
	lo, hi, ok := strings.Cut(os.Getenv("ORBITFALL_BURNER_SWEEP"), "-")
	if !ok {
		t.Skip("set ORBITFALL_BURNER_SWEEP=first-last to run")
	}
	first, _ := strconv.Atoi(lo)
	last, _ := strconv.Atoi(hi)
	var all burnTally
	for seed := first; seed <= last; seed++ {
		one, line := burnerGame(uint64(seed))
		all.add(one)
		t.Log(line)
	}
	t.Logf("all: %s", all)
}

// burnTally is how Drone Burners ended.
type burnTally struct {
	games, built, left, set, shot, home int
	theirs, ours                        float64 // metal
	worth                               int     // took more than twice their own price, less own losses, or a commander
	kings                               int
}

func (a *burnTally) add(b burnTally) {
	a.games += b.games
	a.built += b.built
	a.left += b.left
	a.set += b.set
	a.shot += b.shot
	a.home += b.home
	a.theirs += b.theirs
	a.ours += b.ours
	a.worth += b.worth
	a.kings += b.kings
}

func (a burnTally) String() string {
	n := float64(max(a.set+a.shot, 1))
	return fmt.Sprintf("%d games, %d built, %d set off, %d shot (%d of them within 200 of their own commander), %d left at the end; each took %.0f metal of the enemy's and %.0f of its own side's; %d paid, %d commanders",
		a.games, a.built, a.set, a.shot, a.home, a.left, a.theirs/n, a.ours/n, a.worth, a.kings)
}

func burnerGame(seed uint64) (burnTally, string) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Moon = seed, true
	if k, _ := strconv.ParseFloat(os.Getenv("ORBITFALL_AI_INCOME"), 64); k > 0 {
		cfg.Income = []float64{k, k}
	}
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	lv, _ := strconv.Atoi(os.Getenv("ORBITFALL_AI_LEVEL"))
	levels := []uint8{uint8(lv), uint8(lv)}
	var styles []uint8
	for _, k := range strings.Split(os.Getenv("ORBITFALL_AI_STYLES"), ",") {
		n, _ := strconv.Atoi(k)
		styles = append(styles, uint8(n))
	}
	d := NewDriver(w, New(1, td).At(levels).Playing(styles, nil), New(2, td).At(levels).Playing(styles, nil))
	r := burnTally{games: 1}
	w.Step(nil)
	watch := newBurnWatch(w, &r)
	watch.ais = d.ais
	gift := os.Getenv("ORBITFALL_BURNER_GIFT") != ""
	for tick := range 50000 {
		if gift && tick >= 8*1200 && tick%(3*1200) == 0 { // one each, out of nowhere, in front of the base
			for i := range w.Players {
				if c := w.Unit(w.Players[i].Commander); c != nil {
					w.SpawnUnit(defs.Get(defs.BotBurner), c.Owner, c.Body, d.ais[i].rally().Norm())
				}
			}
		}
		d.Step(nil)
		watch.step(d.last)
		if w.Snapshot().GameOver {
			for range 20 * 13 {
				w.Step(nil)
				watch.step(nil)
			}
			watch.end()
			return r, fmt.Sprintf("seed %d: %.1f min, player %d; %s %s", seed, float64(tick)/1200, w.Snapshot().Winner, r, watch.log)
		}
	}
	watch.end()
	return r, fmt.Sprintf("seed %d: no end; %s %s", seed, r, watch.log)
}

// burnWatch follows the bombs of a world.
type burnWatch struct {
	w     *sim.World
	r     *burnTally
	was   map[protocol.EntityID]sim.Unit
	bombs map[protocol.EntityID]bool
	going []blast
	log   string
	ais   []*Player
}

type blast struct {
	at           mathx.Vec3
	body         protocol.BodyID
	owner        protocol.PlayerID
	left         int
	theirs, ours float64
	king         bool
	how          string
}

func newBurnWatch(w *sim.World, r *burnTally) *burnWatch {
	return &burnWatch{w: w, r: r, was: map[protocol.EntityID]sim.Unit{}, bombs: map[protocol.EntityID]bool{}}
}

func (b *burnWatch) step(cmds []protocol.Command) {
	now := make(map[protocol.EntityID]sim.Unit, len(b.w.Units))
	for _, u := range b.w.Units {
		now[u.ID] = *u
		if (u.Def.ID == defs.BotBurner || u.Def.ID == defs.VehicleNuke) && u.Built >= 1 && !b.bombs[u.ID] {
			b.bombs[u.ID] = true
			b.r.built++
		}
	}
	for id, u := range b.was {
		if _, there := now[id]; there || u.Built < 1 {
			continue
		}
		if b.bombs[id] {
			k := blast{at: u.Pos, body: u.Body, owner: u.Owner, left: 13 * 20, how: "shot"}
			for _, c := range cmds {
				if c.Kind == protocol.CmdDetonate && c.Units[0] == id {
					k.how = "set"
				}
			}
			if u.Def.ID == defs.VehicleNuke && u.Health > 0.5*u.Def.MaxHealth {
				k.how = "set"
			}
			if k.how == "set" {
				b.r.set++
			} else {
				b.r.shot++
				for _, c := range b.w.Units {
					if c.Def.ID == defs.Commander && c.Owner == u.Owner && c.Pos.Sub(u.Pos).Len() < 200 {
						b.r.home++
					}
				}
			}
			near := map[protocol.DefID]int{}
			for _, e := range b.w.Units {
				if e.Owner != u.Owner && e.Body == u.Body && (e.Def.Weapon.Range > 0) && e.Pos.Sub(u.Pos).Len() < e.Def.Weapon.Range+12 {
					near[e.Def.ID]++
				}
			}
			for _, p := range b.ais {
				if p.id == u.Owner {
					for _, t := range p.trips {
						if t.id == id {
							b.log += fmt.Sprintf(" {%d: home %.0f goal %.0f worth %.0f by %v}", u.Owner, p.fromBase(u.Pos), t.goal.Sub(u.Pos).Len(), t.worth, near)
						}
					}
				}
			}
			b.going = append(b.going, k)
		}
	}
	for id, u := range b.was {
		if _, there := now[id]; there || b.bombs[id] {
			continue
		}
		for i := range b.going {
			if k := &b.going[i]; k.body == u.Body && k.at.Sub(u.Pos).Len() < 150+u.Def.Radius {
				if u.Owner == k.owner {
					k.ours += u.Def.Cost.Metal * u.Built
				} else {
					k.theirs += u.Def.Cost.Metal * u.Built
					k.king = k.king || u.Def.ID == defs.Commander
				}
				break
			}
		}
	}
	keep := b.going[:0]
	for _, k := range b.going {
		if k.left--; k.left > 0 {
			keep = append(keep, k)
			continue
		}
		b.done(k)
	}
	b.going = keep
	b.was = now
}

func (b *burnWatch) done(k blast) {
	b.r.theirs += k.theirs
	b.r.ours += k.ours
	if k.king {
		b.r.kings++
	}
	if k.theirs-k.ours > 9000 || k.king {
		b.r.worth++
	}
	b.log += fmt.Sprintf(" [%d %s +%.0f -%.0f", k.owner, k.how, k.theirs, k.ours)
	if k.king {
		b.log += " commander"
	}
	b.log += "]"
}

func (b *burnWatch) end() {
	for _, k := range b.going {
		b.done(k)
	}
	b.going = nil
	for _, u := range b.w.Units {
		if b.bombs[u.ID] {
			b.r.left++
		}
	}
}
