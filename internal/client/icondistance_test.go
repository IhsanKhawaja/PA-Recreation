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
			v.center = eye.Add(mathx.V3(0, 0, d*a.iconLimit()))
			a.units = append(a.units, v)
		}
	}
	a.markIcons(0)
	for i := range a.units {
		if got, want := a.units[i].iconic(), i%2 == 1; got != want {
			t.Errorf("%s %.0f away: icon %v, want %v", a.units[i].info.ID, a.units[i].center.Dist(eye), got, want)
		}
	}
	a.settings.Gameplay.IconDistance = 2
	a.icon.was = nil
	a.markIcons(0)
	for i := range a.units {
		if a.units[i].iconic() {
			t.Errorf("%s is an icon at half its distance", a.units[i].info.ID)
		}
	}
	a.settings.Gameplay.UnitIcons = unitIconsAlways
	a.markIcons(0)
	for i := range a.units {
		if a.units[i].icon != 1 {
			t.Errorf("%s has no icon though they always show", a.units[i].info.ID)
		}
	}
	a.settings.Gameplay.UnitIcons = unitIconsNever
	a.markIcons(0)
	for i := range a.units {
		if a.units[i].icon != 0 {
			t.Errorf("%s has an icon though they never show", a.units[i].info.ID)
		}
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

// Ihsan: "give icons no max size by the way, just always overlay on your screen
// at a certain size". However high the camera is, an icon has the same side.
func TestIconsKeepTheirSize(t *testing.T) {
	a := &App{}
	a.cam = NewOrbitCamera(500)
	for _, id := range []protocol.DefID{defs.BotRaider, defs.VehicleTank, defs.BotFactory, defs.Commander, defs.OrbitalTitan} {
		a.units = append(a.units, unitView{info: *infoOfDef(id)})
	}
	want := map[protocol.DefID]float64{}
	for _, dist := range []float64{560, 700, 1200, 3000, 6000} {
		a.cam.Dist = dist
		a.markIcons(0)
		for i := range a.units {
			v := &a.units[i]
			if want[v.info.ID] == 0 {
				want[v.info.ID] = v.iconPx
			}
			if v.iconPx <= 0 || v.iconPx != want[v.info.ID] {
				t.Errorf("%s from %.0f: %.1f pixels, want %.1f", v.info.ID, dist, v.iconPx, want[v.info.ID])
			}
		}
	}
}

// The sizes of Titans' own pictures, in pixels, are the guide (ASKS.md): the
// side of a square as large as the picture. Ours are about 1.3 times that.
func TestIconSizesFollowTitans(t *testing.T) {
	for id, titans := range map[protocol.DefID]float64{
		defs.BotRaider: 15, defs.VehicleTank: 19, defs.AirFighter: 21, defs.NavalFrigate: 25, defs.MetalExtractor: 22,
		defs.EnergyPlant: 22, defs.BotFactory: 26, defs.AdvVehicleFactory: 30, defs.Commander: 34, defs.BotTitan: 29, defs.VehicleTitan: 35,
	} {
		if px := iconSide(infoOfDef(id)); px < titans || px > 1.65*titans {
			t.Errorf("%s: %.1f pixels, Titans has %v", id, px, titans)
		}
	}
	for i := range defs.All {
		d := defs.Info(&defs.All[i])
		if px := iconSide(&d); px < iconBase || px > iconMostPx {
			t.Errorf("%s: %.1f pixels", d.ID, px)
		}
	}
}

// A model that stands out around its icon keeps its own bar and ring.
func TestIconAlone(t *testing.T) {
	v := unitView{icon: 1, iconPx: 16}
	if !v.iconAlone(6) || v.iconAlone(30) {
		t.Errorf("small %v, large %v", v.iconAlone(6), v.iconAlone(30))
	}
	if v.icon = 0; v.iconAlone(6) {
		t.Error("no icon, but alone")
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
		v := unitView{icon: 1, iconPx: 20, info: *infoOfDef(defs.BotRaider)}
		v.center = cam.Pos.Add(cam.Forward.Scale(900)).Add(right.Scale(side))
		v.state.Body, v.state.Owner = a.focus, 2
		v.radius = 4
		return v
	}
	a.units = []unitView{at(0), at(12)}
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

// Settings > Gameplay > Icon size scales every icon alike.
func TestIconSizeSetting(t *testing.T) {
	a := &App{units: []unitView{{info: *infoOfDef(defs.BotRaider)}, {info: *infoOfDef(defs.Commander)}}}
	a.cam = NewOrbitCamera(500)
	a.settings = DefaultSettings()
	a.markIcons(0)
	bot, com := a.units[0].iconPx, a.units[1].iconPx
	a.settings.Gameplay.IconSize = 2
	a.markIcons(0)
	if a.units[0].iconPx != 2*bot || a.units[1].iconPx != 2*com {
		t.Errorf("%v and %v, want twice %v and %v", a.units[0].iconPx, a.units[1].iconPx, bot, com)
	}
	a.settings.Gameplay.IconSize = 0.1
	if a.settings.normalize(); a.settings.Gameplay.IconSize != iconSizeRange[0] {
		t.Errorf("%v is allowed", a.settings.Gameplay.IconSize)
	}
}
