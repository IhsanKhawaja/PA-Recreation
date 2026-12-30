package sim

import (
	"reflect"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func lastPoint(t *testing.T, s protocol.Snapshot, id protocol.PlayerID) protocol.HistoryPoint {
	t.Helper()
	pts := s.History[id-1].Points
	if len(pts) == 0 {
		t.Fatalf("player %d has no points", id)
	}
	return pts[len(pts)-1]
}

// Income, army and losses are what they were, and the end shows the loser before
// everything blew up.
func TestHistory(t *testing.T) {
	w := gameWorld(t)
	base := cmdr(w, 1).Pos.Norm()
	tank := defs.Get(defs.VehicleTank)
	far := cmdr(w, 2).Pos.Norm()
	var tanks []*Unit
	for i := range 5 {
		tanks = append(tanks, w.SpawnUnit(tank, 2, 1, at(w, far, 40+15*float64(i), 30)))
	}
	w.SpawnUnit(defs.Get(defs.BotFabricator), 1, 1, at(w, base, 40, 0))
	for range 3*HistoryEvery + 7 {
		w.Step(nil)
	}
	s := w.Snapshot()
	if n := len(s.History[0].Points); n != 4 { // the first tick, and three times five seconds
		t.Fatalf("%d points", n)
	}
	p1, p2 := lastPoint(t, s, 1), lastPoint(t, s, 2)
	if want := w.Players[0].Metal.Income; float64(p1.Metal) != want || want == 0 {
		t.Errorf("metal %v, want %v", p1.Metal, want)
	}
	if p1.Units != 0 || p1.Army != 0 {
		t.Errorf("a commander and a builder are no army: %+v", p1)
	}
	if want := 5 * tank.Cost.Metal; p2.Units != 5 || float64(p2.Army) != want {
		t.Errorf("army %d, %v metal, want 5, %v", p2.Units, p2.Army, want)
	}
	old := s.History[1].Points
	was := append([]protocol.HistoryPoint(nil), old...)

	tanks[0].Health, tanks[1].Health = 0, 0
	w.Step(nil)
	cmdr(w, 2).Health = 0
	w.Step(nil)
	s = w.Snapshot()
	end := lastPoint(t, s, 2)
	if !s.GameOver || end.Tick != uint32(s.Tick) || end.Units != 3 || end.Lost != 3 {
		t.Errorf("end at %d (over: %v): %+v", s.Tick, s.GameOver, end)
	}
	if want := 2*tank.Cost.Metal + defs.Get(defs.Commander).Cost.Metal; float64(end.LostMetal) != want {
		t.Errorf("lost %v metal, want %v", end.LostMetal, want)
	}
	n := len(s.History[0].Points)
	for range 2 * HistoryEvery {
		w.Step(nil)
	}
	if got := len(w.Snapshot().History[0].Points); got != n {
		t.Errorf("%d points after the end, %d at it", got, n)
	}
	if !reflect.DeepEqual(was, old) {
		t.Error("an older snapshot has changed")
	}
}

// What the others have is nobody's business while the match runs.
func TestHistoryHiddenUntilTheEnd(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Players = 3
	w := New(cfg)
	for range HistoryEvery + 1 {
		w.Step(nil)
	}
	cmdr(w, 1).Health = 0 // out, while the others play on
	w.Step(nil)
	for v := protocol.PlayerID(1); v <= 3; v++ {
		if s := w.SnapshotFor(v); s.GameOver || s.History != nil {
			t.Fatalf("player %d sees the history (over: %v)", v, s.GameOver)
		}
	}
	if len(w.Snapshot().History) != 3 {
		t.Error("the spectator doesn't")
	}
	if p := lastPoint(t, w.Snapshot(), 1); p.Lost != 1 {
		t.Errorf("lost %d, want the commander alone", p.Lost)
	}
	cmdr(w, 2).Health = 0
	w.Step(nil)
	if s := w.SnapshotFor(2); !s.GameOver || len(s.History) != 3 {
		t.Errorf("over %v, %d histories", s.GameOver, len(s.History))
	}
}

// Deleted buildings weren't lost.
func TestHistoryDeleted(t *testing.T) {
	w := gameWorld(t)
	u := w.SpawnUnit(defs.Get(defs.EnergyPlant), 1, 1, at(w, cmdr(w, 1).Pos.Norm(), 60, 0))
	w.Step([]protocol.Command{{Player: 1, Kind: protocol.CmdDeleteStructures, Units: []protocol.EntityID{u.ID}}})
	if w.Unit(u.ID) != nil || w.Players[0].tally.lost != 0 {
		t.Errorf("there: %v, lost %d", w.Unit(u.ID) != nil, w.Players[0].tally.lost)
	}
}

// Points cost next to nothing in the largest battles.
func BenchmarkHistoryPoint(b *testing.B) {
	w := New(DefaultConfig())
	dir := mathx.V3(0.3, 0.8, 0.5).Norm()
	for i := range 2000 {
		w.SpawnUnit(defs.Get(defs.VehicleTank), protocol.PlayerID(1+i%2), 1, at(w, dir, float64(i%50)*12, float64(i/50)*12))
	}
	for i := range b.N {
		w.tick = uint64(i+1)*HistoryEvery - 1
		w.noteHistory(false)
	}
}
