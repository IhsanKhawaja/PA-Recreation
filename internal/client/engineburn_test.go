package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/client/lookgen"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The fire catches after the first cough, and has its full height after about four seconds.
func TestBurnPower(t *testing.T) {
	if h, r := burnPower(0); h != 0 || r != 0 {
		t.Errorf("before it starts: %v, %v", h, r)
	}
	if h, r := burnPower(1); h <= 0 || h >= 1 || r > 0.2 {
		t.Errorf("after a second: %v, %v", h, r)
	}
	for _, at := range []float64{4, 10, 500} {
		if h, r := burnPower(at); h != 1 || math.Abs(r-1) > 0.03 {
			t.Errorf("after %v s: %v, %v", at, h, r)
		}
	}
}

// Only finished engines of the side that sent the body off burn, and only there. They go out within
// two seconds once it is called off.
func TestFindBurning(t *testing.T) {
	was := playerTeams
	defer func() { playerTeams = was }()
	clear(playerTeams[:])
	playerTeams[1], playerTeams[3] = 1, 1
	engine := func(id protocol.EntityID, owner protocol.PlayerID, body protocol.BodyID, built float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Owner: owner, Def: defs.PlanetEngine, Body: body, Pos: mathx.V3(0, 150, 0), Built: built, Health: 1, MaxHealth: 1}
	}
	a := &App{catalog: fullCatalog()}
	a.cfg.TickRate = 20
	a.curr = protocol.Snapshot{Tick: 1000, Bodies: []protocol.BodyState{{ID: 1, Radius: 300}, {ID: 2, Radius: 150, Engines: 2, Ram: protocol.RamState{To: 1, By: 1, Start: 800}}},
		Units: []protocol.UnitState{engine(1, 1, 2, 1), engine(2, 3, 2, 1), engine(3, 2, 2, 1), engine(4, 1, 2, 0.9), engine(5, 1, 1, 1)}}
	on := a.findBurning(nil, 1, 0.05)
	if len(on) != 2 || on[0].id != 1 || on[1].id != 2 || on[0].heat != 1 || on[0].t != 10 {
		t.Fatalf("burning: %+v", on)
	}
	a.curr.Bodies[1].Ram = protocol.RamState{}
	for i := range 40 {
		if on = a.findBurning(on, 1, 0.05); i == 10 && len(on) != 2 {
			t.Errorf("out at once: %+v", on)
		}
	}
	if len(on) != 0 {
		t.Errorf("still burning after two seconds: %+v", on)
	}
}

// The hull around the fire is closed, every face looks outward, and below the bell's mouth it stays
// inside of the bell.
func TestBurnHull(t *testing.T) {
	for _, bell := range []bool{true, false} {
		checkHull(t, burnHull(20, bell))
	}
}

func checkHull(t *testing.T, h lookgen.Rough) {
	t.Helper()
	at := func(i uint16) mathx.Vec3 {
		return mathx.V3(float64(h.Pos[3*i]), float64(h.Pos[3*i+1]), float64(h.Pos[3*i+2]))
	}
	edges, volume := map[[2]uint16]int{}, 0.0
	for i := 0; i < len(h.Idx); i += 3 {
		p, q, r := at(h.Idx[i]), at(h.Idx[i+1]), at(h.Idx[i+2])
		mid, n := p.Add(q).Add(r).Scale(1.0/3), q.Sub(p).Cross(r.Sub(p))
		if out := mathx.V3(mid.X, 0, mid.Z); n.Dot(out) < -1e-9 { // it is nowhere wider below than above
			t.Fatalf("triangle %d looks inward: %v %v %v", i/3, p, q, r)
		}
		volume += p.Dot(q.Cross(r)) / 6
		for k := range 3 {
			a, b := h.Idx[i+k], h.Idx[i+(k+1)%3]
			edges[[2]uint16{a, b}]++
			edges[[2]uint16{b, a}]--
		}
	}
	if volume < 3 {
		t.Errorf("it holds %.1f", volume)
	}
	for e, n := range edges {
		if n != 0 {
			t.Fatalf("edge %v is open", e)
		}
	}
	for i := 0; i < len(h.Pos); i += 3 {
		p := at(uint16(i / 3))
		if r := math.Hypot(p.X, p.Z); p.Y <= lookgen.BellLip && r > lookgen.BellRadius(p.Y) {
			t.Errorf("%v is in the bell's wall", p)
		}
	}
}

// The rumble is deep, starts and ends without a click, and doesn't overdrive.
func TestRumble(t *testing.T) {
	const rate = 44100
	x := make([]float32, 5*rate)
	r := uint32(7)
	for i := range x { // noise: as much high as low
		r ^= r << 13
		r ^= r >> 17
		r ^= r << 5
		x[i] = float32(r)/float32(math.MaxUint32)*0.4 - 0.2
	}
	pcm := rumbleFrom(x, rate, rumbleSlow, rumbleCut)
	if len(pcm) != int(rumbleLong*rumbleRate) || pcm[0] != 0 || pcm[len(pcm)-1] != 0 {
		t.Fatalf("%d samples, from %d to %d", len(pcm), pcm[0], pcm[len(pcm)-1])
	}
	peak, sum, steps := 0.0, 0.0, 0.0
	for i, v := range pcm {
		peak = max(peak, math.Abs(float64(v)))
		sum += float64(v) * float64(v)
		if i > 0 {
			steps += square(float64(v) - float64(pcm[i-1]))
		}
	}
	if peak > 31500 || peak < 6000 {
		t.Errorf("peak %v", peak)
	}
	if hz := math.Sqrt(steps/sum) * rumbleRate / (2 * math.Pi); hz > 400 {
		t.Errorf("about %.0f Hz: no rumble", hz)
	}
	if f := waveFile(pcm, rumbleRate); len(f) != 44+2*len(pcm) {
		t.Errorf("a file of %d bytes", len(f))
	}
	if f := <-makeRumble(rumbleSlow, rumbleCut); len(f) < 44+2*rumbleRate { // from the game's own recording
		t.Errorf("a file of %d bytes", len(f))
	}
	if rumbleFrom(make([]float32, 100), rate, rumbleSlow, rumbleCut) != nil {
		t.Error("a rumble out of nothing")
	}
}
