package ai

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// Factories pause between two units as long as their level says, and not before the first.
func TestFactoriesPauseByLevel(t *testing.T) {
	bare := func() *Player { return &Player{id: 2} }
	for _, tc := range []struct {
		name        string
		p           *Player
		least, most uint64 // seconds
	}{
		{"nothing said", bare(), 0, 0},
		{"somebody else is easy", bare().At([]uint8{uint8(Easy)}), 0, 0},
		{"easy", bare().At([]uint8{0, uint8(Easy)}), 60, 180},
		{"normal", bare().At([]uint8{0, uint8(Normal)}), 10, 15},
		{"hard", bare().At([]uint8{0, uint8(Hard)}), 0, 3},
		{"relentless", bare().At([]uint8{0, uint8(Relentless)}), 0, 0},
		{"no such level", bare().At([]uint8{0, 99}), 0, 0},
		{"the war's easy ones", bare().ForIncomes([]float64{1, 0.5}), 8, 15},
		{"with the usual income", bare().ForIncomes([]float64{0.5, 1}), 0, 0},
	} {
		p := tc.p
		for f := protocol.EntityID(10); f < 40; f++ {
			p.tick = 1000 + uint64(f)*ThinkEvery
			if p.resting(f) {
				t.Fatalf("%s: a new factory rests", tc.name)
			}
			p.works(f)
			from := p.tick
			for p.resting(f) {
				p.tick++
			}
			if d := p.tick - from; d < tc.least*20 || d > tc.most*20 {
				t.Errorf("%s: factory %d rests %d ticks", tc.name, f, d)
			}
		}
	}
}

// A slower one takes the metal at home whenever it likes, one group of spots away from it,
// and the next only after its time.
func TestExpandsByLevel(t *testing.T) {
	sc := newScene(t)
	r := sc.td.Radius
	home := New(2, sc.td).At([]uint8{0, uint8(Normal)})
	home.base, home.tick = mathx.Vec3{Y: 1}, 100
	at := func(deg float64) mathx.Vec3 {
		a := deg * math.Pi / 180
		return mathx.Vec3{X: math.Sin(a) * r, Y: math.Cos(a) * r}
	}
	near, there, beside, far := at(5), at(50), at(55), at(120)
	if !home.mayExpand(near) || !home.mayExpand(there) {
		t.Fatal("it can't begin")
	}
	home.expands(near)
	home.expands(there)
	if home.tick++; !home.mayExpand(near) || !home.mayExpand(beside) || home.mayExpand(far) {
		t.Error("only home and what lies beside the new place are free")
	}
	home.tick += 120 * 20
	if !home.mayExpand(far) {
		t.Error("the next place never comes")
	}
	best := New(2, sc.td)
	best.base = home.base
	best.expands(there)
	if !best.mayExpand(far) {
		t.Error("Absurd waits")
	}
}

// Each level can do more than the one below.
func TestLevelsRank(t *testing.T) {
	order := []Level{Easy, Normal, Hard, Relentless, Absurd}
	for i := range order[1:] {
		a, b := skills[order[i]], skills[order[i+1]]
		if a.restLeast+a.restMore < b.restLeast+b.restMore || a.expandEvery < b.expandEvery || a.looks < b.looks ||
			a.advanced < b.advanced || b.careless && !a.careless || b.stays && !a.stays || a == b {
			t.Errorf("%+v, then %+v", a, b)
		}
	}
	if skills[Absurd] != (skill{}) {
		t.Error("something holds Absurd back")
	}
}
