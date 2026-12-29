package sim

import (
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// bombRaid is what went wrong in the recorded match: enemy bombers over a
// pack of artillery, and idle fighters gap away from it.
func bombRaid(t *testing.T, gap float64) (w *World, base mathx.Vec3, pack, fighters, bombers []*Unit) {
	t.Helper()
	w, base = flatWorld()
	for i := range 16 {
		pack = append(pack, spawn(t, w, defs.VehicleMortar, 1, at(w, base, float64(i%4)*9, float64(i/4)*9)))
	}
	for i := range 4 {
		fighters = append(fighters, spawn(t, w, defs.AirFighter, 1, at(w, base, -gap, float64(i)*12)))
	}
	for i := range 3 {
		b := spawn(t, w, defs.AirBomber, 2, at(w, base, 200, float64(i)*14))
		bombers = append(bombers, b)
		b.Orders = []Order{{Kind: OrderAttackMove, Body: 1, Pos: at(w, base, 13, 13).Scale(505), Group: 3}}
	}
	return
}

func alive(w *World, us []*Unit) (n int) {
	for _, u := range us {
		if w.Unit(u.ID) != nil {
			n++
		}
	}
	return n
}

func raid(w *World, ticks int) {
	for range ticks {
		w.Players[1].Energy.Stored = 1e5
		w.Step(nil)
	}
}

func TestIdleFightersDefendFriends(t *testing.T) {
	w, _, pack, fighters, bombers := bombRaid(t, 280)
	var posts []mathx.Vec3
	for _, f := range fighters {
		posts = append(posts, f.Pos)
		if inSight(f, bombers[0]) || inSight(f, pack[0]) {
			t.Fatal("setup: the raid should be out of the fighters' sight")
		}
	}
	raid(w, 15*TickRate)
	if n := alive(w, bombers); n != 0 {
		t.Fatalf("%d bombers still there after 15 s, %d of %d guns left", n, alive(w, pack), len(pack))
	}
	if n := alive(w, pack); n < len(pack)/2 {
		t.Errorf("only %d of %d guns left", n, len(pack))
	}
	raid(w, 15*TickRate)
	for i, f := range fighters {
		if d := f.Pos.Sub(posts[i]).Len(); d > postSlack+5 || len(f.Orders) != 0 || f.combat.post != (mathx.Vec3{}) {
			t.Errorf("fighter %d is not back at its post: %.0f away, orders %+v", i, d, f.Orders)
		}
	}
}

// Far away friends are somebody else's business.
func TestFightersStayNearTheirPost(t *testing.T) {
	w, _, _, fighters, _ := bombRaid(t, 520)
	for range 15 * TickRate {
		raid(w, 1)
		for _, f := range fighters {
			if len(f.Orders) != 0 {
				t.Fatalf("a fighter left for a fight 500 away: %+v", f.Orders)
			}
		}
	}
}

// A plane that runs is followed no farther than the leash, and coming back
// again and again leads a fighter no farther either.
func TestFighterIsNotLedAway(t *testing.T) {
	w, base := flatWorld()
	f := spawn(t, w, defs.AirFighter, 1, base)
	post := f.Pos
	bait := spawn(t, w, defs.AirScout, 2, at(w, base, 140, 0))
	d := *bait.Def
	d.MaxHealth, d.Speed = 1e7, 95
	bait.Def, bait.Health = &d, 1e7
	left, far := false, 0.0
	for i := range 90 * TickRate {
		if i%(6*TickRate) == 0 { // away for 6 s, then nearly back
			moveCmd(w, bait, at(w, base, []float64{1200, 0}[i/(6*TickRate)%2], 0), false)
		}
		w.hit(f, 0, 2, bait.ID)
		w.Step(nil)
		left = left || len(f.Orders) > 0
		far = max(far, f.Pos.Sub(post).Len())
	}
	if limit := float64(InterceptLeash*f.Def.Weapon.Range) + 20; !left || far > limit {
		t.Errorf("left %v, went %.0f from its post, want at most %.0f", left, far, limit)
	}
}

// Orders come first: neither a move nor a patrol is dropped for a cry for
// help, and new orders end the watch.
func TestFightersKeepTheirOrders(t *testing.T) {
	w, base, _, fighters, _ := bombRaid(t, 280)
	moveCmd(w, fighters[0], at(w, base, -900, 0), false)
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdPatrol, Units: []protocol.EntityID{fighters[1].ID}, Body: 1, Pos: at(w, base, -300, 0), Radius: 60}})
	for range 8 * TickRate {
		raid(w, 1)
		if o := fighters[0].Orders; len(o) == 0 || o[0].Kind != OrderMove {
			t.Fatalf("the move was dropped: %+v", o)
		}
		if o := fighters[1].Orders; len(o) == 0 || o[len(o)-1].Kind != OrderPatrol || o[0].Kind == OrderEngage {
			t.Fatalf("the patrol was left: %+v", o)
		}
	}

	w, base, _, fighters, _ = bombRaid(t, 280)
	f := fighters[0]
	for range 10 * TickRate {
		if raid(w, 1); f.combat.post != (mathx.Vec3{}) {
			break
		}
	}
	if len(f.Orders) == 0 || f.Orders[0].Kind != OrderEngage {
		t.Fatalf("setup: the fighter did not set off: %+v", f.Orders)
	}
	dest := at(w, base, -400, 200)
	moveCmd(w, f, dest, false)
	raid(w, 20*TickRate)
	if d := f.Pos.Norm().Sub(dest).Len() * 505; d > 10 || f.combat.post != (mathx.Vec3{}) {
		t.Errorf("the fighter is %.0f from where it was sent, orders %+v", d, f.Orders)
	}
}

// Idle anti-air on the ground shoots the bombers over its neighbors, and
// walks to those it sees. Needlers' missiles fly straight and miss some, so it
// takes a few raids to tell.
func TestIdleAntiAirDefends(t *testing.T) {
	const raids = 8
	for _, id := range []protocol.DefID{defs.BotAA, defs.VehicleAA} {
		left := 0
		for k := range raids {
			w, base, _, fighters, bombers := bombRaid(t, 280)
			for _, f := range fighters {
				f.Health = 0
			}
			for i := range 6 {
				spawn(t, w, id, 1, at(w, base, -60-float64(k)-float64(i%2)*10, float64(i)*10))
			}
			raid(w, 15*TickRate)
			left += alive(w, bombers)
		}
		if left > raids { // a third
			t.Errorf("%s: %d of %d bombers still there after 15 s", id, left, 3*raids)
		}
	}
}
