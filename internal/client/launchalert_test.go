package client

import (
	"slices"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// pad is a launcher of owner's that is built so far.
func pad(id protocol.EntityID, owner protocol.PlayerID, built float64) protocol.UnitState {
	return protocol.UnitState{ID: id, Owner: owner, Def: defs.OrbitalLauncher, Body: 1, Pos: mathx.V3(0, 500, float64(100*id)), Built: built, Health: 10, MaxHealth: 6000}
}

// launchSnap is a match of players on one planet or two.
func launchSnap(tick uint64, players, bodies int, us ...protocol.UnitState) protocol.Snapshot {
	s := protocol.Snapshot{Tick: tick, Units: us}
	for i := range players {
		s.Players = append(s.Players, protocol.PlayerState{ID: protocol.PlayerID(i + 1), Alive: true})
	}
	s.Bodies = []protocol.BodyState{{ID: 1, Radius: 500}, {ID: 2, Radius: 200, Parent: 1, Pos: mathx.V3(1500, 0, 0)}}[:bodies]
	return s
}

// An enemy's launcher is news when it is begun and when it is finished, with what stops the
// satellites if the player has nothing yet, and never as something sighted.
func TestLaunchAlerts(t *testing.T) {
	cat := breakCatalog()
	king := protocol.UnitState{ID: 1, Owner: 1, Def: defs.Commander, Body: 1, Pos: mathx.V3(500, 0, 0), Built: 1, Health: 100, MaxHealth: 100}
	guard := protocol.UnitState{ID: 2, Owner: 1, Def: defs.OrbitTurret, Body: 1, Pos: mathx.V3(500, 0, 0), Built: 1, Health: 100, MaxHealth: 100}
	var tr alertTracker
	said := func(prev, curr protocol.Snapshot) (out []string) {
		for _, a := range tr.note(prev, curr, 1, cat) {
			out = append(out, a.Text)
		}
		return out
	}
	want := func(got []string, texts ...string) {
		t.Helper()
		if !slices.Equal(got, texts) {
			t.Errorf("said %q, want %q", got, texts)
		}
	}
	want(said(launchSnap(100, 2, 2, king), launchSnap(101, 2, 2, king, pad(7, 2, 0.01))), "Being built, a Skylance stops satellites: Enemy Orbital Launcher")
	want(said(launchSnap(200, 2, 2, king, pad(7, 2, 0.4)), launchSnap(201, 2, 2, king, pad(7, 2, 0.41))))
	want(said(launchSnap(900, 2, 2, king, pad(7, 2, 0.99)), launchSnap(901, 2, 2, king, pad(7, 2, 1))), "Finished, a Skylance stops satellites: Enemy Orbital Launcher")
	// With a tower that does, no need to say so.
	tr = alertTracker{}
	want(said(launchSnap(900, 2, 1, king, guard, pad(7, 2, 0.99)), launchSnap(901, 2, 1, king, guard, pad(7, 2, 1))), "Finished: Enemy Orbital Launcher")
	away := king
	away.Body = 2
	want(said(launchSnap(1000, 2, 2, away), launchSnap(1001, 2, 2, away, pad(8, 2, 0.01))), "Being built on planet 1, a Skylance stops satellites: Enemy Orbital Launcher")
	// A match that begins with them has no news.
	tr = alertTracker{}
	want(said(launchSnap(0, 2, 1), launchSnap(1, 2, 1, king, pad(7, 2, 1))))
	// The player's own, and an ally's.
	tr = alertTracker{}
	want(said(launchSnap(100, 2, 1, king), launchSnap(101, 2, 1, king, pad(7, 1, 0.01))))
	was := playerTeams
	playerTeams = [MaxSlots + 1]uint8{0, 1, 2, 1}
	defer func() { playerTeams = was }()
	want(said(launchSnap(200, 3, 1, king), launchSnap(201, 3, 1, king, pad(8, 3, 0.01))))
}

// A site that is given up and begun again, or three in a row, are one piece of news a
// minute. Several players' share one banner, and the last-alert key leads to each.
func TestLaunchAlertsDoNotPileUp(t *testing.T) {
	cat := breakCatalog()
	var tr alertTracker
	n := 0
	for i := range 10 {
		tick := uint64(100 + 100*i)
		n += len(tr.note(launchSnap(tick, 4, 1), launchSnap(tick+1, 4, 1, pad(protocol.EntityID(20+i), 2, 0.01)), 1, cat))
	}
	if n != 1 {
		t.Errorf("one player's ten sites in 50 s: %d alerts", n)
	}
	if got := tr.note(launchSnap(1400, 4, 1), launchSnap(1401, 4, 1, pad(40, 2, 0.01)), 1, cat); len(got) != 1 || got[0].Text != "Being built on planet 1: Player 2's Orbital Launcher" {
		t.Errorf("a minute later: %+v", got)
	}
	tr.note(launchSnap(1410, 4, 1), launchSnap(1411, 4, 1, pad(41, 3, 0.01)), 1, cat)
	tr.note(launchSnap(1420, 4, 1), launchSnap(1421, 4, 1, pad(42, 4, 0.01)), 1, cat)
	if len(tr.active) != 1 || tr.active[0].more != 2 || tr.active[0].Unit != 42 {
		t.Fatalf("three players at once: %+v", tr.active)
	}
	if got := andMore("Player 4's Orbital Launcher", 2); got != "Player 4's Orbital Launcher and 2 more" {
		t.Error(got)
	}
	for _, id := range []protocol.EntityID{42, 41, 40} {
		if a, ok := tr.back(1430); !ok || a.Unit != id {
			t.Errorf("the key goes to %d, not %d", a.Unit, id)
		}
	}
}
