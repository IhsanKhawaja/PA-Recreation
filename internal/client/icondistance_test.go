package client

import (
	"math"
	"testing"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func infoOfDef(id protocol.DefID) *protocol.DefInfo {
	d := defs.Info(defs.Get(id))
	return &d
}

// Units from every layer and buildings, one near the camera and one far away in
// the same view: only the far one is an icon, wherever the camera's height is.
func TestIconsGoByEachUnitsDistance(t *testing.T) {
	kinds := []protocol.DefID{defs.VehicleTank, defs.BotRaider, defs.NavalFrigate, defs.AirFighter, defs.OrbitalFighter, defs.EnergyPlant, defs.BotFactory, defs.BotTitan}
	a := &App{}
	a.cam = NewOrbitCamera(500)
	eye := a.camView().Pos
	for i, id := range kinds {
		for k, d := range []float64{0.9, 1.1} {
			v := unitView{info: *infoOfDef(id)}
			v.state.ID = protocol.EntityID(2*i + k + 1)
			v.center = eye.Add(mathx.V3(0, 0, d*iconLimit(&v.info, 1)))
			a.units = append(a.units, v)
		}
	}
	a.markIcons(0, 0)
	for i := range a.units {
		if got, want := a.units[i].iconic(), i%2 == 1; got != want {
			t.Errorf("%s %.0f away: icon %v, want %v", a.units[i].info.ID, a.units[i].center.Dist(eye), got, want)
		}
	}
	a.settings.Graphics.IconDistance = 2
	a.icon.was = nil
	a.markIcons(0, 0)
	for i := range a.units {
		if a.units[i].iconic() {
			t.Errorf("%s is an icon at half its distance", a.units[i].info.ID)
		}
	}
	a.settings.Graphics.AlwaysIcons = true
	a.markIcons(0, 0)
	for i := range a.units {
		if a.units[i].icon != 1 {
			t.Errorf("%s has no icon with icons at all times", a.units[i].info.ID)
		}
	}
}

func TestIconLimitGrowsWithSize(t *testing.T) {
	bot := iconLimit(infoOfDef(defs.BotRaider), 1)
	for _, id := range []protocol.DefID{defs.VehicleTank, defs.AirBomber, defs.BotBomb, defs.EnergyPlant} {
		if l := iconLimit(infoOfDef(id), 1); l < bot || l > 1.05*bot {
			t.Errorf("%s turns at %.0f, a bot at %.0f: an army should change as one", id, l, bot)
		}
	}
	last := bot
	for _, id := range []protocol.DefID{defs.Commander, defs.VehicleFactory, defs.VehicleTitan} {
		l := iconLimit(infoOfDef(id), 1)
		if l <= last || l > 2*bot {
			t.Errorf("%s turns at %.0f, after %.0f", id, l, last)
		}
		last = l
	}
}

// At the limit a unit that sways a little doesn't flicker.
func TestIconsDontFlicker(t *testing.T) {
	const limit, dt = 640.0, 1.0 / 60
	m, changes := iconMemory{}, 0
	for i := range 600 {
		was := m.on
		m = m.step(i > 0, limit+12*math.Sin(float64(i)*0.7), limit, dt)
		if m.on != was {
			changes++
		}
	}
	if changes != 1 {
		t.Errorf("%d changes at the limit, want 1", changes)
	}
	if m.shown != 1 {
		t.Errorf("%.2f of the icon shows", m.shown)
	}
	for range 30 {
		m = m.step(true, 0.9*limit, limit, dt)
	}
	if m.on || m.shown != 0 {
		t.Errorf("near again: on %v, %.2f shows", m.on, m.shown)
	}
	if n := (iconMemory{}).step(false, 2*limit, limit, dt); n.shown != 1 {
		t.Errorf("a new unit far away fades in")
	}
}

func TestIconsGrowWithTheCamerasHeight(t *testing.T) {
	last := 0.0
	for alt := 0.0; alt < 4000; alt += 50 {
		px := iconPxAt(alt)
		if px < last || px < iconMinPx || px > iconMaxPx {
			t.Fatalf("%.0f up: %.1f px after %.1f", alt, px, last)
		}
		last = px
	}
	if last != iconMaxPx || iconPxAt(0) != iconMinPx {
		t.Errorf("from %v to %v, want %v to %v", iconPxAt(0), last, iconMinPx, iconMaxPx)
	}
	tank, plant, com := infoOfDef(defs.VehicleTank), infoOfDef(defs.EnergyPlant), infoOfDef(defs.Commander)
	if a, b, c := iconScreenPx(tank, 20), iconScreenPx(plant, 20), iconScreenPx(com, 20); !(a < b && b < c) {
		t.Errorf("unit %v, building %v, commander %v", a, b, c)
	}
}

// The mouse finds an icon by what is on the screen, not by the small model
// under it, and of two that overlap the nearer middle.
func TestIconPick(t *testing.T) {
	a := &App{}
	a.cam = NewOrbitCamera(500)
	cam := a.camView()
	right := cam.Forward.Cross(cam.Up)
	at := func(side float64) unitView {
		v := unitView{icon: 1, info: *infoOfDef(defs.BotRaider)}
		v.center = cam.Pos.Add(cam.Forward.Scale(900)).Add(right.Scale(side))
		v.state.Body, v.state.Owner = a.focus, 2
		v.radius = 4
		return v
	}
	a.units = []unitView{at(0), at(12)}
	a.icon.px = 20
	ray := func(side float64) mathx.Vec3 {
		return cam.Forward.Scale(900).Add(right.Scale(side)).Norm()
	}
	screen := 2 * 900 * math.Tan(22.5*math.Pi/180) // the whole height of the picture there; no window: 1 pixel
	if i := a.iconPick(cam.Pos, ray(5)); i != 0 {
		t.Errorf("found %d, want the first", i)
	}
	if i := a.iconPick(cam.Pos, ray(8)); i != 1 {
		t.Errorf("found %d, want the second", i)
	}
	if i := a.iconPick(cam.Pos, ray(12+11*screen)); i >= 0 {
		t.Errorf("found %d beside the icons", i)
	}
	a.units[0].state.Owner = localPlayer
	if i := a.iconPick(cam.Pos, ray(5)); i != 1 {
		t.Errorf("found %d, want the enemy beside the friend", i)
	}
	a.units[0].icon, a.units[1].icon = 0, 0
	if i := a.iconPick(cam.Pos, ray(0)); i >= 0 {
		t.Errorf("found %d, but both are models", i)
	}
}
