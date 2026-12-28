package client

import (
	"strings"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/geo"
	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

// The client says yes to a spot exactly when the sim takes it.
func TestLandingCheckMatchesSim(t *testing.T) {
	cfg := sim.DefaultConfig()
	cfg.Seed, cfg.Cliffs, cfg.Landing = 4, true, true
	w := sim.New(cfg)
	td, _ := w.Terrain(1)
	loc := geo.NewLocator(td.Cells, td.Neighbors, td.Triangles)
	z, ok := landingZoneOf(w.SnapshotFor(localPlayer).Landing, localPlayer)
	if !ok {
		t.Fatal("no zone")
	}
	up := z.Center.Norm()
	e1 := up.AnyPerp().Norm()
	e2 := up.Cross(e1)
	yes, no := 0, map[string]int{}
	for i := range 40 {
		for j := range 40 {
			p := up.Scale(td.Radius).Add(e1.Scale(float64(i-20) * 9)).Add(e2.Scale(float64(j-20) * 9)).Norm().Scale(td.Radius)
			ok, why := landingCheck(z, loc, 1, p)
			w.Step([]protocol.Command{landCommand(localPlayer, 1, p)})
			now, _ := landingZoneOf(w.SnapshotFor(localPlayer).Landing, localPlayer)
			if took := now.Spot.Norm().Dist(p.Norm()) < 1e-9; took != ok {
				t.Fatalf("spot %d,%d: client says %v (%s), sim took it: %v", i, j, ok, why, took)
			}
			if ok {
				yes++
			} else {
				no[why]++
			}
			if !now.Chosen && ok {
				t.Fatal("chosen, but not marked so")
			}
			if w.Tick() == sim.LandingTime-1 { // start over before the phase ends
				w = sim.New(cfg)
			}
		}
	}
	if yes == 0 || len(no) != 2 {
		t.Fatalf("%d spots taken, refused %v: want all three kinds", yes, no)
	}
	if ok, _ := landingCheck(z, loc, 2, z.Spot); ok {
		t.Error("the moon is no place to land")
	}
	if ok, _ := landingCheck(z, loc, 1, mathx.Vec3{}); ok {
		t.Error("nowhere is no place to land")
	}
}

func TestLandingBanner(t *testing.T) {
	if a, b, c := landingSeconds(600, 20), landingSeconds(599, 20), landingSeconds(1, 20); a != 30 || b != 30 || c != 1 {
		t.Errorf("seconds %d %d %d, want 30 30 1", a, b, c)
	}
	first, sub := landingText(protocol.LandingZone{}, "Enter")
	if then, _ := landingText(protocol.LandingZone{Chosen: true}, "Enter"); then == first || !strings.Contains(sub, "Enter") {
		t.Error("the banner doesn't change with the choice, or doesn't name the key")
	}
	if _, ok := landingZoneOf(protocol.LandingState{Zones: []protocol.LandingZone{{Player: 1}}}, 1); ok {
		t.Error("a zone after the phase is over")
	}
}

// While nobody has landed the whole map is lit; afterwards the fog is back.
func TestLandingLightsTheMap(t *testing.T) {
	s := protocol.Snapshot{Viewer: 1, Landing: protocol.LandingState{On: true}}
	if !unfogged(s) {
		t.Error("the map is dark during the landing phase")
	}
	s.Landing.On = false
	if unfogged(s) {
		t.Error("the fog stays away after the landing")
	}
}
