package sim

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// ride steps until every shockwave has run out, at least once.
func ride(w *World) {
	w.Step(nil)
	for i := 0; len(w.waves) > 0 && i < 20*TickRate; i++ {
		w.Step(nil)
	}
}

// boom starts a wave of a nuke at dir.
func boom(w *World, dir mathx.Vec3) *shockwave {
	wp := defs.Get(defs.NukeLauncher).Special
	w.explode(shockwave{from: defs.Get(defs.NukeLauncher), body: 1, at: w.groundAt(1, dir), damage: wp.Splash, reach: wp.SplashRadius, layers: wp.TargetLayers, owner: 1}, true)
	return &w.waves[len(w.waves)-1]
}

// Nearly the same damage to 85% of the way, then far less with every step.
func TestWaveForce(t *testing.T) {
	last := 1.0
	for i := range 101 {
		x := float64(i) / 100
		f := waveForce(x)
		if f > last || x <= 0.85 && f < 0.92 || x >= 0.96 && f > 0.5 {
			t.Errorf("%.2f of the way it does %.2f", x, f)
		}
		last = f
	}
	if waveForce(-0.1) != 1 || waveForce(1) != 0 || waveForce(2) != 0 {
		t.Errorf("before it starts %v, at the end %v, beyond %v", waveForce(-0.1), waveForce(1), waveForce(2))
	}
}

// Both kinds of missile reach 10% farther than PA's 150, and the wave is
// quicker than anything on the move.
func TestWaveNumbers(t *testing.T) {
	if s := defs.Get(defs.NukeLauncher).Special; s.SplashRadius != 165 || s.Splash != 33000 {
		t.Errorf("the missile does %v within %v", s.Splash, s.SplashRadius)
	}
	for _, d := range defs.All {
		if d.Speed >= waveSpeed && d.ID != "interceptor" {
			t.Errorf("%s runs %v, a wave %v", d.ID, d.Speed, waveSpeed)
		}
	}
}

// The wave gets to each when it has run that far, hurts them once, and what
// it does follows from how far they are. Friends are hurt like enemies.
func TestWaveRunsOut(t *testing.T) {
	w, base := flatWorld()
	type mark struct {
		u *Unit
		d float64
		n int // the tick it was hurt in
	}
	var marks []*mark
	s := boom(w, base)
	for i, d := range []float64{0, 30, 60, 90, 120, 140, 150, 160, 180, 230} {
		u := spawn(t, w, defs.EnergyPlant, protocol.PlayerID(1+i%2), at(w, base, d*math.Cos(float64(i)*2), d*math.Sin(float64(i)*2)))
		u.Health = 1e6
		marks = append(marks, &mark{u: u, d: max(0, waveDist(s.at, u))})
	}
	for n := 1; len(w.waves) > 0; n++ {
		was := make([]float64, len(marks))
		for i, m := range marks {
			was[i] = m.u.Health
		}
		w.Step(nil)
		for i, m := range marks {
			lost := was[i] - m.u.Health
			if lost == 0 {
				continue
			}
			if m.n != 0 {
				t.Errorf("%.0f away: hurt in tick %d and again in %d", m.d, m.n, n)
			}
			m.n = n
			if want := 33000 * waveForce(m.d/165); math.Abs(lost-want) > 0.01*33000 {
				t.Errorf("%.0f away: it lost %.0f, want %.0f", m.d, lost, want)
			}
		}
	}
	for _, m := range marks {
		want := max(1, int(math.Ceil(m.d/(waveSpeed*TickDT))))
		if m.d >= 165 {
			want = 0
		}
		if m.n != want {
			t.Errorf("%.0f away: hurt in tick %d, want %d", m.d, m.n, want)
		}
	}
}

// Who drives into the wave is hit where they meet; who runs from it is
// caught, once; who turns up behind the front has missed it.
func TestWaveAndMovers(t *testing.T) {
	w, base := flatWorld()
	in, away := spawn(t, w, defs.AirFighter, 2, at(w, base, 140, 0)), spawn(t, w, defs.AirFighter, 2, at(w, base, 0, 30))
	in.Health, away.Health = 1e6, 1e6
	step := func(u *Unit, by float64, dir mathx.Vec3) { // by hand
		p, _ := advance(u.Pos.Norm(), dir, by/w.Bodies[0].Radius)
		u.Pos = p.Scale(u.Pos.Len())
	}
	s := boom(w, base)
	var late *Unit
	hits := map[*Unit]int{}
	for len(w.waves) > 0 {
		a, b := in.Health, away.Health
		w.buildCombatGrid()
		w.updateWaves()
		if in.Health < a {
			hits[in]++
			if len(w.waves) > 0 {
				if d := waveDist(s.at, in); math.Abs(d-w.waves[0].front) > 12 {
					t.Errorf("hit %.0f out, the front is at %.0f", d, w.waves[0].front)
				}
			}
		}
		if away.Health < b {
			hits[away]++
		}
		step(in, 4.5, base.Sub(in.Pos.Norm()).ProjectOnPlane(in.Pos.Norm()).Norm())
		step(away, 2, away.Pos.Norm().Sub(base).ProjectOnPlane(away.Pos.Norm()).Norm())
		if late == nil && len(w.waves) > 0 && w.waves[0].front > 80 {
			late = spawn(t, w, defs.VehicleTank, 2, at(w, base, 0, -50))
		}
	}
	if hits[in] != 1 || hits[away] != 1 {
		t.Errorf("the one coming was hit %d times, the one running %d", hits[in], hits[away])
	}
	if late.Health != late.Def.MaxHealth {
		t.Errorf("a tank fresh from the factory lost %.0f to a wave long gone by", late.Def.MaxHealth-late.Health)
	}
}

// The wave keeps to the ground: around a small moon's curve it is farther than
// straight through. And what flies is farther than what stands below it.
func TestWaveFollowsTheGround(t *testing.T) {
	w, base := flatWorld()
	low, high := spawn(t, w, defs.VehicleTank, 2, at(w, base, 40, 0)), spawn(t, w, defs.AirFighter, 2, at(w, base, -40, 0))
	s := boom(w, base)
	if a, b := waveDist(s.at, low), waveDist(s.at, high); b < a+5 {
		t.Errorf("%.0f to the tank, %.0f to the fighter", a, b)
	}
	small := func(angle float64) float64 {
		return waveDist(mathx.V3(150, 0, 0), &Unit{Pos: mathx.V3(150*math.Cos(angle), 150*math.Sin(angle), 0), Def: defs.Get(defs.BotRaider)})
	}
	if d := small(math.Pi); d < 460 {
		t.Errorf("the far side of a small moon is %.0f away", d)
	}
	if d := small(1); d < 145 || d > 152 {
		t.Errorf("a radian around it is %.0f away", d)
	}
}

// Everybody sees a missile's wave. A commander's is seen by its team, by who sees the
// spot, and by whoever it hurts.
func TestWaveIsSeen(t *testing.T) {
	w, base := flatWorld()
	sees := func(v protocol.PlayerID) int { return len(w.SnapshotFor(v).Waves) }
	boom(w, base)
	if sees(0) != 1 || sees(1) != 1 || sees(2) != 1 {
		t.Error("a missile's wave is hidden from somebody")
	}
	ride(w)
	if sees(0) != 0 {
		t.Error("it is still there after it has run out")
	}
	cmd := spawn(t, w, defs.Commander, 1, base)
	for range 2 * TickRate {
		w.Step(nil)
	}
	cmd.Health = 0
	w.Step(nil)
	if sees(0) != 1 || sees(1) != 1 || sees(2) != 0 {
		t.Errorf("a commander's in the fog: %d for all, %d for its own, %d for the enemy", sees(0), sees(1), sees(2))
	}
	near := spawn(t, w, defs.EnergyPlant, 2, at(w, base, 60, 0))
	for near.Health == near.Def.MaxHealth && len(w.waves) > 0 {
		w.Step(nil)
	}
	if sees(2) != 1 {
		t.Error("it hurts the enemy, who doesn't see it")
	}
	st := w.Snapshot().Waves[0]
	if st.From != defs.Commander || st.Reach != 130 || st.Front != w.waves[0].front || st.Force != waveForce(st.Front/130) {
		t.Errorf("it shows as %+v", st)
	}
}

// Two worlds with the same orders agree on every tick of a wave in a crowd, and
// the hash knows about waves: that is what saved and online matches rely on.
func TestWaveDeterminism(t *testing.T) {
	run := func() (out []uint64) {
		w, base := flatWorld()
		for i := range 60 {
			spawn(t, w, []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.AirFighter}[i%3], protocol.PlayerID(1+i%2), at(w, base, float64(i%10)*25-110, float64(i/10)*30-80))
		}
		c := spawn(t, w, defs.Commander, 2, at(w, base, 20, 100))
		c.Health = 100
		boom(w, base)
		for range 4 * TickRate {
			w.Step(nil)
			out = append(out, w.Hash())
		}
		return out
	}
	a, b := run(), run()
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("tick %d differs", i)
		}
	}
	w, base := flatWorld()
	was := w.Hash()
	boom(w, base)
	if w.Hash() == was {
		t.Error("the hash ignores a wave")
	}
}
