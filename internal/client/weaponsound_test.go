package client

import (
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/IhsanKhawaja/PA-Recreation/internal/protocol"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/defs"
	"github.com/IhsanKhawaja/PA-Recreation/internal/sim/mathx"
)

func TestFireSounds(t *testing.T) {
	a := &App{}
	for def, want := range map[protocol.DefID]sfxID{
		"assault_bot": sfxFire, "laser_tower": sfxBolt, "light_tank": sfxShell, "destroyer": sfxCannon, "battleship": sfxCannon,
		"artillery_bot": sfxMortar, "aa_vehicle": sfxMissile, "bomber": sfxBomb, "flame_tank": sfxFlame, "orbital_laser": sfxLance,
		"titan_bot": sfxStomp, "titan_vehicle": sfxCannon, "titan_air": sfxThunder,
		"bot_tesla": sfxThunder, "bot_aa": sfxMissile, "tank_armor": sfxFlame,
	} {
		if defs.Get(def) == nil {
			t.Errorf("no def %q", def)
		}
		if got, gain := fireSound(a.styleOf(def), false); got != want || gain <= 0.5 || gain > 1 {
			t.Errorf("%s: sound %d at %.2f, want %d", def, got, gain, want)
		}
	}
	if got, _ := fireSound(a.styleOf(defs.Commander), true); got != sfxUber {
		t.Errorf("Uber Cannon: %d", got)
	}
	for _, d := range defs.All {
		if want := d.Weapon.Range > 0 && d.Weapon.ProjectileSpeed == 0; hitscan(d.ID) != want {
			t.Errorf("hitscan(%s) = %v", d.ID, !want)
		}
	}
	for def, want := range map[protocol.DefID]sfxID{"assault_bot": sfxBoom, "energy_plant": sfxBlast, defs.Commander: sfxBlast} {
		if got := boomSound(defs.Info(defs.Get(def))); got != want {
			t.Errorf("%s dies with sound %d, want %d", def, got, want)
		}
	}
}

// Of a thousand shots in one tick, the nearest decides.
func TestSnapshotSounds(t *testing.T) {
	var l snapshotSounds
	cam := camView{Pos: mathx.Vec3{X: 600}, Forward: mathx.Vec3{X: -1}, Up: mathx.Vec3{Z: 1}}
	for i := range 1000 { // number 500 is the nearest
		l.hear(sfxFire, 0.8, mathx.Vec3{X: 500, Y: float64(i - 500)}, cam, 500)
	}
	if got := l[sfxFire]; got.gain != 0.8 || got.dist != 100 || got.pan != 0 {
		t.Errorf("%+v, want the nearest, straight ahead", got)
	}
	if l[sfxShell].gain != 0 {
		t.Error("nothing else was fired")
	}
	l.hear(sfxGun, 1, mathx.Vec3{X: 500, Y: 100}, cam, 500) // looking to -X with Z up, +Y is to the right
	l.hear(sfxBolt, 1, mathx.Vec3{X: 500, Y: -100}, cam, 500)
	if r, le := l[sfxGun].pan, l[sfxBolt].pan; r < 0.3 || r > 0.6 || le != -r {
		t.Errorf("right %.2f, left %.2f", r, le)
	}
}

// audible is an App whose sounds go no further than the mixer.
func audible() *App {
	a := &App{catalog: map[protocol.DefID]protocol.DefInfo{}, focus: 1, settings: DefaultSettings()}
	for _, d := range defs.Catalog() {
		a.catalog[d.ID] = d
	}
	a.curr = protocol.Snapshot{Bodies: []protocol.BodyState{{ID: 1, Radius: 500}}}
	a.cam = NewOrbitCamera(500)
	a.cam.Dir, a.cam.Dist = rl.Vector3{Y: 1}, 1000 // over the pole, close enough to hear more than the rumble
	a.audio.ok = true
	a.audio.mix, a.audio.band = newMixer(1), newConductor(1)
	for _, l := range a.audio.mix.length {
		for i := range l {
			l[i] = 1
		}
	}
	return a
}

func TestAudioSnapshot(t *testing.T) {
	top := mathx.Vec3{Y: 1}
	unit := func(id protocol.EntityID, def protocol.DefID, health, built float64) protocol.UnitState {
		return protocol.UnitState{ID: id, Def: def, Owner: 2, Body: 1, Pos: top.Scale(500), Health: health, MaxHealth: 100, Built: built, Forward: mathx.Vec3{X: 1}}
	}
	own := func(u protocol.UnitState) protocol.UnitState { u.Owner = localPlayer; return u }
	foe := unit(9, "bomber", 100, 1)
	foe.Pos = mathx.Vec3{X: 50, Y: 500}
	behind := foe
	behind.Pos.X = -50
	fighter := unit(1, "fighter", 100, 1)
	fighter.WeaponTarget = foe.ID
	way := unit(1, "orbital_lander", 100, 1)
	way.Body, way.Bound = 0, 2 // everybody sees it between two planets
	one := func(us ...protocol.UnitState) protocol.Snapshot { return protocol.Snapshot{Tick: 2, Units: us} }
	for name, c := range map[string]struct {
		prev, curr protocol.Snapshot
		want       sfxID // sfxCount = silence
	}{
		"one shot kill":        {one(unit(1, "assault_bot", 100, 1)), one(), sfxBoom},
		"factory":              {one(unit(1, "bot_factory", 10, 1)), one(), sfxBlast},
		"site shot down":       {one(unit(1, "bot_factory", 5, 0.9)), one(), sfxBlast},
		"site called off":      {one(unit(1, "bot_factory", 90, 0.9)), one(), sfxCount},
		"lander takes off":     {one(unit(1, "orbital_lander", 100, 1)), one(way), sfxCount},
		"it comes out unseen":  {one(way), one(), sfxCount},
		"lander shot down":     {one(unit(1, "orbital_lander", 100, 1)), one(), sfxBoom},
		"own lander shot down": {one(own(unit(1, "orbital_lander", 100, 1))), one(), sfxBoom},
		"extractor upgraded":   {one(unit(1, "metal_extractor", 100, 1), unit(2, "metal_extractor_adv", 90, 0.9)), one(unit(2, "metal_extractor_adv", 100, 1)), sfxCount},
		"fighter fires":        {one(fighter, foe), one(fighter, foe), sfxGun},
		"fighter turns":        {one(fighter, behind), one(fighter, behind), sfxCount},
		"a tank fires":         {one(), protocol.Snapshot{Projectiles: []protocol.ProjectileState{{ID: 1, Body: 1, Pos: top.Scale(500), From: "light_tank"}}}, sfxShell},
		"on the other planet":  {one(), protocol.Snapshot{Projectiles: []protocol.ProjectileState{{ID: 1, Body: 2, Pos: top.Scale(500), From: "light_tank"}}}, sfxCount},
	} {
		a := audible()
		a.audioSnapshot(c.prev, c.curr)
		for id := range sfxCount {
			if played := slices.ContainsFunc(a.audio.later, func(l lateCue) bool { return l.id == id }); played != (id == c.want) {
				t.Errorf("%s: sound %d played = %v, want only %d", name, id, played, c.want)
			}
		}
	}
}

// The Colossus's rings run out to where its stomp does full damage.
func TestQuakeReach(t *testing.T) {
	if got := defs.Get(defs.BotTitan).Weapon.SplashFull; got != quakeReach {
		t.Errorf("drawn %v, does full damage within %v", float64(quakeReach), got)
	}
}
